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

	headerBytes, err := bufio.NewReader(s).ReadString(byte('\n'))
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error reading headerBytes: %v", err)
		return
	}

	err = json.Unmarshal([]byte(headerBytes), &header)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error unmarshalling data: %v", err)
		return
	}

	path := config.ResolveLocalPath(header.Path)
	if header.TransferType == SendToClient {
		SendFileToClient(s, path)
	} else {
		RecvFileFromClient(s, path, header.ClientFileName)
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

func RecvFileFromClient(s network.Stream, path, fileName string) { //recv from client
	defer s.Close()

	path = config.ResolveLocalPath(path)
	info, err := os.Lstat(path)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error ls-stating \"%v\": %v", path, err)
		return
	}

	if !info.IsDir() {
		config.LogsCh <- fmt.Sprintf("\"%v\" is not a directory", path)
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

	_, err = io.Copy(file, s)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error copying file to \"%v\": %v", filePath, err)
		return
	}

	config.LogsCh <- fmt.Sprintf("Successfully received \"%v\"", filePath)
}
