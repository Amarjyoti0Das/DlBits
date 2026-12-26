package main

import (
	"os"

	"github.com/Amarjyoti0Das/DlBits/internal/cli"
)

var version = "1.0.0"

func main() {
	os.Exit(cli.Run(os.Args[0], version, os.Args[1:], os.Stdout, os.Stderr))
}
