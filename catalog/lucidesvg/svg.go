// Package lucidesvg provides normalized Lucide SVG source without a renderer.
package lucidesvg

import "github.com/Cyenoch/mygoicons/catalog/internal/lucideindex"

// Count returns the number of distinct drawings, including legacy icons.
func Count() int { return len(sources) }

// CanonicalDigest returns the hex SHA-256 of canonical IDs, each followed by LF.
func CanonicalDigest() string { return lucideindex.Digest }

// At follows catalog.Lucide order with aliases skipped.
func At(index int) (id, name, svg string, ok bool) {
	if index < 0 || index >= Count() {
		return "", "", "", false
	}
	id, name = lucideindex.At(index)
	return id, name, sources[index], true
}

// Source looks up an Iconify ID, including aliases.
func Source(id string) (string, bool) {
	i, ok := lucideindex.Lookup(id)
	if !ok {
		return "", false
	}
	return sources[i], true
}
