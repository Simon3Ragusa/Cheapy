//go:build !web

// Window version (Wails): the one used on Windows and as the Mac app.
// The server version for the browser is in web.go (go build -tags web).
package main

import (
	"context"
	"embed"
	"os"
	"path/filepath"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"Cheapy/app"
)

//go:embed all:frontend/dist
var assets embed.FS

// App: the methods of app.App, exposed to the frontend as window.go.main.App.*
type App struct{ *app.App }

// window implements app.UI with the native functions of Wails.
type window struct{ ctx context.Context }

func (w *window) ChooseFolder(title, initial string) (string, error) {
	return runtime.OpenDirectoryDialog(w.ctx, runtime.OpenDialogOptions{Title: title, DefaultDirectory: initial})
}

func (w *window) Emit(event string, data any) {
	if w.ctx != nil {
		runtime.EventsEmit(w.ctx, event, data)
	}
}

func (w *window) Quit() {
	if w.ctx != nil {
		runtime.Quit(w.ctx)
	}
}

// Preferred size of the window; smaller if the screen is smaller (laptop with scaling, e.g. 1920×1080 at 125%
// = 1536×864, minus the taskbar): the window always fits and opens centered.
const (
	windowWidth, windowHeight       = 1360, 860
	windowMinWidth, windowMinHeight = 1100, 640
	screenShare                     = 0.9 // at most 90% of the screen: leaves room for the taskbar / the Dock
)

// fitSize: the window size for a screen of sw×sh (0 = unknown: the preferred size).
func fitSize(sw, sh int) (w, h, minW, minH int) {
	w, h, minW, minH = windowWidth, windowHeight, windowMinWidth, windowMinHeight
	if sw > 0 {
		w = min(w, int(float64(sw)*screenShare))
		minW = min(minW, w)
	}
	if sh > 0 {
		h = min(h, int(float64(sh)*screenShare))
		minH = min(minH, h)
	}
	return
}

// fitWindow adapts the (still hidden) window to the screen it opens on, then shows it.
func fitWindow(ctx context.Context) {
	defer runtime.WindowShow(ctx)
	screens, err := runtime.ScreenGetAll(ctx)
	if err != nil {
		return
	}
	var sw, sh int
	for _, s := range screens {
		if s.IsCurrent || (s.IsPrimary && sw == 0) {
			sw, sh = s.Size.Width, s.Size.Height
		}
	}
	w, h, minW, minH := fitSize(sw, sh)
	runtime.WindowSetMinSize(ctx, minW, minH)
	runtime.WindowSetSize(ctx, w, h)
	runtime.WindowCenter(ctx)
}

// Reuse the WebView profile of the installed app so its theme preference survives the rename.
func windowsOptions() *windows.Options {
	if goruntime.GOOS != "windows" || os.Getenv("CHEAPY_HOME") != "" || os.Getenv("FINANCETRACKER_HOME") != "" {
		return nil
	}
	base := os.Getenv("APPDATA")
	if base == "" {
		return nil
	}
	current := filepath.Join(base, "Cheapy.exe")
	if _, err := os.Stat(current); os.IsNotExist(err) {
		for _, name := range []string{"FinanceTracker.exe", "FinanceTracker-windows.exe"} {
			path := filepath.Join(base, name)
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				return &windows.Options{WebviewUserDataPath: path}
			}
		}
	}
	return &windows.Options{WebviewUserDataPath: current}
}

func main() {
	app.Mode = "window"
	ui := &window{}
	a := app.New(ui)
	// on Mac the standard menus are needed: without "Edit" ⌘C / ⌘V do not work in the fields
	var bar *menu.Menu
	if goruntime.GOOS == "darwin" {
		bar = menu.NewMenu()
		bar.Append(menu.AppMenu())
		bar.Append(menu.EditMenu())
		bar.Append(menu.WindowMenu())
	}
	err := wails.Run(&options.App{
		Title:            "Cheapy",
		Width:            windowWidth,
		Height:           windowHeight,
		MinWidth:         windowMinWidth,
		MinHeight:        windowMinHeight,
		StartHidden:      true, // shown by fitWindow, already at the right size
		Menu:             bar,
		Windows:          windowsOptions(),
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 246, G: 246, B: 243, A: 1},
		OnStartup:        func(ctx context.Context) { ui.ctx = ctx; fitWindow(ctx); app.Start(a) },
		OnShutdown:       func(context.Context) { app.Close(a) },
		Bind:             []interface{}{&App{a}},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
