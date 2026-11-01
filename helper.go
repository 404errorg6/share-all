package main

import (
	"fmt"
	"github.com/404errorg6/share-all/internal/config"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Register events
func StartEventSystem(app *application.App, win *application.WebviewWindow) {
	application.RegisterEvent[config.ServerDiscoveryInfo](config.CLIENT_DISCOVERED_EVENT)
	application.RegisterEvent[config.TransferInfo](config.TRANSFERS_ONGOING_EVENT)
	application.RegisterEvent[config.TransferInfo](config.TRANSFERS_COMPLETED_EVENT)

	win.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		files := event.Context().DroppedFiles()
		app.Event.Emit("item-dropped", files)
	},
	)

	// Logs events
	go func() {
		time.Sleep(2 * time.Second) //Wait for frontend start before sending logs
		for log := range config.LogsCh {
			log = fmt.Sprintf("[LOGS]: %v\n", log)
			fmt.Print(log)
			app.Event.Emit("Logs", log)
		}
	}()
}
