// Package lucidemeta provides official Lucide search terms and legacy status.
package lucidemeta

import (
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/catalog/internal/lucideindex"
)

// Meta describes one canonical icon. Returned slices belong to the caller.
type Meta struct {
	ID, Name         string
	Categories, Tags []string
	Legacy           bool // Hidden in Iconify, with no current Lucide search terms.
}

// Snapshot identifies the Iconify version and the Lucide metadata input.
type Snapshot struct {
	FormatVersion                  int
	IconifyVersion, Commit, SHA256 string
}

// SnapshotInfo returns the provenance of the bundled metadata.
func SnapshotInfo() Snapshot { return Snapshot{formatVersion, version, commit, checksum} }

// Count returns the number of distinct drawings, including legacy icons.
func Count() int { return lucideindex.Count }

// CanonicalDigest returns the hex SHA-256 of canonical IDs, each followed by LF.
func CanonicalDigest() string { return lucideindex.Digest }

var (
	tags       = strings.Split(tagWords, "\x00")
	categories = strings.Split(categoryWords, "\x00")
	offsets    = recordOffsets()
)

// Each record starts with two byte counts, followed by uint16 LE tag
// indices and byte category indices. Only the requested row is decoded.
func recordOffsets() [lucideindex.Count]int {
	var offsets [lucideindex.Count]int
	p := 0
	for i := range offsets {
		offsets[i] = p
		p += 2 + 2*int(records[p]) + int(records[p+1])
	}
	if p != len(records) {
		panic("lucidemeta: inconsistent generated records")
	}
	return offsets
}

// Categories returns all category names in lexical order.
func Categories() []string { return slices.Clone(categories) }

// Lookup resolves an Iconify ID, including aliases, to a canonical icon.
func Lookup(id string) (Meta, bool) {
	i, ok := lucideindex.Lookup(id)
	if !ok {
		return Meta{}, false
	}
	return At(i)
}

// IsLegacy reports whether id resolves to a hidden icon.
func IsLegacy(id string) bool {
	i, ok := lucideindex.Lookup(id)
	return ok && hidden(i)
}

func hidden(i int) bool { return legacy[i/8]&(1<<(i%8)) != 0 }

// At follows catalog.Lucide order with aliases skipped.
func At(index int) (Meta, bool) {
	if index < 0 || index >= Count() {
		return Meta{}, false
	}
	id, name := lucideindex.At(index)
	p := offsets[index]
	m := Meta{ID: id, Name: name, Legacy: hidden(index), Tags: make([]string, records[p]), Categories: make([]string, records[p+1])}
	p += 2
	for i := range m.Tags {
		m.Tags[i] = tags[int(records[p])|int(records[p+1])<<8]
		p += 2
	}
	for i := range m.Categories {
		m.Categories[i] = categories[records[p+i]]
	}
	return m, true
}
