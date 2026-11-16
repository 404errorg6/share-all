package oti_handlers

import (
	"encoding/json"
	"net/http"

	"github.com/404errorg6/share-all/oti"
	"github.com/libp2p/go-libp2p/core/host"
)

var (
	clientHost host.Host
)

type ConnectRequest struct {
	Key string `json:"key"`
}

type ConnectResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

func HandleConnect(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var connectReq ConnectRequest
	if err := json.NewDecoder(req.Body).Decode(&connectReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Connect to peer using the key
	h, info, err := oti.ConnectUsingKey(connectReq.Key)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ConnectResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	// Persist the connection so transfer handlers can use it
	clientHost = h
	serverInfo = info

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ConnectResponse{
		Success: true,
		Message: "Connected to peer successfully",
	})
}
