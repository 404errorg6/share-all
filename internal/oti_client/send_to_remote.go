package oti

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"github.com/404errorg6/share-all/internal/config"
	oti_handlers "github.com/404errorg6/share-all/internal/oti_server"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

func SendToRemote(clientHost host.Host, svrInfo *peer.AddrInfo, localPath, remoteDirPath string) error {
	stream, err := oti_handlers.GetFTStream(clientHost, svrInfo)
	if err != nil {
		return err
	}
	defer stream.Close()

	localPath = config.ResolveLocalPath(localPath)
	info, err := os.Lstat(localPath)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return uploadFolder(clientHost, svrInfo, localPath, remoteDirPath)
	}

	header := oti_handlers.Header{
		ClientFileName: filepath.Base(localPath),
		TransferType:   oti_handlers.RecvFromClient,
		Path:           remoteDirPath,
	}
	/*
		headerBytes, err := json.Marshal(header)
		if err != nil {
			return err
		}


		_, err = stream.Write(headerBytes)
		if err != nil {
			return err
		}
		stream.Write([]byte("\n"))
	*/

	err = json.NewEncoder(stream).Encode(header)
	if err != nil {
		return err
	}

	localFile, err := os.Open(localPath)
	if err != nil {
		return err
	}

	_, err = io.Copy(stream, localFile)
	if err != nil {
		return err
	}

	return nil
}
