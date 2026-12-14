package main

import (
	"log"
	"os"

	"flapfish/game"
)

func main() {
	if err := game.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
