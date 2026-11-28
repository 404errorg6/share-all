package httphandlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/404errorg6/share-all/config"
)

func HandleLogs(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	ctx := req.Context()
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Unable to typecast to flusher", http.StatusInternalServerError)
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case m := <-config.LogsCh:
			m = fmt.Sprintf("[LOGS]: %v", m)
			fmt.Printf("%v\n", m)

			// SSE requires "data:" framing: each event is one or more
			// "data:" lines terminated by a blank line. Multi-line log
			// entries are emitted as multiple "data:" fields within a
			// single event so EventSource delivers them as one message.
			_, err := fmt.Fprintf(w, "data: %s\n\n", strings.ReplaceAll(m, "\n", "\ndata: "))
			if err != nil {
				fmt.Printf("[FATAL] %v", m)
				continue
			}
			flusher.Flush()
		}
	}
}
