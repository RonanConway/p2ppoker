package main

import (
	"fmt"

	"github.com/RonanConway/p2ppoker/deck"
	"github.com/RonanConway/p2ppoker/p2p"
)

func main() {

	d := deck.New()
	for i := 0; i < len(d); i++ {
		fmt.Println(d[i])
	}

	cfg := p2p.ServerConfig{
		ListenAddr: ":3000",
	}

	server := p2p.NewServer(cfg)

	server.Start()

}
