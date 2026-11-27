package oti_handlers

import (
	"fmt"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/404errorg6/share-all/oti"
)

// HandleGetFile streams a remote file's content directly to the browser for
// preview purposes. It fetches bytes over p2p without writing anything to disk.
func HandleGetFile(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if clientHost == nil || serverInfo == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		http.Error(w, "Not connected to any peer", http.StatusUnauthorized)
		return
	}

	remotePath := strings.TrimSpace(req.URL.Query().Get("remote_path"))
	if remotePath == "" {
		http.Error(w, "remote_path is required", http.StatusBadRequest)
		return
	}

	data, err := oti.FetchFileContent(clientHost, serverInfo, remotePath)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Infer a sensible Content-Type from the extension so images render inline
	// instead of being downloaded.
	ext := filepath.Ext(remotePath)
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))

	if _, writeErr := w.Write(data); writeErr != nil {
		fmt.Printf("Error writing response: %v\n", writeErr)
	}
}