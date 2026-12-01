package oti_handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/404errorg6/share-all/internal/config"
	"github.com/libp2p/go-libp2p/core/network"
)

func HandlerFileTransfer(s network.Stream) { //Handles client's file transfer requests
	defer s.Close()
	var header Header

	//TODO: use decoder instead
	err := json.NewDecoder(s).Decode(&header)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error decoding stream: %v", err)
		return
	}

	/*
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
	*/

	localPath := config.ResolveLocalPath(header.Path)
	if header.TransferType == SendToClient {
		SendTooClient(s, localPath)
	} else {
		RecFromClient(s, localPath, header.ClientFileName)
	}
}

func SendTooClient(s network.Stream, localPath string) { //send file to client
	info, err := os.Lstat(localPath)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error lstat-ing path \"%v\": %v", localPath, err)
		return
	}

	if info.IsDir() {
		err := sendDir(s, localPath)
		if err != nil {
			config.LogsCh <- fmt.Sprintf("Error sending dir: %v", err)
		}
		return
	}

	file, err := os.Open(localPath)
	if err != nil {
		config.LogsCh <- "Error opening file at " + localPath + ": " + err.Error()
		return
	}
	defer file.Close()

	_, err = io.Copy(s, file)
	if err != nil {
		config.LogsCh <- "Error sending file: " + err.Error()
		return
	}

	config.LogsCh <- fmt.Sprintf("Successfully sent \"%v\" ", filepath.Base(localPath))
}

func RecFromClient(s network.Stream, localPath, fileName string) { //recv from client
	defer s.Close()

	localPath = config.ResolveLocalPath(localPath)
	if err := os.MkdirAll(localPath, 0755); err != nil {
		config.LogsCh <- fmt.Sprintf("Error creating parent dirs for \"%v\": %v", localPath, err)
		return
	}

	info, err := os.Lstat(localPath)
	if err != nil {
		config.LogsCh <- fmt.Sprintf("Error ls-stating \"%v\": %v", localPath, err)
		return
	}

	if !info.IsDir() {
		config.LogsCh <- fmt.Sprintf("\"%v\" is not a directory", localPath)
		return
	}

	filePath := filepath.Join(localPath, fileName)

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
