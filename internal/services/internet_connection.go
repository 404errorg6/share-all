package services

import (
	"github.com/404errorg6/share-all/internal/config"
	oti "github.com/404errorg6/share-all/internal/oti_client"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

type OTITransfer struct {
	ClientHost host.Host //Used for sending reqs to server
	ServerHost host.Host //Used for responding reqs from client
	ServerInfo *peer.AddrInfo
}

func (c *OTITransfer) CloseServer() {
	c.ServerHost.Close()
}

func (c *OTITransfer) CloseClient() {
	c.ClientHost.Close()
}

// TODO: Might exit before connection
func (c *OTITransfer) CreateConnectKey() (string, error) { //Server creates the connection key
	var err error
	var key string
	c.ServerHost, key, err = oti.CreateConnectKey(c.ServerHost)
	return key, err
}

func (c *OTITransfer) ConnectUsingKey(key string) error { //Client connects to server using the key
	var err error
	c.ClientHost, c.ServerInfo, err = oti.ConnectUsingKey(c.ClientHost, key)
	return err
}

func (c *OTITransfer) RemoteLS(remotePath string) ([]config.FSObject, error) { //Performs LS on remote server
	return oti.RemoteLS(c.ClientHost, c.ServerInfo, remotePath)
}

func (c *OTITransfer) RecvFromRemote(localDirPath, remotePath string, isRemDir bool) error {
	return oti.RecvFromRemote(c.ClientHost, c.ServerInfo, localDirPath, remotePath, isRemDir)
}

func (c *OTITransfer) SendToRemote(localPath, remoteDirPath string) error {
	return oti.SendToRemote(c.ClientHost, c.ServerInfo, localPath, remoteDirPath)
}
