package oti_handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/404errorg6/share-all/config"
	"github.com/404errorg6/share-all/ftp/client"
	"github.com/betamos/zeroconf"
)

var (
	discoveryMutex      sync.Mutex
	discoveryCtx         context.Context
	discoveryCancel     context.CancelFunc
	stopDiscoveryChan   = make(chan bool, 1)
	discoveredServers   []config.ServerDiscoveryInfo
)

type DiscoveryRequest struct {
	Action string `json:"action"` // "start" or "stop"
}

type DiscoveryResponse struct {
	Success bool                           `json:"success"`
	Message string                         `json:"message"`
	Servers []config.ServerDiscoveryInfo   `json:"servers,omitempty"`
}

func HandleDiscovery(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var discoveryReq DiscoveryRequest
	if err := json.NewDecoder(req.Body).Decode(&discoveryReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	discoveryMutex.Lock()
	defer discoveryMutex.Unlock()

	switch discoveryReq.Action {
	case "start":
		startDiscovery()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(DiscoveryResponse{
			Success: true,
			Message: "Discovery started",
		})
	case "stop":
		sendStopSignal()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(DiscoveryResponse{
			Success: true,
			Message: "Discovery stopped",
		})
	case "list":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(DiscoveryResponse{
			Success: true,
			Servers: discoveredServers,
		})
	default:
		http.Error(w, "Invalid action. Use 'start', 'stop', or 'list'", http.StatusBadRequest)
	}
}

func startDiscovery() {
	// Stop any existing discovery
	if discoveryCancel != nil {
		discoveryCancel()
	}

	// Drain any pending stop signals to start fresh
	select {
	case <-stopDiscoveryChan:
	default:
	}

	discoveryCtx, discoveryCancel = context.WithCancel(context.Background())

	go func() {
		discovery, err := zeroconf.New().Browse(
			func(entry zeroconf.Event) {
				config.LogsCh <- fmt.Sprintln(entry.Op, entry.Name)

				svrInfo, err := client.ConvertEntryToServerInfo(entry)
				if err != nil {
					config.LogsCh <- err.Error()
					return
				}

				// Add to discovered servers list
				discoveryMutex.Lock()
				discoveredServers = append(discoveredServers, svrInfo)
				discoveryMutex.Unlock()
			},
			zeroconf.NewType(config.SERVICE),
		).Open()

		if err != nil {
			config.LogsCh <- fmt.Sprintf("Discovery error: %v", err)
			return
		}
		defer discovery.Close()

		// Wait for stop signal
		select {
		case <-stopDiscoveryChan:
		case <-discoveryCtx.Done():
		}
		config.LogsCh <- "Exited discovery"
	}()
}

func sendStopSignal() {
	select {
	case stopDiscoveryChan <- true:
	default:
		// Channel already has a stop signal or nobody is listening
	}

	if discoveryCancel != nil {
		discoveryCancel()
		discoveryCancel = nil
	}
}
