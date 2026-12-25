package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	appservice "scenekit/internal/application"
	"scenekit/internal/assets"
	"scenekit/internal/desktop"
)

// Wails embeds the built frontend so the packaged application runs offline.
//
//go:embed all:frontend/dist
var assetsFS embed.FS

func main() {
	media := assets.NewRegistry()
	workspaces := appservice.NewService(appservice.Options{Media: media})
	app := application.New(application.Options{
		Name:        "SceneKit",
		Description: "Local desktop visual novel editor",
		Assets: application.AssetOptions{
			Handler: media.Handler(application.AssetFileServerFS(assetsFS)),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	app.RegisterService(application.NewService(desktop.NewWorkspaceService(app, workspaces)))

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "SceneKit",
		Width:            1280,
		Height:           800,
		MinWidth:         960,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(251, 248, 244),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
