package oti_handlers

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/404errorg6/share-all/config"
	"github.com/libp2p/go-libp2p/core/network"
)

func HandlerFileTransfer(s network.Stream) { //Handles client's file transfer requests
	defer s.Close()
	var header Header

	// A single buffered reader is used for BOTH the header and, on uploads,
	// the file body that follows it. Using a throwaway reader just for the
	// header would discard any body bytes already read ahead into its buffer.
	reader := bufio.NewReader(s)
	headerBytes, err := reader.ReadString(byte('\n'))
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error reading headerBytes: %v", err)
		return
	}

	err = json.Unmarshal([]byte(headerBytes), &header)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error unmarshalling data: %v", err)
		return
	}

	config.LogsCh <- fmt.Sprintf("Received header: %+v", header)

	path := config.ResolveLocalPath(header.Path)
	config.LogsCh <- fmt.Sprintf("Resolved path: %v", path)
	if header.TransferType == SendToClient {
		SendFileToClient(s, path)
	} else {
		RecvFileFromClient(s, path, header.ClientFileName, reader)
	}
}

func SendFileToClient(s network.Stream, path string) { //send file to client
	info, err := os.Lstat(path)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error lstat-ing path \"%v\": %v", path, err)
		return
	}

	if info.IsDir() {
		config.LogsCh <- "The path is not a file: " + "\"" + path + "\""
		return
	}

	file, err := os.Open(path)
	if err != nil {
		config.LogsCh <- "Error opening file at " + path + ": " + err.Error()
		return
	}
	defer file.Close()

	_, err = io.Copy(s, file)
	if err != nil {
		config.LogsCh <- "Error sending file: " + err.Error()
		return
	}

	config.LogsCh <- fmt.Sprintf("Sent %v successfully!", filepath.Base(path))
}

// RecvFileFromClient writes the upload body (streamed from the client) to
// disk. body is the shared buffered reader that already consumed the header
// line, so any file bytes it read ahead are preserved.
func RecvFileFromClient(s network.Stream, path, fileName string, body io.Reader) { //recv from client
	defer s.Close()

	path = config.ResolveLocalPath(path)

	// Auto-create the target directory instead of requiring it to pre-exist.
	// UploadFolder sends nested dirs via header.Path with only the file's
	// basename as ClientFileName, so the dir won't exist yet on the first
	// file of a subfolder. (MkdirAll is a no-op when the dir already exists.)
	if err := os.MkdirAll(path, 0755); err != nil {
		config.LogsCh <- fmt.Sprintf("Error creating target dir \"%v\": %v", path, err)
		return
	}

	fileName = filepath.Clean(filepath.FromSlash(fileName)) // Normalize forward slashes to OS separators

	filePath := filepath.Join(path, fileName)

	// Auto-create parent directories so nested folder uploads work
	// without requiring the server to pre-seed every intermediate dir.
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		config.LogsCh <- fmt.Sprintf("Error creating parent dirs for \"%v\": %v", filePath, err)
		return
	}

	file, err := os.Create(filePath)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error creating file at \"%v\": %v", filePath, err)
		return
	}
	defer file.Close()

	_, err = io.Copy(file, body)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error copying file to \"%v\": %v", filePath, err)
		return
	}

	config.LogsCh <- fmt.Sprintf("Successfully received \"%v\"", filePath)
}
