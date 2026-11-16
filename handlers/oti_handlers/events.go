package oti_handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type TransferEvent struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Percent     float64 `json:"percent"`
	Written     int64   `json:"written"`
	TotalSize   int64   `json:"total_size"`
	IsComplete  bool    `json:"is_complete"`
	IsDownload  bool    `json:"is_download"`
}

var (
	eventCh     = make(chan TransferEvent, 100)
	clients     = make(map[chan TransferEvent]bool)
	clientsMutex sync.RWMutex
)

func EmitTransferEvent(event TransferEvent) {
	eventCh <- event
}

func HandleEvents(w http.ResponseWriter, req *http.Request) {
	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Create a channel for this client
	clientCh := make(chan TransferEvent, 10)

	// Register client
	clientsMutex.Lock()
	clients[clientCh] = true
	clientsMutex.Unlock()

	// Send initial connected message
	fmt.Fprintf(w, "data: {\"type\":\"connected\"}\n\n")
	w.(http.Flusher).Flush()

	// Handle client disconnect
	defer func() {
		clientsMutex.Lock()
		delete(clients, clientCh)
		clientsMutex.Unlock()
		close(clientCh)
	}()

	// Broadcast events to this client
	for {
		select {
		case <-req.Context().Done():
			return
		case event, ok := <-clientCh:
			if !ok {
				return
			}
			data, err := json.Marshal(event)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", data)
			w.(http.Flusher).Flush()
		}
	}
}

func init() {
	// Start event broadcaster
	go func() {
		for event := range eventCh {
			clientsMutex.RLock()
			for clientCh := range clients {
				select {
				case clientCh <- event:
				default:
					// Client channel full, skip
				}
			}
			clientsMutex.RUnlock()
		}
	}()
}
