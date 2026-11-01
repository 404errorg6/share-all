package oti_handlers

import (
	"context"
	"fmt"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

func GetLSStrem(h host.Host, p peer.ID) (network.Stream, error) {
	var s network.Stream
	if h == nil {
		return s, fmt.Errorf("Connection error, try reconnecting...")
	}

	return h.NewStream(context.Background(), p, APP_LS_PROTOCOL)
}

func GetFTStream(h host.Host, p peer.ID) (network.Stream, error) {
	var s network.Stream
	if h == nil {
		return s, fmt.Errorf("Connection error, try reconnecting...")
	}

	return h.NewStream(context.Background(), p, APP_FILE_TRANSFER_PROTOCOL)
}
