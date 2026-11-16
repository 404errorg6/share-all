package services

import (
	"context"
	"fmt"
	"sync"

	"github.com/404errorg6/share-all/config"
	"github.com/404errorg6/share-all/ftp/client"
	"github.com/betamos/zeroconf"
)

var (
	stopDiscovery    = make(chan bool, 1)
	discoveryMutex   sync.Mutex
	discoveredServers []config.ServerDiscoveryInfo
)

type Discovery struct{}

func (d *Discovery) StartDiscovering(ctx context.Context) {
	// Drain any pending stop signals to start fresh
	select {
	case <-stopDiscovery:
	default:
	}

	discovery, err := zeroconf.New().Browse(
		func(entry zeroconf.Event) {
			config.LogsCh <- fmt.Sprintln(entry.Op, entry.Name)

			svrInfo, err := client.ConvertEntryToServerInfo(entry)
			if err != nil {
				config.LogsCh <- err.Error()
				return
			}

			// Store discovered server for HTTP endpoint access
			discoveryMutex.Lock()
			discoveredServers = append(discoveredServers, svrInfo)
			discoveryMutex.Unlock()
		},
		zeroconf.NewType(config.SERVICE),
	).Open()

	if err != nil {
		return
	}
	defer discovery.Close()

	// Wait for manual stop signal OR context cancellation
	select {
	case <-stopDiscovery:
	case <-ctx.Done():
	}
	config.LogsCh <- "Exited discovery"
}

func (d *Discovery) StopDiscovery() {
	select {
	case stopDiscovery <- true:
	default:
		// Channel already has a stop signal or nobody is listening
	}
}
