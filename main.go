// Command norocks helps a product manager steer an AI agent through
// building an application: to a spec first, then through its iterations,
// with every decision theirs. See docs/norocks/spec.md.
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/clip"
	"github.com/wolfgarnet/pixframe/crash"

	"github.com/wolfgarnet/norocks/config"
	"github.com/wolfgarnet/norocks/project"
)

func main() {
	demo := flag.Bool("demo", false, "show made-up replies: no agent is asked and nothing is saved")
	flag.Parse()

	path, err := config.Path()
	if err != nil {
		log.Fatal(err)
	}
	store, err := project.DefaultStore(config.AppName)
	if err != nil {
		log.Fatal(err)
	}
	// What was kept under the app's former name comes along. It ends here when
	// that fails: begun with nothing, it would not be looked for again.
	for _, folder := range []string{filepath.Dir(path), filepath.Dir(store.Folder)} {
		if err := config.Adopt(filepath.Join(filepath.Dir(folder), config.FormerName), folder); err != nil {
			log.Fatal(err)
		}
	}
	settings, settingsErr := config.Load(path)
	app, err := newApp(options{
		scale: ebiten.Monitor().DeviceScaleFactor(), clipboard: clip.Open(),
		store: store, settings: settings, settingsPath: path, demo: *demo,
		questionsPath: filepath.Join(filepath.Dir(path), "questions.json"),
		sizesPath:     filepath.Join(filepath.Dir(path), "sizes.json"),
	})
	if err != nil {
		log.Fatal(err)
	}
	if settingsErr != nil {
		app.window.Notices.SetProblem(sentence(settingsErr.Error()) + ". Using the defaults.")
	}
	// With no cache folder, a crash's report goes to stderr.
	if cache, err := os.UserCacheDir(); err == nil {
		crash.SetDirectory(filepath.Join(cache, config.AppName, "crashes"))
	}
	app.window.GuardCrashes()
	ebiten.SetWindowSize(1280, 820)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	pixframe.SetIcon(appIcon())
	runErr := ebiten.RunGameWithOptions(app.window, &ebiten.RunGameOptions{X11ClassName: config.AppName})
	if err := app.close(); err != nil {
		log.Print(err)
	}
	if runErr != nil {
		log.Fatal(runErr)
	}
}
