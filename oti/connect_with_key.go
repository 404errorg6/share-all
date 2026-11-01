package oti

import (
	"context"
	"encoding/base64"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
)

func ConnectUsingKey(clientHost host.Host, key string) error {
	if clientHost != nil {
		clientHost.Close()
	}

	var err error
	clientHost, err = libp2p.New(
		libp2p.NoListenAddrs,
		libp2p.EnableRelay(),
		libp2p.ForceReachabilityPrivate(),
		libp2p.EnableHolePunching(),
		libp2p.EnableAutoNATv2(),
	)

	if err != nil {
		return err
	}

	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return err
	}

	ma, err := multiaddr.NewMultiaddr(string(decoded))
	if err != nil {
		return err
	}

	svrInfo, err := peer.AddrInfoFromP2pAddr(ma)
	if err != nil {
		return err
	}

	err = clientHost.Connect(context.Background(), *svrInfo)
	if err != nil {
		return err
	}

	return nil
}
