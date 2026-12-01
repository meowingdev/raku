package handler

import (
	"fmt"
	"os"
	"raku/internal/help"
	"raku/internal/parser"
	"raku/internal/version"
	"raku/internal/util"
)

func Handle() {
	if len(os.Args) < 2 {
		fmt.Println("No command provided")
		return
	}

	command := os.Args[1]

	switch command {
	case "help":
		help.Help()

	case "workdir":
		println(util.FindInitDir())

	case "version":
		if len(os.Args) == 2 {
			println(version.Version)
			return
		}
		parser.ReturnVersion(util.FindInitDir(), os.Args[2])

	case "parse":
		if len(os.Args) < 3 {
			println("Please enter a path")
			return
		}
		parser.Parser(os.Args[2])
	
	case "moduleTest":
		parser.AddModule()
	default:
		fmt.Println("Unknown command:", command)
	}
}
