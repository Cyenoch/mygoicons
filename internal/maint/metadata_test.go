package maint

import (
	"slices"
	"strings"
	"testing"
)

func TestResolveMetadata(t *testing.T) {
	data := []byte(`{"icons":{
		"a":{"tags":["a","$group:cog"],"categories":["tools"]},
		"b":{"tags":["b","$extends:a","gear"],"categories":["$extends:a"]},
		"c":{"tags":["gear","$extends:b","c"],"categories":["ui","$extends:b","ui"]}
	},"groups":{"cog":["gear","settings"]}}`)
	icons, err := resolveMetadata(data, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(icons["c"].Tags, []string{"gear", "b", "a", "settings", "c"}) || !slices.Equal(icons["c"].Categories, []string{"ui", "tools"}) {
		t.Fatalf("lost field order or inheritance: %+v", icons["c"])
	}
}

func TestRejectInvalidMetadata(t *testing.T) {
	for _, tt := range []struct{ record, want string }{
		{`"tags":["$extends:b"],"categories":[]`, "cycle"},
		{`"tags":["$extends:missing"],"categories":[]`, "missing"},
		{`"tags":["$group:missing"],"categories":[]`, "missing"},
		{`"tags":[],"categories":["$group:cog"]`, "categories"},
		{`"tags":["bad\u0000tag"],"categories":[]`, "tags"},
		{`"tags":null,"categories":[]`, "tags"},
		{`"tags":[],"categories":[],"other":true`, "other"},
	} {
		data := `{"icons":{"a":{` + tt.record + `},"b":{"tags":[],"categories":["$extends:a"]}},"groups":{"cog":["gear"]}}`
		if _, err := resolveMetadata([]byte(data), ""); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: want error containing %q, got %v", tt.record, tt.want, err)
		}
	}
}

func TestCatalogRejectsMismatchedSnapshot(t *testing.T) {
	root, lock := fixture(t)
	for _, tt := range []struct {
		name   string
		change func(*MetadataLock)
	}{
		{"count", func(m *MetadataLock) { m.CanonicalCount++ }},
		{"canonical digest", func(m *MetadataLock) { m.CanonicalSHA256 = digest(nil) }},
		{"metadata digest", func(m *MetadataLock) { m.SHA256 = digest(nil) }},
		{"commit", func(m *MetadataLock) { m.Commit = strings.Repeat("1", 40) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			original := *lock.Collections[0].Metadata
			tt.change(lock.Collections[0].Metadata)
			_, err := Catalog(root, map[string][]byte{"sources/lock.json": marshal(lock)})
			lock.Collections[0].Metadata = &original
			if err == nil {
				t.Fatal("mismatch accepted")
			}
		})
	}
}
