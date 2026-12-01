package oti_handlers

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/404errorg6/share-all/internal/config"
	"github.com/libp2p/go-libp2p/core/network"
)

const (
	APP_FILE_TRANSFER_PROTOCOL = "/share-all/ftp"
	APP_LS_PROTOCOL            = "/share-all/ls"
)

type TransferType int

const (
	SendToClient = iota
	RecvFromClient
)

type Header struct { //Sent as a request from client to server
	ClientFileName string
	ClientFileSize int
	TransferType   TransferType
	Path           string
	IsDir          bool
	DirEntryPaths  []string
}

func sendDir(stream network.Stream, localDirPath string) error {
	header := Header{}
	filePaths := []string{}

	//Send dirs paths first
	err := filepath.WalkDir(localDirPath, func(path string, d fs.DirEntry, err error) error {
		absPath, err := filepath.Abs(path)
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(config.DefLocalDir, absPath)
		if err != nil {
			return err
		}
		config.LogsCh <- fmt.Sprintf("Rel: %v\n", rel)

		if !d.IsDir() {
			filePaths = append(filePaths, rel)
			return nil
		}

		header.DirEntryPaths = append(header.DirEntryPaths, rel)
		return nil
	})

	if err != nil {
		return err
	}

	err = json.NewEncoder(stream).Encode(header)
	if err != nil {
		return err
	}

	//Wait for response
	err = json.NewDecoder(stream).Decode(&header)
	if err != nil {
		return err
	}

	//Send files paths
	header.DirEntryPaths = filePaths

	err = json.NewEncoder(stream).Encode(header)
	if err != nil {
		return err
	}

	return nil
}
