// Command productmanager helps a product manager steer an AI agent through
// building an application: to a spec first, then through its iterations,
// with every decision theirs. See docs/product-manager/spec.md.
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/clip"
	"github.com/wolfgarnet/pixframe/crash"
)

const appName = "productmanager"

func main() {
	app, err := newApp(ebiten.Monitor().DeviceScaleFactor(), clip.Open())
	if err != nil {
		log.Fatal(err)
	}
	// With no cache folder, a crash's report goes to stderr.
	if cache, err := os.UserCacheDir(); err == nil {
		crash.SetDirectory(filepath.Join(cache, appName, "crashes"))
	}
	app.window.GuardCrashes()
	ebiten.SetWindowSize(1280, 820)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	pixframe.SetIcon(appIcon())
	if err := ebiten.RunGameWithOptions(app.window, &ebiten.RunGameOptions{X11ClassName: appName}); err != nil {
		log.Fatal(err)
	}
}
