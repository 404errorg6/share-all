package oti

import (
	"encoding/json"
	"io"

	"github.com/404errorg6/share-all/internal/config"
	oti_handlers "github.com/404errorg6/share-all/internal/handlers/oti_server"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

func RemoteLS(clientHost host.Host, svrInfo *peer.AddrInfo, remotePath string) ([]config.FSObject, error) { //Performs LS on remote server
	var entries []config.FSObject

	stream, err := oti_handlers.GetLSStrem(clientHost, svrInfo)
	if err != nil {
		return entries, err
	}
	defer stream.Close()

	_, err = stream.Write([]byte(remotePath))
	if err != nil {
		return entries, err
	}

	err = stream.CloseWrite()
	if err != nil {
		return entries, err
	}

	data, err := io.ReadAll(stream)
	if err != nil {
		return entries, err
	}

	err = json.Unmarshal(data, &entries)
	if err != nil {
		return entries, err
	}

	return entries, nil
}
