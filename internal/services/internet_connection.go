package services

import (
	"github.com/404errorg6/share-all/internal/config"
	"github.com/404errorg6/share-all/internal/oti"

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
	return oti.CreateConnectKey(c.ServerHost)
}

func (c *OTITransfer) ConnectUsingKey(key string) error { //Client connects to server using the key
	return oti.ConnectUsingKey(c.ClientHost, key)
}

func (c *OTITransfer) RemoteLS(remotePath string) ([]config.FSObject, error) { //Performs LS on remote server
	return oti.RemoteLS(c.ClientHost, c.ServerInfo, remotePath)
}

func (c *OTITransfer) RecvFileFromRemote(localDirPath, remoteFilePath string) error {
	return oti.RecvFileFromRemote(c.ClientHost, c.ServerInfo, localDirPath, remoteFilePath)
}

func (c *OTITransfer) SendFileToRemote(localFilePath, remoteDirPath string) error {
	return oti.SendFileToRemote(c.ClientHost, c.ServerInfo, localFilePath, remoteDirPath)
}
