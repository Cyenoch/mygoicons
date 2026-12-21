package catalog_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Cyenoch/mygoicons/catalog"
	"github.com/Cyenoch/mygoicons/catalog/lucidemeta"
	"github.com/Cyenoch/mygoicons/catalog/lucidesvg"
)

func TestCollectionsListUsableIcons(t *testing.T) {
	for _, set := range catalog.All() {
		if set.Prefix == "" || set.Title == "" || set.Version == "" || set.License == "" || len(set.Icons) == 0 {
			t.Fatalf("incomplete collection: %+v", set)
		}
		byName := make(map[string]catalog.Icon, len(set.Icons))
		for _, icon := range set.Icons {
			if _, repeated := byName[icon.Name]; repeated || icon.ID == "" || icon.SVG == nil {
				t.Fatalf("%s: bad entry %q (%q)", set.Prefix, icon.Name, icon.ID)
			}
			byName[icon.Name] = icon
		}
		for _, icon := range set.Icons {
			if icon.AliasOf == "" {
				continue
			}
			// A browser that skips aliases must still show the drawing.
			if original, ok := byName[icon.AliasOf]; !ok || original.AliasOf != "" {
				t.Fatalf("%s: %s is an alias of %q, which is not a drawing of its own", set.Prefix, icon.Name, icon.AliasOf)
			}
		}
	}
	if !catalog.Twemoji().Colored || catalog.Lucide().Colored {
		t.Fatal("Twemoji keeps its colors and Lucide follows the text color")
	}
	if width, height := catalog.Lucide().Icons[0].SVG().Size(); width <= 0 || height <= 0 {
		t.Fatalf("first Lucide icon has no size: %v x %v", width, height)
	}
}

func buildProbe(t *testing.T, source string) []byte {
	t.Helper()
	dir := t.TempDir()
	binary := filepath.Join(dir, "probe.exe")
	build := exec.CommandContext(t.Context(), "go", "build", "-trimpath", "-o", binary, source)
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOPROXY=off")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("linked %d bytes", len(data))
	return data
}

func TestLucideLinking(t *testing.T) {
	dictionary := strings.Join(lucidemeta.Categories(), "\x00")
	search, _ := lucidesvg.Source("search")
	t.Run("catalog", func(t *testing.T) {
		data := buildProbe(t, "./testdata/lucideonly")
		if !bytes.Contains(data, []byte(search)) {
			t.Fatal("probe missing Lucide artwork")
		}
		for _, marker := range []string{"mygoicons/catalog/lucidemeta.", "mygoicons/catalog/lucidesvg.", "mygoicons/catalog/internal/lucideindex.", "mygoicons/twemoji.", `viewBox="0 0 36 36"`, dictionary} {
			if bytes.Contains(data, []byte(marker)) {
				t.Fatalf("unexpected linked data: %q", marker)
			}
		}
	})
	t.Run("shared SVG literals", func(t *testing.T) {
		data := buildProbe(t, "./testdata/lucidesvg")
		if bytes.Contains(data, []byte(dictionary)) {
			t.Fatal("SVGs pulled in metadata")
		}
		for _, id := range []string{"search", "search-large", "house"} {
			svg, _ := lucidesvg.Source(id)
			if n := bytes.Count(data, []byte(svg)); n != 1 {
				t.Fatalf("%s linked %d copies", id, n)
			}
		}
	})
}
