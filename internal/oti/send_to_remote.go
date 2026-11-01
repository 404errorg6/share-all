package oti

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/404errorg6/share-all/internal/config"
	oti_handlers "github.com/404errorg6/share-all/internal/handlers/oti"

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

	if info.IsDir() {
		return fmt.Errorf("\"%v\" is not a file", localFilePath)
	}

	header := oti_handlers.Header{
		ClientFileName: filepath.Base(localFilePath),
		TransferType:   oti_handlers.RecvFromClient,
		Path:           remoteDirPath,
	}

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
