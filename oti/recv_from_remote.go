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

func RecvFileFromRemote(clientHost host.Host, svrInfo *peer.AddrInfo, localDirPath, remoteFilePath string) error {
	stream, err := oti_handlers.GetFTStream(clientHost, svrInfo.ID)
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

// FetchFileContent downloads a remote file's raw bytes over p2p without writing
// anything to disk. Used by the preview HTTP endpoint so the browser can render
// it directly instead of saving first.
func FetchFileContent(clientHost host.Host, svrInfo *peer.AddrInfo, remoteFilePath string) ([]byte, error) {
	stream, err := oti_handlers.GetFTStream(clientHost, svrInfo.ID)
	if err != nil {
		return nil, err
	}
	defer stream.Close()

	var header oti_handlers.Header
	header.TransferType = oti_handlers.SendToClient
	header.Path = remoteFilePath

	headerBytes, err := json.Marshal(header)
	if err != nil {
		return nil, err
	}

	_, err = stream.Write(headerBytes)
	if err != nil {
		return nil, err
	}

	stream.Write([]byte("\n"))

	err = stream.CloseWrite()
	if err != nil {
		return nil, err
	}

	return io.ReadAll(stream)
}

// SendStreamToRemote streams file content over p2p to the remote peer without
// buffering the whole file in memory or reading from any local filesystem.
// Used by the browser-facing multipart upload endpoint so browser File
// objects can be forwarded directly.
func SendStreamToRemote(clientHost host.Host, svrInfo *peer.AddrInfo, reader io.Reader, fileName, remoteDirPath string) error {
	stream, err := oti_handlers.GetFTStream(clientHost, svrInfo.ID)
	if err != nil {
		return err
	}
	defer stream.Close()

	header := oti_handlers.Header{
		ClientFileName: fileName,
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

	// Stream the file content in chunks instead of requiring the caller to
	// buffer the entire file. io.Copy uses a 32KB buffer, so memory usage
	// stays flat regardless of file size.
	_, err = io.Copy(stream, reader)
	if err != nil {
		return err
	}

	// Signal EOF to the remote peer so its io.Copy terminates.
	return stream.CloseWrite()
}
