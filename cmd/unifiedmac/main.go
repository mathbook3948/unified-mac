package main

import (
	"fyne.io/fyne/v2/app"

	"github.com/mathbook3948/unified-mac/internal/macos"
)

const appID = "io.github.mathbook3948.unifiedmac"

func main() {
	a := app.NewWithID(appID)
	a.Lifecycle().SetOnStarted(func() {
		macos.SetAccessory()
		icon := macos.NewStatusItem("UnifiedMac")
		icon.SetSymbol("square.grid.2x2", "UnifiedMac")
		icon.SetMenu([]macos.MenuItem{
			{Title: "UnifiedMac 종료", Key: "q", OnClick: a.Quit},
		})
	})
	a.Run()
}
