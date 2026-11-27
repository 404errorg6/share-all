package oti_handlers

import (
	"encoding/json"
	"net/http"

	"github.com/404errorg6/share-all/oti"
)

type UploadFolderRequest struct {
	LocalFolderPath  string `json:"local_folder_path"`
	RemoteDirPath    string `json:"remote_path"`
}

// HandleUploadFolder uploads an entire local folder tree to the remote peer,
// preserving the directory structure via the per-file SendFileToRemote pathway.
func HandleUploadFolder(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var uploadReq UploadFolderRequest
	if err := json.NewDecoder(req.Body).Decode(&uploadReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if clientHost == nil || serverInfo == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(TransferResponse{
			Success: false,
			Message: "Not connected to any peer. Connect first.",
		})
		return
	}

	err := oti.UploadFolder(clientHost, serverInfo, uploadReq.LocalFolderPath, uploadReq.RemoteDirPath)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(TransferResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TransferResponse{
		Success: true,
		Message: "Folder uploaded successfully",
	})
}