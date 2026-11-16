package serverhandlers

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/404errorg6/share-all/config"
	"github.com/404errorg6/share-all/ftp/client"
	"github.com/jlaffaye/ftp"
)

func HandleServeFile(w http.ResponseWriter, req *http.Request) {
	c, err := client.GetClient()
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	remotePath := req.FormValue("remote_path")
	fullPath, entry, err := config.ResolveRemotePath(c, remotePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if entry.Type != ftp.EntryTypeFile {
		err = fmt.Errorf("\"%v\" is not a file", remotePath)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	file, err := c.Retr(fullPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Set Content-Type based on file extension for proper browser preview
	contentType := mime.TypeByExtension(filepath.Ext(fullPath))
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
	}

	_, err = io.Copy(w, file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
