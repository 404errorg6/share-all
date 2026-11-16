package oti

import (
	"context"
	"encoding/base64"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
)

func ConnectUsingKey(key string) (host.Host, *peer.AddrInfo, error) {
	h, err := libp2p.New(
		libp2p.NoListenAddrs,
		libp2p.EnableRelay(),
		libp2p.ForceReachabilityPrivate(),
		libp2p.EnableHolePunching(),
		libp2p.EnableAutoNATv2(),
	)
	if err != nil {
		return nil, nil, err
	}

	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		h.Close()
		return nil, nil, err
	}

	ma, err := multiaddr.NewMultiaddr(string(decoded))
	if err != nil {
		h.Close()
		return nil, nil, err
	}

	svrInfo, err := peer.AddrInfoFromP2pAddr(ma)
	if err != nil {
		h.Close()
		return nil, nil, err
	}

	if err := h.Connect(context.Background(), *svrInfo); err != nil {
		h.Close()
		return nil, nil, err
	}

	return h, svrInfo, nil
}
