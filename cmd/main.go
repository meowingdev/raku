package main

import (
	"os"
	"raku/internal/handler"
)

func main() {
	if len(os.Args) < 2 {
		println("Please provide a command.")
		return
	}
	handler.Handle()
}
