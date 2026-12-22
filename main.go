package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"myerp/internal/erp"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	service, err := erp.NewERPService()
	if err != nil {
		log.Fatalf("initialise ERP database: %v", err)
	}

	app := application.New(application.Options{
		Name:        "MyERP",
		Description: "Local-first business management system",
		Services: []application.Service{
			application.NewService(service),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "MyERP - Business Management",
		Width:            1440,
		Height:           900,
		BackgroundColour: application.NewRGB(246, 248, 251),
		URL:              "/",
	})

	runErr := app.Run()
	closeErr := service.Close()
	if runErr != nil {
		log.Fatalf("run MyERP: %v", runErr)
	}
	if closeErr != nil {
		log.Printf("close ERP database: %v", closeErr)
	}
}
