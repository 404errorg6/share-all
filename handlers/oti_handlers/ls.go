package oti_handlers

import (
	"encoding/json"
	"net/http"

	"github.com/404errorg6/share-all/config"
	"github.com/404errorg6/share-all/oti"
)

type LSRequest struct {
	RemotePath string `json:"remote_path"`
}

type LSResponse struct {
	Success bool                   `json:"success"`
	Message string                 `json:"message,omitempty"`
	Entries []config.FSObject      `json:"entries,omitempty"`
}

func HandleLS(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if serverInfo == nil || clientHost == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(LSResponse{
			Success: false,
			Message: "Not connected to any peer. Connect first.",
		})
		return
	}

	var lsReq LSRequest
	if err := json.NewDecoder(req.Body).Decode(&lsReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	remotePath := lsReq.RemotePath
	if remotePath == "" {
		remotePath = "."
	}

	entries, err := oti.RemoteLS(clientHost, serverInfo, remotePath)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(LSResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(LSResponse{
		Success: true,
		Entries: entries,
	})
}