package mygoicons_test

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoicons/twemoji"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Example() {
	tester := ui.NewTester(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Icon(lucide.Search()).Style(s.Width(16), s.Height(16)).Label("Search")
			ui.Image(twemoji.GrinningFace()).Style(s.Width(24), s.Height(24))
		})
	}, 80, 32)
	_, found := tester.Find("Search")
	fmt.Println(found)
	// Output: true
}
