package oti_handlers

import (
	"encoding/json"
	"net/http"

	"github.com/404errorg6/share-all/oti"
	"github.com/libp2p/go-libp2p/core/host"
)

var (
	serverHost host.Host //Used for responding to requests from the other peer
)

type CreateKeyResponse struct {
	Success bool   `json:"success"`
	Key     string `json:"key,omitempty"`
	Message string `json:"message,omitempty"`
}

func HandleCreateKey(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Create a connection key using the OTI library
	svrHost, key, err := oti.CreateConnectKey()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(CreateKeyResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	// Persist the server host so it stays alive for handling incoming requests
	serverHost = svrHost

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(CreateKeyResponse{
		Success: true,
		Key:     key,
		Message: "Connection key created successfully",
	})
}
