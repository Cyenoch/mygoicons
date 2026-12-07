// Command native is an offline, virtualized icon browser built with MyGo's public UI.
package main

import (
	"container/list"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/catalog"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type entry = catalog.Icon

var collections = catalog.All()

const (
	maxRasterEntries = 96
	maxRasterBytes   = 4 << 20
)

type resultItem struct {
	key   string
	set   int
	index int
}

type selectedIcon struct {
	ok  bool
	set int
	idx int
}

type filterKey struct {
	set   int
	query string
}

type rasterKey struct {
	svg *ui.SVG
	w   int
	h   int
}

type rasterEntry struct {
	key   rasterKey
	bmp   *ui.Bitmap
	bytes int
}

// rasterCache bounds colored SVG bitmaps in the browser because MyGo's
// built-in SVG picture cache currently retains every rendered size.
type rasterCache struct {
	maxEntries int
	maxBytes   int
	totalBytes int
	order      *list.List
	items      map[rasterKey]*list.Element
}

func newRasterCache(maxEntries, maxBytes int) *rasterCache {
	return &rasterCache{
		maxEntries: maxEntries,
		maxBytes:   maxBytes,
		order:      list.New(),
		items:      make(map[rasterKey]*list.Element),
	}
}

func fitPixelSize(svg *ui.SVG, px int) (int, int) {
	sw, sh := svg.Size()
	if sw <= 0 || sh <= 0 || sw == sh {
		return px, px
	}
	if sw > sh {
		return px, max(1, int(math.Round(float64(px)*float64(sh)/float64(sw))))
	}
	return max(1, int(math.Round(float64(px)*float64(sw)/float64(sh)))), px
}

func (c *rasterCache) get(svg *ui.SVG, px int) *ui.Bitmap {
	if svg == nil || px <= 0 {
		return nil
	}
	w, h := fitPixelSize(svg, px)
	key := rasterKey{svg: svg, w: w, h: h}
	if el, ok := c.items[key]; ok {
		c.order.MoveToFront(el)
		return el.Value.(*rasterEntry).bmp
	}
	rgba := svg.Image(w, h, nil)
	bmp := ui.NewBitmap(rgba)
	size := len(rgba.Pix)
	for c.order.Len() > 0 && (c.order.Len() >= c.maxEntries || c.totalBytes+size > c.maxBytes) {
		back := c.order.Back()
		evicted := c.order.Remove(back).(*rasterEntry)
		delete(c.items, evicted.key)
		c.totalBytes -= evicted.bytes
	}
	entry := &rasterEntry{key: key, bmp: bmp, bytes: size}
	c.items[key] = c.order.PushFront(entry)
	c.totalBytes += size
	return bmp
}

func (c *rasterCache) clear() {
	if c.order.Len() == 0 {
		return
	}
	c.order.Init()
	clear(c.items)
	c.totalBytes = 0
}

var (
	pageStyle    = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Background(s.RGB(248, 248, 248)), s.TextColor(s.RGB(10, 10, 10)))
	topBarStyle  = s.Of(s.Align(s.Center), s.Gap(12))
	splitStyle   = s.Of(s.Grow(1), s.Height(0), s.Gap(12))
	listColStyle = s.Of(s.Grow(1), s.Width(0), s.Height(s.Fill), s.Gap(8))
	listStyle    = s.Of(s.Grow(1), s.Height(0), s.MinHeight(120))
	rowStyle     = s.Of(s.Height(60), s.Gap(12), s.Align(s.Center), s.Padding(8))
	detailStyle  = s.Of(s.Width(360), s.NoShrink(true), s.Gap(12), s.Padding(16), s.Background(s.RGB(255, 255, 255)))
	stageStyle   = s.Of(s.Height(180), s.Align(s.Center), s.Justify(s.Center))
	previewLight = s.Of(s.Background(s.RGB(248, 248, 248)), s.TextColor(s.RGB(29, 95, 191)))
	previewDark  = s.Of(s.Background(s.RGB(24, 24, 24)), s.TextColor(s.RGB(235, 235, 235)))
)

type browser struct {
	set      *ui.Signal[int]
	query    *ui.Signal[string]
	results  *ui.Memo[[]resultItem]
	selected *ui.Signal[string]
	cur      *ui.Memo[selectedIcon]
	chosen   *ui.Set[string]
	size     *ui.Signal[float64]
	dark     *ui.Signal[bool]
	status   *ui.Signal[string]
	list     *ui.ListElement[resultItem, string]
	rasters  *rasterCache
	built    int
}

func newBrowser() *browser {
	b := &browser{
		set:      ui.NewSignal(0),
		query:    ui.NewSignal(""),
		selected: ui.NewSignal(""),
		chosen:   ui.NewSet[string](),
		size:     ui.NewSignal(48.0),
		dark:     ui.NewSignal(false),
		status:   ui.NewSignal(""),
		rasters:  newRasterCache(maxRasterEntries, maxRasterBytes),
	}
	b.results = ui.NewMemoFunc(func() []resultItem {
		setIdx := b.set.Get()
		set := collections[setIdx]
		q := strings.ToLower(strings.TrimSpace(b.query.Get()))
		var out []resultItem
		for i, e := range set.Icons {
			if strings.Contains(strings.ToLower(e.Name), q) || strings.Contains(e.ID, q) {
				out = append(out, resultItem{
					key:   set.Prefix + ":" + e.Name,
					set:   setIdx,
					index: i,
				})
			}
		}
		return out
	}, slices.Equal)
	b.cur = ui.NewMemo(func() selectedIcon {
		key := b.selected.Get()
		if key == "" {
			return selectedIcon{}
		}
		for _, item := range b.results.Get() {
			if item.key == key {
				return selectedIcon{ok: true, set: item.set, idx: item.index}
			}
		}
		return selectedIcon{}
	})
	if items := b.results.Peek(); len(items) > 0 {
		b.selected.Set(items[0].key)
	}
	return b
}

func (b *browser) current() (entry, bool) {
	it := b.cur.Peek()
	if !it.ok {
		return entry{}, false
	}
	return collections[it.set].Icons[it.idx], true
}

func (b *browser) copy(c *ui.Context, text, description string) {
	c.WriteClipboard(text)
	msg := "Copied " + description
	b.status.Set(msg)
	c.Announce(msg)
}

func (b *browser) selectedIDs() []string {
	var ids []string
	prefix := collections[b.set.Get()].Prefix + ":"
	for _, key := range b.chosen.Keys() {
		if strings.HasPrefix(key, prefix) {
			ids = append(ids, strings.TrimPrefix(key, prefix))
		}
	}
	slices.Sort(ids)
	return ids
}

func usage(set catalog.Collection, e entry, size int) string {
	widget := "Icon"
	if set.Colored {
		widget = "Image"
	}
	return fmt.Sprintf(`package main

import (
    "log"
    "github.com/egoist/mygo"
    s "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
    "github.com/Cyenoch/mygoicons/%s"
)

func main() {
    mygo.App.WhenReady(func() {
        w := mygo.NewWindow(mygo.WindowOptions{Title: "Icon", Width: 320, Height: 240,
            Content: ui.View(func() {
                ui.%s(%s.%s()).Style(s.Width(%d), s.Height(%d)).Label(%q)
            }),
        })
        w.Show()
    })
    if err := mygo.App.Run(); err != nil { log.Fatal(err) }
}
`, set.Prefix, widget, set.Prefix, e.Name, size, size, e.ID)
}

func (b *browser) showRowIcon(set catalog.Collection, e entry, size float32) {
	if set.Colored {
		bmp := b.rasters.get(e.SVG(), int(math.Round(float64(size)))*2)
		ui.Image(bmp).Style(s.Width(size), s.Height(size)).Label(e.ID)
	} else {
		ui.Icon(e.SVG()).Style(s.Width(size), s.Height(size)).Label(e.ID)
	}
}

func (b *browser) view() {
	c := ui.Current()
	theme := ui.LightTheme()
	theme.Accent, theme.AccentHover, theme.AccentPressed = s.RGB(32, 32, 32), s.RGB(55, 55, 55), s.RGB(10, 10, 10)
	theme.TextMuted = s.RGB(95, 95, 95)
	c.SetTheme(theme)

	ui.Watch(func() filterKey {
		return filterKey{set: b.set.Get(), query: b.query.Get()}
	}, func(cur, prev filterKey) {
		if cur.set != prev.set {
			b.rasters.clear()
		}
		items := b.results.Peek()
		if len(items) > 0 {
			b.selected.Set(items[0].key)
		} else {
			b.selected.Set("")
		}
		if b.list != nil {
			b.list.ScrollTo(0, s.Start)
		}
	})

	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(topBarStyle).Children(func() {
			ui.Text("mygoicons").Style(s.FontSize(24))
			for i := range collections {
				ui.Button(collections[i].Prefix).Label("Collection " + collections[i].Prefix).OnClick(func() {
					b.set.Set(i)
					b.status.Set("")
				})
			}
			ui.Spacer()
			ui.Button("Copy -icons list").OnClick(func() {
				ids := b.selectedIDs()
				if len(ids) == 0 {
					b.status.Set("Select icons with the checkboxes first")
					return
				}
				b.copy(c, strings.Join(ids, ","), "selected Iconify IDs")
			})
		})
		ui.Text(func() string {
			set := collections[b.set.Get()]
			return fmt.Sprintf("%s %s · %s", set.Prefix, set.Version, set.License)
		}).Style(s.FontSize(14))
		ui.Row().Style(topBarStyle).Children(func() {
			ui.TextInput(b.query).Placeholder("Go function or Iconify ID").Label("Search icons").AutoFocus().Style(s.Width(360))
			ui.Text(func() string {
				return fmt.Sprintf("%d results · %d selected", len(b.results.Get()), len(b.selectedIDs()))
			}).Style(s.FontSize(14))
			ui.Button("Clear selection").OnClick(func() {
				b.chosen.Clear()
				b.status.Set("Selection cleared")
			})
		})
		// 24px outer margins, a flexible list, a 12px gutter and 360px detail pane.
		ui.Row().Style(splitStyle).Children(func() {
			ui.Column().Style(listColStyle).Children(func() {
				ui.Show(func() bool { return len(b.results.Get()) == 0 }, func() {
					ui.Text("No icons match. Try a Go name such as Search or an ID such as arrow-right.").Label("No search results")
				}, func() {
					b.list = ui.List(b.results, func(it resultItem) string { return it.key }, func(it resultItem, _ ui.ListRow) {
						b.built++
						set := collections[it.set]
						e := set.Icons[it.index]
						key := set.Prefix + ":" + e.ID
						chosen := ui.NewSignal(b.chosen.PeekHas(key))
						ui.Watch(func() bool { return b.chosen.Has(key) }, func(in, _ bool) {
							chosen.Set(in)
						})
						ui.Row().Style(rowStyle).Children(func() {
							ui.Checkbox(chosen, "").Label("Include " + e.ID).OnChange(func() {
								b.chosen.Set(key, chosen.Peek())
							})
							b.showRowIcon(set, e, 28)
							ui.Column().Style(s.Gap(4)).Children(func() {
								ui.Text(e.Name).Style(s.FontSize(14))
								ui.Text(e.ID).Style(s.FontSize(12))
							})
						})
					}).Select(b.selected).RowHeight(60).RowLabel(func(it resultItem) string {
						e := collections[it.set].Icons[it.index]
						return e.Name + " · " + e.ID
					}).Label("Icon results").Style(listStyle)
					ui.Text("Arrow keys select · Space toggles a checkbox · Tab moves between controls").Style(s.FontSize(12))
				})
			})
			ui.Column().Style(detailStyle).Children(func() {
				ui.Show(func() bool { return b.cur.Get().ok }, func() {
					ui.Text(func() string {
						if it := b.cur.Get(); it.ok {
							return collections[it.set].Icons[it.idx].Name
						}
						return ""
					}).Style(s.FontSize(18))
					ui.Text(func() string {
						if it := b.cur.Get(); it.ok {
							set := collections[it.set]
							return set.Prefix + ":" + set.Icons[it.idx].ID
						}
						return ""
					}).Style(s.FontSize(14))
					ui.Column().Style(stageStyle, s.Dynamic(func() s.Attr {
						if b.dark.Get() {
							return previewDark
						}
						return previewLight
					})).Children(func() {
						ui.DynamicOn(b.cur.Get, func(it selectedIcon) {
							if !it.ok {
								return
							}
							set := collections[it.set]
							e := set.Icons[it.idx]
							sz := func() s.Length { return s.Px(float32(b.size.Get())) }
							if set.Colored {
								ui.Image(func() ui.ImageSource {
									return b.rasters.get(e.SVG(), int(math.Round(b.size.Get()))*2)
								}).Style(s.Width(sz), s.Height(sz)).Label(e.ID)
							} else {
								ui.Icon(e.SVG()).Style(s.Width(sz), s.Height(sz)).Label(e.ID)
							}
						})
					})
					ui.Textf("Preview size: %.0f px", b.size).Style(s.FontSize(14))
					ui.StepSlider(b.size, 16, 128, 1).Label("Icon size")
					ui.Checkbox(b.dark, "Dark preview background")
					ui.Text(func() string {
						if it := b.cur.Get(); it.ok {
							set := collections[it.set]
							return set.Prefix + "." + set.Icons[it.idx].Name + "()"
						}
						return ""
					}).Style(s.FontSize(14))
					ui.Button("Copy accessor").OnClick(func() {
						if it := b.cur.Peek(); it.ok {
							set := collections[it.set]
							b.copy(c, set.Prefix+"."+set.Icons[it.idx].Name+"()", "accessor")
						}
					})
					ui.Button("Copy complete Go app").OnClick(func() {
						if it := b.cur.Peek(); it.ok {
							set := collections[it.set]
							b.copy(c, usage(set, set.Icons[it.idx], int(b.size.Peek())), "complete Go app")
						}
					})
					ui.Text("Lucide uses ui.Icon for text color. Twemoji uses ui.Image for original colors.").Style(s.FontSize(14))
				}, func() {
					ui.Text("Select an icon to preview")
				})
			})
		})
		ui.Text(b.status).Style(s.FontSize(14)).Label("Copy status")
	})
}

func main() {
	capture := flag.String("capture", "", "capture a native window frame to PNG, then exit")
	flag.Parse()
	b := newBrowser()
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{Title: "mygoicons — Icon browser", Width: 1060, Height: 760, MinWidth: 960, MinHeight: 720, Content: ui.View(b.view)})
		if *capture != "" {
			w.OnReadyToShow(func() {
				w.Show()
				data, err := w.CapturePage()
				if err != nil {
					log.Fatal(err)
				}
				if err = os.WriteFile(*capture, data, 0o644); err != nil {
					log.Fatal(err)
				}
				log.Println("Native window rendered and captured")
				w.Close()
				mygo.App.Quit()
			})
		}
		w.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
