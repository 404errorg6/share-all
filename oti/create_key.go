package oti

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/404errorg6/share-all/config"
	oti_handlers "github.com/404errorg6/share-all/handlers/oti"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/protocol/circuitv2/client"
	"github.com/multiformats/go-multiaddr"
)

func CreateConnectKey() (host.Host, string, error) {
	h, err := libp2p.New(
		libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/0"),
		libp2p.EnableRelay(),
		libp2p.ForceReachabilityPrivate(),
		libp2p.EnableHolePunching(),
		libp2p.EnableAutoNATv2(),
	)
	if err != nil {
		return nil, "", err
	}

	h.SetStreamHandler(oti_handlers.APP_LS_PROTOCOL, oti_handlers.HandlerLS)
	h.SetStreamHandler(oti_handlers.APP_FILE_TRANSFER_PROTOCOL, oti_handlers.HandlerFileTransfer)

	relayAddr, err := multiaddr.NewMultiaddr(config.RelayServerAddr)
	if err != nil {
		h.Close()
		return nil, "", err
	}

	relayInfo, err := peer.AddrInfoFromP2pAddr(relayAddr)
	if err != nil {
		h.Close()
		return nil, "", err
	}

	if err := h.Connect(context.Background(), *relayInfo); err != nil {
		h.Close()
		return nil, "", err
	}

	if _, err := client.Reserve(context.Background(), h, *relayInfo); err != nil {
		h.Close()
		return nil, "", err
	}

	ma := fmt.Sprintf("%s/p2p-circuit/p2p/%s", config.RelayServerAddr, h.ID().String())
	key := base64.StdEncoding.EncodeToString([]byte(ma))

	return h, key, nil
}
