package main

import (
	// "fmt"
	// "github.com/RonanConway/p2ppoker/deck"
	"github.com/RonanConway/p2ppoker/p2p"
)

func main() {

	cfg := p2p.ServerConfig{
		Version:    "------P2PPoker Version 1.0.1-SNAPSHOT------\n",
		ListenAddr: ":3000",
	}

	// We are just reading the config, not modifying so no need to pass a pointer
	server := p2p.NewServer(cfg)

	server.Start()

}
