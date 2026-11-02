package services

import (
	"context"
	"fmt"

	"github.com/404errorg6/share-all/config"
	"github.com/404errorg6/share-all/ftp/client"
	"github.com/betamos/zeroconf"
)

var (
	stopDiscovery = make(chan bool, 1)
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

			_, err := client.ConvertEntryToServerInfo(entry)
			if err != nil {
				config.LogsCh <- err.Error()
				return
			}

			// Note: In HTTP-only mode, discovered servers are now available via HTTP endpoint
			// instead of Wails3 events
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
