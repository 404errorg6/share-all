package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/404errorg6/share-all/config"
	"github.com/joho/godotenv"
)

var (
	httpHost = "localhost"
	httpPort = "8085"
)

func init() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Note: .env file not found or could not be loaded: %v", err)
	}
}

func init() {
	relayID := os.Getenv("RELAY_PEER_ID")
	relayIP := os.Getenv("RELAY_IP")
	relayPort := os.Getenv("RELAY_PORT")

	config.RelayServerAddr = fmt.Sprintf("/ip4/%s/tcp/%s/p2p/%s", relayIP, relayPort, relayID)

	// AssetsServer is initialized in init.go using go:embed (embedded frontend)
}

func main() {
	fmt.Printf("Starting http server on %v:%v...\n", httpHost, httpPort)

	err := config.Setup()
	if err != nil {
		log.Fatal(err)
	}

	svr := &http.Server{
		Addr:    httpHost + ":" + httpPort,
		Handler: Mux(),
	}

	config.LogsCh <- "server ready to start"
	log.Fatal(svr.ListenAndServe())
}
