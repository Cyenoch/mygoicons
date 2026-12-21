package maint

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

type metadata struct {
	Tags       []string `json:"tags"`
	Categories []string `json:"categories"`
}

type metadataSnapshot struct {
	Commit string              `json:"commit"`
	Icons  map[string]metadata `json:"icons"`
	Groups map[string][]string `json:"groups"`
}

func resolveMetadata(data []byte, commit string) (map[string]metadata, error) {
	var raw metadataSnapshot
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&raw); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing metadata")
	}
	if raw.Commit != commit {
		return nil, fmt.Errorf("metadata commit %q differs from lock %q", raw.Commit, commit)
	}
	for id, tags := range raw.Groups {
		if len(tags) == 0 {
			return nil, fmt.Errorf("group %q has no tags", id)
		}
		for _, tag := range tags {
			if !validWord(tag) {
				return nil, fmt.Errorf("group %q: invalid tag %q", id, tag)
			}
		}
	}
	resolved := make(map[string]metadata, len(raw.Icons))
	active := map[string]bool{}
	var resolve func(string) (metadata, error)
	resolve = func(id string) (metadata, error) {
		if m, ok := resolved[id]; ok {
			return m, nil
		}
		if active[id] {
			return metadata{}, fmt.Errorf("$extends cycle at %q", id)
		}
		m, ok := raw.Icons[id]
		if !ok {
			return metadata{}, fmt.Errorf("unknown $extends target %q", id)
		}
		active[id] = true
		expand := func(field string, values []string) ([]string, error) {
			if values == nil {
				return nil, fmt.Errorf("missing %s array", field)
			}
			seen := map[string]bool{}
			var out []string
			for _, value := range values {
				words := []string{value}
				if target, ok := strings.CutPrefix(value, "$extends:"); ok {
					parent, err := resolve(target)
					if err != nil {
						return nil, err
					}
					words = parent.Tags
					if field == "categories" {
						words = parent.Categories
					}
				} else if group, ok := strings.CutPrefix(value, "$group:"); ok {
					if field != "tags" || raw.Groups[group] == nil {
						return nil, fmt.Errorf("invalid %s reference %q", field, value)
					}
					words = raw.Groups[group]
				} else if !validWord(value) {
					return nil, fmt.Errorf("invalid %s value %q", field, value)
				}
				for _, word := range words {
					if !seen[word] {
						seen[word] = true
						out = append(out, word)
					}
				}
				if len(out) > 255 {
					return nil, fmt.Errorf("too many %s", field)
				}
			}
			return out, nil
		}
		var err error
		m.Tags, err = expand("tags", m.Tags)
		if err != nil {
			return metadata{}, fmt.Errorf("%s: %w", id, err)
		}
		m.Categories, err = expand("categories", m.Categories)
		if err != nil {
			return metadata{}, fmt.Errorf("%s: %w", id, err)
		}
		delete(active, id)
		resolved[id] = m
		return m, nil
	}
	for _, id := range slices.Sorted(maps.Keys(raw.Icons)) {
		if _, err := resolve(id); err != nil {
			return nil, err
		}
	}
	return resolved, nil
}

func validWord(s string) bool {
	return strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0) && (s == "$" || !strings.HasPrefix(s, "$"))
}
