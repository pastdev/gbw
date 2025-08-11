package main

import (
	"os"

	"github.com/pastdev/gbw/cmd/gbw/root"
)

func main() {
	if err := root.New().Execute(); err != nil {
		os.Exit(1)
	}
}
