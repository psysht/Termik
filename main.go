package main

import (
	"embed"
	"log"
	"os"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"termik/internal/app"
)

//go:embed all:frontend/dist
var assets embed.FS

func hasMinimizedFlag(args []string) bool {
	for _, arg := range args {
		switch strings.ToLower(strings.TrimSpace(arg)) {
		case "--minimized", "-minimized", "--tray", "-tray", "--hidden":
			return true
		}
	}
	return false
}

func main() {
	application, err := app.New()
	if err != nil {
		log.Fatalf("Не удалось запустить Termik: %v", err)
	}

	startHidden := hasMinimizedFlag(os.Args[1:])

	err = wails.Run(&options.App{
		Title:       "Termik",
		Width:       1360,
		Height:      840,
		MinWidth:    960,
		MinHeight:   600,
		StartHidden: startHidden,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: application.SingleInstanceID(),
			OnSecondInstanceLaunch: func(secondInstanceData options.SecondInstanceData) {
				if !hasMinimizedFlag(secondInstanceData.Args) {
					application.ShowWindow()
				}
			},
		},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 15, G: 17, B: 23, A: 255},
		OnStartup:        application.Startup,
		OnBeforeClose:    application.BeforeClose,
		OnShutdown:       application.Shutdown,
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: false,
			CSSDropProperty:    "--wails-drop-target",
			CSSDropValue:       "drop",
		},
		Bind: []any{
			application,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			Theme:                windows.SystemDefault,
		},
	})
	if err != nil {
		log.Fatalf("Ошибка Wails: %v", err)
	}
}
