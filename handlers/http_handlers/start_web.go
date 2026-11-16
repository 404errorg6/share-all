package httphandlers

import (
	"fmt"
	"net/http"

	"github.com/404errorg6/share-all/config"
	webshare "github.com/404errorg6/share-all/web_share"
)

func HandleStartWebUI(w http.ResponseWriter, req *http.Request) {
	if config.MiniServer.IsRunning && config.MiniServer.Conn != nil {
		config.SendJSON(w, config.MiniServer.Conn.Addr)
		return
	}

	host, err := config.GetHost()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Initialize miniserver
	config.MiniServer.Conn = &http.Server{
		Addr:    host + ":" + "8080",
		Handler: webshare.MiniMux(),
	}

	config.MiniServer.IsRunning = true
	config.LogsCh <- fmt.Sprintf("Starting web-share on %v...", config.MiniServer.Conn.Addr)

	go func() {
		err := config.MiniServer.Conn.ListenAndServe()
		if err != nil {
			config.LogsCh <- err.Error()
		}
	}()

	config.SendJSON(w, config.MiniServer.Conn.Addr)
}
