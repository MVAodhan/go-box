package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"go-sbx/internal/keychain"
	"go-sbx/internal/store"
	"go-sbx/internal/upstash"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dbPath, err := store.DefaultPath()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.New(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	// Key precedence: environment variable first, macOS keychain second.
	var cfg upstash.Config
	if os.Getenv(upstash.EnvAPIKey) == "" {
		if k, err := keychain.Lookup(); err == nil && k != "" {
			cfg.APIKey = k
		}
	}
	sandboxSvc := NewSandboxService(st, upstash.NewClient(cfg))

	app := application.New(application.Options{
		Name:        "Go Box",
		Description: "Orchestrate cloud sandboxes on Upstash Box",
		Services: []application.Service{
			application.NewService(sandboxSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	sandboxSvc.bind(app)
	sandboxSvc.start()

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Go Box",
		Width:  1100,
		Height: 720,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
