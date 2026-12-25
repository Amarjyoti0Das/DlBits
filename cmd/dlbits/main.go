package main

import (
	"os"

	"github.com/Amarjyoti0Das/DlBits/internal/cli"
)

var version = "0.1.0"

func main() {
	os.Exit(cli.Run("dlbits", version, os.Args[1:], os.Stdout, os.Stderr))
}
