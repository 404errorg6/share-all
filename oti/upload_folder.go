package oti

import (
	"os"
	"path/filepath"

	"github.com/404errorg6/share-all/config"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

// UploadFolder recursively walks srcDir on the local machine and uploads every
// entry under dstRemoteParent on the remote peer using the existing per-file
// SendFileToRemote pathway.  Because RecvFileFromClient now calls MkdirAll,
// nested directory structures are recreated automatically on the server side.
func UploadFolder(clientHost host.Host, svrInfo *peer.AddrInfo, localFolderPath, remoteParentPath string) error {
	localFolderPath = config.ResolveLocalPath(localFolderPath)

	return filepath.Walk(localFolderPath, func(absPath string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		// Compute the path relative to the root of the folder being uploaded.
		rel, err := filepath.Rel(localFolderPath, absPath)
		if err != nil {
			return err
		}

		if info.IsDir() {
			// Walk already visits subdirs; we only need to upload FILES.
			// Dir creation is handled by RecvFileFromClient (MkdirAll).
			return nil
		}

		// Build the destination path: remoteParentPath/<relative-subpath>/<filename>
		remoteSubPath := filepath.ToSlash(rel) // normalize separators for the remote
		remoteFilePath := filepath.Join(remoteParentPath, remoteSubPath)

		if err := SendFileToRemote(clientHost, svrInfo, absPath, filepath.Dir(remoteFilePath)); err != nil {
			return err
		}
		return nil
	})
}