package oti

import (
	"os"
	"path/filepath"
	"fmt"

	"github.com/404errorg6/share-all/config"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

// UploadFolder recursively walks the local folder and uploads every file under
// remoteParentPath on the remote peer using the existing per-file
// SendFileToRemote pathway.
//
// The folder's own name is prepended to the destination, so uploading local
// "./Favorites" to remote "./Desktop" recreates "Desktop/Favorites/..." on the
// receiving side instead of flattening the contents into "Desktop/".
// Because RecvFileFromClient calls MkdirAll, nested directory structures are
// recreated automatically on the server side.
func UploadFolder(clientHost host.Host, svrInfo *peer.AddrInfo, localFolderPath, remoteParentPath string) error {
	localFolderPath = config.ResolveLocalPath(localFolderPath)

	// Re-create the uploaded folder itself at the destination
	// (e.g. Desktop/Favorites), not just its contents (Desktop/...).
	remoteParentPath = filepath.Join(remoteParentPath, filepath.Base(localFolderPath))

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

		config.LogsCh <- fmt.Sprintf("Uploading file: %s -> %s", absPath, remoteFilePath)

		if err := SendFileToRemote(clientHost, svrInfo, absPath, filepath.Dir(remoteFilePath)); err != nil {
			return err
		}
		return nil
	})
}

