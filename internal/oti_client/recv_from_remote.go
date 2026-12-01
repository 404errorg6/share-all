package oti

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/404errorg6/share-all/internal/config"
	oti_server "github.com/404errorg6/share-all/internal/oti_server"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

// Split into two functions and call both in one
// Sends headers and receives data in the stream
func RecvFromRemote(clientHost host.Host, svrInfo *peer.AddrInfo, localDirPath, remotePath string, isDir bool) error {
	stream, err := oti_server.GetFTStream(clientHost, svrInfo)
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

	if isDir {
		return RecvDirFromRemote(stream, clientHost, svrInfo, remotePath, fullLocalPath)
	} else {
		return RecvFileFromRemote(stream, remotePath, fullLocalPath)
	}
}

func RecvFileFromRemote(stream network.Stream, remotePath, localPath string) error {
	fileName := filepath.Base(remotePath)
	localFileName := filepath.Join(localPath, fileName)

	localFile, err := os.Create(localFileName)
	if err != nil {
		return err
	}
	defer localFile.Close()

	var header oti_server.Header
	header.TransferType = oti_server.SendToClient
	header.Path = remotePath

	err = json.NewEncoder(stream).Encode(header)
	if err != nil {
		return err
	}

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

func RecvDirFromRemote(stream network.Stream, clientHost host.Host, svrInfo *peer.AddrInfo, requestedRemoteDirPath, localPath string) error {
	headers := oti_server.Header{}

	headers.Path = requestedRemoteDirPath
	headers.TransferType = oti_server.SendToClient

	err := json.NewEncoder(stream).Encode(headers)
	if err != nil {
		return err
	}

	//First req sends back folders to make
	err = json.NewDecoder(stream).Decode(&headers)
	if err != nil {
		return err
	}

	for _, entry := range headers.DirEntryPaths {
		rel, err := filepath.Rel(filepath.Dir(requestedRemoteDirPath), entry) //Ex: remoteRoot/tmp/sub-sub/sub --> sub-sub/sub if cd was /tmp
		if err != nil {
			return err
		}

		localDirPath := filepath.Join(localPath, rel)
		err = os.MkdirAll(localDirPath, 0755)
		if err != nil {
			return err
		}

		config.LogsCh <- fmt.Sprintf("Created dir at \"%v\" ", localDirPath)
	}

	err = json.NewEncoder(stream).Encode(headers)
	if err != nil {
		return err
	}

	//Get files paths to request
	err = json.NewDecoder(stream).Decode(&headers)
	if err != nil {
		return err
	}

	for _, remoteFilePath := range headers.DirEntryPaths {
		//Make paths relative first
		rel, err := filepath.Rel(filepath.Dir(requestedRemoteDirPath), remoteFilePath)
		if err != nil {
			return err
		}

		newLocalPath := filepath.Join(localPath, rel)
		config.LogsCh <- fmt.Sprintf("newLocalPath: %v", newLocalPath)

		err = RecvFromRemote(clientHost, svrInfo, filepath.Dir(newLocalPath), remoteFilePath, false)
		if err != nil {
			return err
		}
	}

	return nil
}
