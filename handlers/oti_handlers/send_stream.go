package oti_handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/404errorg6/share-all/oti"
)

// HandleSendStream accepts a raw multipart file upload from the browser and
// forwards it over the OTI p2p channel to the connected remote peer. This is
// the browser-facing complement to HandleSend (which requires a server-side
// filesystem path).
func HandleSendStream(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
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

	// Parse multipart form (max 50 MB per file)
	err := req.ParseMultipartForm(50 << 20)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(TransferResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to parse form: %v", err),
		})
		return
	}

	remotePath := req.FormValue("remote_path")
	if remotePath == "" {
		remotePath = "."
	}

	// Iterate over all uploaded file parts
	for _, fh := range req.MultipartForm.File {
		for _, fileHeader := range fh {
			file, openErr := fileHeader.Open()
			if openErr != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(TransferResponse{
					Success: false,
					Message: openErr.Error(),
				})
				return
			}
			data, readErr := io.ReadAll(file)
			file.Close()
			if readErr != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(TransferResponse{
					Success: false,
					Message: readErr.Error(),
				})
				return
			}

			sendErr := oti.SendStreamToRemote(clientHost, serverInfo, data, fileHeader.Filename, remotePath)
			if sendErr != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(TransferResponse{
					Success: false,
					Message: sendErr.Error(),
				})
				return
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TransferResponse{
		Success: true,
		Message: "File(s) sent successfully",
	})
}