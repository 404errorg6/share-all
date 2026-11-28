package oti

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/404errorg6/share-all/config"
	oti_handlers "github.com/404errorg6/share-all/handlers/oti"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

func SendFileToRemote(clientHost host.Host, svrInfo *peer.AddrInfo, localFilePath, remoteDirPath string) error {
	stream, err := oti_handlers.GetFTStream(clientHost, svrInfo.ID)
	if err != nil {
		return err
	}
	defer stream.Close()

	localFilePath = config.ResolveLocalPath(localFilePath)
	info, err := os.Lstat(localFilePath)
	if err != nil {
		return err
	}

	var clientFileName string
	if info.IsDir() {
		// Recursive folder upload — walk the directory tree and send each file
		// individually. RecvFileFromClient auto-creates parent dirs via MkdirAll,
		// so nested structures are preserved on the server.
		return UploadFolder(clientHost, svrInfo, localFilePath, remoteDirPath)
	}
	clientFileName = filepath.Base(localFilePath)

	header := oti_handlers.Header{
		ClientFileName: clientFileName,
		TransferType:   oti_handlers.RecvFromClient,
		Path:           remoteDirPath,
	}

	config.LogsCh <- fmt.Sprintf("clientFileName: %v", header.ClientFileName)
	config.LogsCh <- fmt.Sprintf("remoteDirPath: %v", header.Path)

	headerBytes, err := json.Marshal(header)
	if err != nil {
		return err
	}

	_, err = stream.Write(headerBytes)
	if err != nil {
		return err
	}
	stream.Write([]byte("\n"))

	localFile, err := os.Open(localFilePath)
	if err != nil {
		return err
	}

	_, err = io.Copy(stream, localFile)
	if err != nil {
		return err
	}

	return nil
}
