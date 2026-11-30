package oti_handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/404errorg6/share-all/internal/config"
	"github.com/libp2p/go-libp2p/core/network"
)

func HandlerLS(s network.Stream) { //Dir info sent to the client
	defer s.Close()

	buf, err := io.ReadAll(s)
	if err != nil {
		config.LogsCh <- "Error reading the buffer: " + err.Error()
		return
	}

	path := config.ResolveLocalPath(string(buf))
	entry, err := os.Lstat(path)
	if err != nil {
		config.DisplayError(err, "")
		return
	}

	if !entry.IsDir() {
		config.LogsCh <- fmt.Sprintf("The path is not a directory: \"%v\"", path)
		return
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		config.LogsCh <- "Error reading directory: " + err.Error()
		return
	}

	FSObjectArr := []config.FSObject{}

	for _, entry := range entries {
		newEntry := config.FSObject{}

		info, err := entry.Info()
		if err != nil {
			config.DisplayError(err, "")
			return
		}

		newEntry.IsFolder = info.IsDir()
		newEntry.Name = info.Name()
		newEntry.Size = int(info.Size())
		newEntry.LastModified = info.ModTime()
		FSObjectArr = append(FSObjectArr, newEntry)
	}

	FSObjJson, err := json.Marshal(FSObjectArr)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error marshalling data: %v", err)
		return
	}

	s.Write(FSObjJson)
}
