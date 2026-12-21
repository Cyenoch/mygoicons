// Package lucideindex shares canonical identities between the optional Lucide tables.
package lucideindex

import "strings"

var (
	identifiers = strings.Split(ids, "\x00")
	symbols     = strings.Split(names, "\x00")
	positions   = buildIndex()
)

func buildIndex() map[string]int {
	index := make(map[string]int, Count+len(aliases))
	for i, id := range identifiers {
		index[id] = i
	}
	for _, a := range aliases {
		index[a.id] = a.index
	}
	return index
}

func Lookup(id string) (int, bool) {
	i, ok := positions[id]
	return i, ok
}

func At(i int) (string, string) { return identifiers[i], symbols[i] }
