package main

import (
	"fmt"

	"github.com/RonanConway/p2ppoker/deck"
)

func main() {
	d := deck.Shuffle(deck.New())
	for i := 0; i < len(d); i++ {
		fmt.Println(d[i])
	}
}
