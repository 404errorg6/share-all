package clienthandlers

import (
	"encoding/json"
	"net/http"

	"github.com/404errorg6/share-all/ftp/client"
)

func HandleStatus(w http.ResponseWriter, req *http.Request) {
	_, err := client.GetClient()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"status": "not-connected"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "connected"})
}
