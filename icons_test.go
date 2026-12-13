package mygoicons_test

import (
	"image/color"
	"image/png"
	"os"
	"sync"
	"testing"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoicons/twemoji"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var benchmarkIcon *ui.SVG

func BenchmarkCachedIcon(b *testing.B) {
	lucide.Search()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		benchmarkIcon = lucide.Search()
	}
}

func BenchmarkFirstParse(b *testing.B) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`)
	b.ReportAllocs()
	for b.Loop() {
		benchmarkIcon = ui.MustParseSVG(source)
	}
}

func TestConcurrentFirstUse(t *testing.T) {
	const count = 32
	var results [count]*ui.SVG
	var workers sync.WaitGroup
	for i := range results {
		workers.Go(func() { results[i] = lucide.Activity() })
	}
	workers.Wait()
	for _, result := range results {
		if result == nil || result != results[0] {
			t.Fatal("concurrent calls did not share the cached SVG")
		}
	}
	if w, h := results[0].Size(); w != 24 || h != 24 {
		t.Fatalf("unexpected Lucide size %vx%v", w, h)
	}
}

func TestBundledSoftwareRendering(t *testing.T) {
	tint := ui.NewSignal(s.RGB(220, 30, 40))
	view := func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(8), s.Gap(8),
			s.Background(s.RGB(255, 255, 255)),
			s.Align(s.Start),
		).Children(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Icon(lucide.Circle()).Style(s.Width(72), s.Height(72), s.TextColor(tint)).Label("tinted")
				ui.Image(twemoji.GrinningFace()).Style(s.Width(72), s.Height(72)).Label("emoji")
				ui.Image(twemoji.FlagTaiwan()).Style(s.Width(72), s.Height(72)).Label("flag")
				ui.Image(twemoji.ShakingFace()).Style(s.Width(72), s.Height(72)).Label("clip")
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Icon(lucide.Search()).Style(s.Width(24), s.Height(24))
				ui.Icon(lucide.ArrowDown0_1()).Style(s.Width(24), s.Height(24))
				ui.Icon(lucide.ArrowDown01()).Style(s.Width(24), s.Height(24))
				ui.Image(twemoji.ArtistPalette()).Style(s.Width(48), s.Height(48))
				ui.Image(twemoji.Maracas()).Style(s.Width(48), s.Height(48))
			})
		})
	}
	tester := ui.NewTester(view, 340, 160)
	rect := func(label string) ui.Rect {
		t.Helper()
		r, ok := tester.Find(label)
		if !ok || r.W != 72 || r.H != 72 {
			t.Fatalf("%s: missing or wrong bounds %+v", label, r)
		}
		return r
	}
	circle := rect("tinted")
	pixel := func(r ui.Rect, x, y float32) color.RGBA {
		return tester.Image().RGBAAt(int(r.X+x*r.W), int(r.Y+y*r.H))
	}
	// Lucide circle is centered at (12,12), radius 10 and stroke width 2.
	if got := pixel(circle, .5, 1.0/12); got.R < 190 || got.G > 70 || got.B > 80 {
		t.Fatalf("Lucide stroke did not take red text color: %v", got)
	}
	tint.Set(s.RGB(20, 70, 220))
	tester.Frame()
	if got := pixel(circle, .5, 1.0/12); got.B < 190 || got.R > 70 {
		t.Fatalf("cached SVG did not adopt changed text color: %v", got)
	}
	emoji := rect("emoji")
	if got := pixel(emoji, .5, .25); got.R < 220 || got.G < 140 || got.B > 110 {
		t.Fatalf("Twemoji lost its yellow artwork fill: %v", got)
	}
	flag := rect("flag")
	if got := pixel(flag, .7, .7); got.R < 190 || got.G > 80 || got.B > 100 {
		t.Fatalf("Twemoji flag lost its red field: %v", got)
	}
	clip := rect("clip")
	// A clipped face has visible warm pixels and a white exterior.
	if got := pixel(clip, .5, .25); got.R < 200 || got.G < 120 || got.B > 120 {
		t.Fatalf("clipped Twemoji face is missing its artwork: %v", got)
	}
	if got := pixel(clip, 0, 0); got != (color.RGBA{255, 255, 255, 255}) {
		t.Fatalf("clip example painted outside its face: %v", got)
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
	if dm := tester.DisposedMemos(); len(dm) > 0 {
		t.Fatalf("disposed memos: %v", dm)
	}
	if path := os.Getenv("MYGO_ICONS_PREVIEW"); path != "" {
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tester.Image())
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			t.Fatal(err, closeErr)
		}
	}
}
