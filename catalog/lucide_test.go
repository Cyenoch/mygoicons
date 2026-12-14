package catalog_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Cyenoch/mygoicons/catalog"
	"github.com/Cyenoch/mygoicons/catalog/lucidemeta"
	"github.com/Cyenoch/mygoicons/catalog/lucidesvg"
)

func TestLucideTables(t *testing.T) {
	source, err := os.ReadFile("../lucide/icons_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	literals := map[string]string{}
	for _, match := range regexp.MustCompile(`func (\w+)\(\) \*ui.SVG \{\s+return icon\d+\.load\((.*)\)\s+\}`).FindAllSubmatch(source, -1) {
		svg, err := strconv.Unquote(string(match[2]))
		if err != nil {
			t.Fatal(err)
		}
		literals[string(match[1])] = svg
	}
	data, err := os.ReadFile("../sources/lucide/icons.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw struct {
		Icons map[string]struct{ Hidden bool }
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	ids := sha256.New()
	tags := map[string]bool{}
	count, legacy, refs, cats := 0, 0, 0, 0
	for _, icon := range catalog.Lucide().Icons {
		target := icon.Name
		if icon.AliasOf != "" {
			target = icon.AliasOf
		}
		svg, ok := lucidesvg.Source(icon.ID)
		if !ok || svg == "" || svg != literals[target] {
			t.Fatalf("%s differs from %s()", icon.ID, target)
		}
		m, ok := lucidemeta.Lookup(icon.ID)
		if !ok || m.Name != target || m.Legacy != lucidemeta.IsLegacy(icon.ID) {
			t.Fatalf("%s: %+v", icon.ID, m)
		}
		if icon.AliasOf != "" {
			continue
		}
		id, name, rawSVG, ok := lucidesvg.At(count)
		if !ok || id != icon.ID || name != target || rawSVG != svg {
			t.Fatalf("wrong SVG at %d", count)
		}
		row, ok := lucidemeta.At(count)
		if !ok || row.ID != id || row.Name != name || m.ID != id || m.Legacy != raw.Icons[id].Hidden || row.Legacy != m.Legacy || !slices.Equal(row.Tags, m.Tags) || !slices.Equal(row.Categories, m.Categories) {
			t.Fatalf("wrong metadata at %d: %+v", count, row)
		}
		fmt.Fprintln(ids, id)
		count++
		if m.Legacy {
			legacy++
			if len(m.Tags)+len(m.Categories) != 0 {
				t.Fatalf("invented metadata for %s", id)
			}
		}
		for _, tag := range m.Tags {
			tags[tag] = true
		}
		refs += len(m.Tags)
		cats += len(m.Categories)
	}
	if count != lucidesvg.Count() || count != lucidemeta.Count() || fmt.Sprintf("%x", ids.Sum(nil)) != lucidemeta.CanonicalDigest() || lucidesvg.CanonicalDigest() != lucidemeta.CanonicalDigest() {
		t.Fatal("table alignment mismatch")
	}
	if catalog.Lucide().Version == "1.2.156" && (count != 2174 || legacy != 86 || len(tags) != 4822 || len(lucidemeta.Categories()) != 45 || refs != 34622 || cats != 3821) {
		t.Fatalf("got %d icons, %d legacy, %d tags, %d tag refs, %d category refs", count, legacy, len(tags), refs, cats)
	}
}

func TestLucideQueries(t *testing.T) {
	for alias, id := range map[string]string{"clock-4": "clock", "home": "house", "trash-2": "trash"} {
		m, ok := lucidemeta.Lookup(alias)
		if !ok || m.ID != id {
			t.Fatalf("%s resolved to %s", alias, m.ID)
		}
	}
	if svg, ok := lucidesvg.Source("search-large"); !ok || !strings.Contains(svg, `viewBox="0 0 32 32"`) || !lucidemeta.IsLegacy("search-large") {
		t.Fatal("legacy search-large lost")
	}
	m, _ := lucidemeta.Lookup("settings")
	if !slices.Contains(m.Tags, "cogwheel") || !slices.Contains(m.Categories, "account") {
		t.Fatalf("settings: %+v", m)
	}
	m.Tags[0], m.Categories[0] = "changed", "changed"
	lucidemeta.Categories()[0] = "changed"
	m, _ = lucidemeta.Lookup("settings")
	if m.Tags[0] == "changed" || m.Categories[0] == "changed" || lucidemeta.Categories()[0] == "changed" {
		t.Fatal("caller modified shared state")
	}
	for _, i := range []int{-1, lucidesvg.Count()} {
		if _, _, _, ok := lucidesvg.At(i); ok {
			t.Fatal(i)
		}
		if _, ok := lucidemeta.At(i); ok {
			t.Fatal(i)
		}
	}
	if _, ok := lucidesvg.Source("missing-icon"); ok {
		t.Fatal("unknown SVG")
	}
	if _, ok := lucidemeta.Lookup("missing-icon"); ok {
		t.Fatal("unknown metadata")
	}
}
