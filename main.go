package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/JePhyllisCyber/AutoAgent/internal/config"
	"github.com/JePhyllisCyber/AutoAgent/internal/db"
	"github.com/JePhyllisCyber/AutoAgent/internal/logging"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	defer logging.RecoverPanic("main", func() {
		logging.ErrorPersist("Application terminated due to unhandled panic")
	})

	// Load configuration
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to get working directory: %v\n", err)
		os.Exit(1)
	}
	if _, err := config.Load(cwd, false); err != nil {
		// Config validation may fail when no LLM provider is configured yet.
		// This is OK for the desktop app — the user will be guided to the
		// welcome/settings page to configure an API key.
		// Do NOT exit — the Wails window must still open.
		fmt.Fprintf(os.Stderr, "WARN: %v\n", err)
	}

	// Connect to database (runs goose migrations)
	conn, err := db.Connect()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to connect database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	// Create Wails app binding
	wailsApp := &WailsApp{
		conn: conn,
	}

	// Launch Wails desktop application
	if err := wails.Run(&options.App{
		Title:     "天璇AutoAgent编程系统",
		Width:     1280,
		Height:    800,
		MinWidth:  960,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  wailsApp.startup,
		OnShutdown: wailsApp.shutdown,
		Bind: []interface{}{
			wailsApp,
		},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "tianxuan-autoagent-desktop-v1",
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
	}); err != nil {
		fmt.Fprintf(os.Stderr, "failed to start application: %v\n", err)
		os.Exit(1)
	}
}
