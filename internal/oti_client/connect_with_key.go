package oti

import (
	"context"
	"encoding/base64"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
)

func ConnectUsingKey(clientHost host.Host, key string) (host.Host, *peer.AddrInfo, error) {
	var svrInfo *peer.AddrInfo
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
		return clientHost, svrInfo, err
	}

	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return clientHost, svrInfo, err
	}

	ma, err := multiaddr.NewMultiaddr(string(decoded))
	if err != nil {
		return clientHost, svrInfo, err
	}

	svrInfo, err = peer.AddrInfoFromP2pAddr(ma)
	if err != nil {
		return clientHost, svrInfo, err
	}

	err = clientHost.Connect(context.Background(), *svrInfo)
	if err != nil {
		return clientHost, svrInfo, err
	}

	return clientHost, svrInfo, nil
}
