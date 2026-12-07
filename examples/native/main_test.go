package main

import (
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrowserInteractions(t *testing.T) {
	b := newBrowser()
	tester := ui.NewTester(b.view, 1060, 760)
	t.Cleanup(func() {
		if t.Failed() {
			f, err := os.Create(os.TempDir() + "/mygoicons-browser-failure.png")
			if err == nil {
				png.Encode(f, tester.Image())
				f.Close()
			}
			t.Log(tester.Texts())
		}
	})
	click := func(label string) {
		t.Helper()
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if b.built > 50 || len(b.results.Peek()) < 2000 {
		t.Fatalf("virtualization: built %d of %d", b.built, len(b.results.Peek()))
	}
	click("Search icons")
	tester.Type("Search")
	if len(b.results.Peek()) == 0 || len(b.results.Peek()) > 30 {
		t.Fatalf("search result count %d", len(b.results.Peek()))
	}
	click("Copy accessor")
	if !strings.Contains(tester.Clipboard(), "lucide.") || !strings.Contains(b.status.Peek(), "Copied") {
		t.Fatal("copy accessor failed", tester.Clipboard())
	}
	e, _ := b.current()
	click("Include " + e.ID)
	click("Copy -icons list")
	if tester.Clipboard() != e.ID {
		t.Fatalf("subset copy %q", tester.Clipboard())
	}
	click("Copy complete Go app")
	if !strings.Contains(tester.Clipboard(), "ui.Icon(") || !strings.Contains(tester.Clipboard(), "func main()") {
		t.Fatal("usage not a complete app")
	}
	click("Collection twemoji")
	b.query.Set("grinning-face")
	tester.Frame()
	if len(b.results.Peek()) == 0 {
		t.Fatal("Iconify ID search failed")
	}
	click("Copy complete Go app")
	if !strings.Contains(tester.Clipboard(), "ui.Image(") {
		t.Fatal("emoji usage should retain color")
	}
	click("Dark preview background")
	if !b.dark.Peek() {
		t.Fatal("dark toggle did not update")
	}
	b.query.Set("zzzz-no-such-icon")
	tester.Frame()
	if !tester.HasText("Select an icon to preview") {
		t.Fatal("empty state missing")
	}
	beforeBuilt := b.built
	b.query.Set("")
	tester.Frame()
	if b.built-beforeBuilt > 50 {
		t.Fatalf("built %d rows", b.built-beforeBuilt)
	}
	items := b.results.Peek()
	first := collections[b.set.Peek()].Icons[items[0].index]
	click(first.Name + " · " + first.ID)
	tester.Key(0, ui.KeyEnd)
	if b.selected.Peek() != items[len(items)-1].key {
		t.Fatalf("keyboard End: %q, want %q", b.selected.Peek(), items[len(items)-1].key)
	}
	tester.Key(0, ui.KeyHome)
	if b.selected.Peek() != items[0].key {
		t.Fatalf("keyboard Home failed: %q, want %q", b.selected.Peek(), items[0].key)
	}
	if u := tester.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
	if w := tester.OwnedWrites(); len(w) > 0 {
		t.Fatalf("owned signal writes: %v", w)
	}
	if se := tester.StaticEffects(); len(se) > 0 {
		t.Fatalf("static effects: %v", se)
	}
	if path := os.Getenv("MYGO_BROWSER_PREVIEW"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, tester.Image()); err != nil {
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTwemojiRasterCacheBounded(t *testing.T) {
	b := newBrowser()
	tester := ui.NewTester(b.view, 1060, 760)
	if err := tester.Click("Collection twemoji"); err != nil {
		t.Fatal(err)
	}
	items := b.results.Peek()
	if len(items) < 100 {
		t.Fatalf("expected at least 100 twemoji icons, got %d", len(items))
	}
	for i := range 100 {
		b.selected.Set(items[i].key)
		b.list.ScrollTo(i, 0)
		tester.Frame()
		if b.rasters.order.Len() > maxRasterEntries || b.rasters.totalBytes > maxRasterBytes {
			t.Fatalf("raster cache exceeded bounds during scroll: entries=%d bytes=%d", b.rasters.order.Len(), b.rasters.totalBytes)
		}
	}
	for sz := 112; sz <= 128; sz++ {
		b.size.Set(float64(sz))
		tester.Frame()
		if b.rasters.order.Len() > maxRasterEntries || b.rasters.totalBytes > maxRasterBytes {
			t.Fatalf("raster cache exceeded bounds at size %d: entries=%d bytes=%d", sz, b.rasters.order.Len(), b.rasters.totalBytes)
		}
	}
	if err := tester.Click("Collection lucide"); err != nil {
		t.Fatal(err)
	}
	for range 64 {
		tester.Frame()
	}
	if b.rasters.order.Len() != 0 || b.rasters.totalBytes != 0 {
		t.Fatalf("expected twemoji raster cache cleared after switching to lucide, got entries=%d bytes=%d", b.rasters.order.Len(), b.rasters.totalBytes)
	}
	if u := tester.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
	if w := tester.OwnedWrites(); len(w) > 0 {
		t.Fatalf("owned signal writes: %v", w)
	}
	if se := tester.StaticEffects(); len(se) > 0 {
		t.Fatalf("static effects: %v", se)
	}
}
