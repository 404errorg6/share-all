package oti_handlers

import (
	"encoding/json"
	"net/http"

	"github.com/404errorg6/share-all/oti"
	"github.com/libp2p/go-libp2p/core/peer"
)

var (
	serverInfo *peer.AddrInfo
)

type SendRequest struct {
	LocalFilePath  string `json:"local_path"`
	RemoteDirPath  string `json:"remote_path"`
}

type ReceiveRequest struct {
	LocalDirPath   string `json:"local_path"`
	RemoteFilePath string `json:"remote_path"`
}

type TransferResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

func HandleSend(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var sendReq SendRequest
	if err := json.NewDecoder(req.Body).Decode(&sendReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if serverInfo == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(TransferResponse{
			Success: false,
			Message: "Not connected to any peer. Connect first.",
		})
		return
	}

	// Emit start event
	EmitTransferEvent(TransferEvent{
		Name:       sendReq.LocalFilePath,
		IsDownload: false,
	})

	err := oti.SendFileToRemote(clientHost, serverInfo, sendReq.LocalFilePath, sendReq.RemoteDirPath)
	if err != nil {
		// Emit error event
		EmitTransferEvent(TransferEvent{
			Name:       sendReq.LocalFilePath,
			IsComplete: true,
			IsDownload: false,
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(TransferResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	// Emit complete event
	EmitTransferEvent(TransferEvent{
		Name:       sendReq.LocalFilePath,
		IsComplete: true,
		IsDownload: false,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TransferResponse{
		Success: true,
		Message: "File sent successfully",
	})
}

func HandleReceive(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var recvReq ReceiveRequest
	if err := json.NewDecoder(req.Body).Decode(&recvReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if serverInfo == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(TransferResponse{
			Success: false,
			Message: "Not connected to any peer. Connect first.",
		})
		return
	}

	// Emit start event
	EmitTransferEvent(TransferEvent{
		Name:       recvReq.RemoteFilePath,
		IsDownload: true,
	})

	err := oti.RecvFileFromRemote(clientHost, serverInfo, recvReq.LocalDirPath, recvReq.RemoteFilePath)
	if err != nil {
		// Emit error event
		EmitTransferEvent(TransferEvent{
			Name:       recvReq.RemoteFilePath,
			IsComplete: true,
			IsDownload: true,
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(TransferResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	// Emit complete event
	EmitTransferEvent(TransferEvent{
		Name:       recvReq.RemoteFilePath,
		IsComplete: true,
		IsDownload: true,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TransferResponse{
		Success: true,
		Message: "File received successfully",
	})
}
