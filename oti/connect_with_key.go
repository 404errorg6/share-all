package oti

import (
	"context"
	"encoding/base64"
	"time"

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

	// Extract peer ID but KEEP the original multiaddr — we need it below so that
	// subsequent stream calls (ls, transfer) can find the relay address in the
	// peer store.  peer.AddrInfoFromP2pAddr strips the address list down to nil;
	// without re-adding the original multiaddr here, NewStream fails with
	// "failed to dial ...: no addresses".
	svrInfo, err := peer.AddrInfoFromP2pAddr(ma)
	if err != nil {
		h.Close()
		return nil, nil, err
	}

	if err := h.Connect(context.Background(), *svrInfo); err != nil {
		h.Close()
		return nil, nil, err
	}

	// Register the full relay multiaddr under this peer ID so that later calls
	// to h.NewStream(ctx, p, protocol) can resolve the address through the relay
	// circuit instead of throwing "no addresses".
	h.Peerstore().AddAddrs(svrInfo.ID, []multiaddr.Multiaddr{ma}, time.Hour)

	return h, svrInfo, nil
}
