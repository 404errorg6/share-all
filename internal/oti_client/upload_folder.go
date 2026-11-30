package oti

import (
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/404errorg6/share-all/internal/config"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

func uploadFolder(clientHost host.Host, svrInfo *peer.AddrInfo, localDirPath, remoteDirPath string) error {
	absLocalDir := config.ResolveLocalPath(localDirPath)
	return filepath.Walk(absLocalDir, func(filePath string, info fs.FileInfo, err error) error {
		if err != nil {
			config.LogsCh <- fmt.Sprintf("Error uploading folder: %v", err)
			return err
		}

		//Skip dirs since Walk already goes through all of em
		if info.IsDir() {
			return nil
		}

		//Create a path for remote, relative to folder being uploaded
		absFilePath, err := filepath.Abs(filePath)
		if err != nil {
			config.LogsCh <- fmt.Sprintf("Error getting absolute path: %v", err)
			return err
		}

		relPath, err := filepath.Rel(filepath.Dir(absLocalDir), absFilePath)
		if err != nil {
			config.LogsCh <- fmt.Sprintf("Error getting remote path: %v", err)
			return err
		}

		remoteFileName := filepath.Join(remoteDirPath, relPath)
		remoteDirPath := filepath.Dir(remoteFileName)

		err = SendToRemote(clientHost, svrInfo, filePath, remoteDirPath)
		if err != nil {
			config.LogsCh <- fmt.Sprintf("Error uploading file: %v", err)
			return err
		}

		return nil
	})
}
