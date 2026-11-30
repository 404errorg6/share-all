package oti

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/404errorg6/share-all/internal/config"
	oti_handlers "github.com/404errorg6/share-all/internal/handlers/oti_server"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/protocol/circuitv2/client"
	"github.com/multiformats/go-multiaddr"
)

func CreateConnectKey(svrHost host.Host) (host.Host, string, error) {
	if svrHost != nil {
		svrHost.Close()
	}

	var err error
	svrHost, err = libp2p.New(
		libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/0"),
		libp2p.EnableRelay(),
		libp2p.ForceReachabilityPrivate(),
		libp2p.EnableHolePunching(),
		libp2p.EnableAutoNATv2(),
	)

	if err != nil {
		return svrHost, "", err
	}

	svrHost.SetStreamHandler(oti_handlers.APP_LS_PROTOCOL, oti_handlers.HandlerLS)
	svrHost.SetStreamHandler(oti_handlers.APP_FILE_TRANSFER_PROTOCOL, oti_handlers.HandlerFileTransfer)

	relayAddr, err := multiaddr.NewMultiaddr(config.RelayServerAddr)
	if err != nil {
		return svrHost, "", err
	}

	relayInfo, err := peer.AddrInfoFromP2pAddr(relayAddr)
	if err != nil {
		return svrHost, "", err
	}

	err = svrHost.Connect(context.Background(), *relayInfo)
	if err != nil {
		return svrHost, "", err
	}

	_, err = client.Reserve(context.Background(), svrHost, *relayInfo)
	if err != nil {
		return svrHost, "", err
	}

	ma := fmt.Sprintf("%s/p2p-circuit/p2p/%s", config.RelayServerAddr, svrHost.ID().String())
	key := base64.StdEncoding.EncodeToString([]byte(ma))

	return svrHost, key, nil
}
