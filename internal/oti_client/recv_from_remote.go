package oti

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/404errorg6/share-all/internal/config"
	oti_handlers "github.com/404errorg6/share-all/internal/handlers/oti_server"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

func RecvFileFromRemote(clientHost host.Host, svrInfo *peer.AddrInfo, localDirPath, remoteFilePath string) error {
	stream, err := oti_handlers.GetFTStream(clientHost, svrInfo)
	if err != nil {
		return err
	}
	defer stream.Close()

	fullLocalPath := config.ResolveLocalPath(localDirPath)
	info, err := os.Lstat(fullLocalPath)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("\"%v\" is not a directory", fullLocalPath)
	}

	fileName := filepath.Base(remoteFilePath)
	localFileName := filepath.Join(fullLocalPath, fileName)

	localFile, err := os.Create(localFileName)
	if err != nil {
		return err
	}
	defer localFile.Close()

	var header oti_handlers.Header
	header.TransferType = oti_handlers.SendToClient
	header.Path = remoteFilePath

	headerBytes, err := json.Marshal(header)
	if err != nil {
		return err
	}

	_, err = stream.Write(headerBytes)
	if err != nil {
		return err
	}

	stream.Write([]byte("\n"))

	err = stream.CloseWrite()
	if err != nil {
		return err
	}

	_, err = io.Copy(localFile, stream)
	if err != nil {
		return err
	}

	return nil
}
