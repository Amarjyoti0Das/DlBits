package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/cli"
)

var version = "0.1.0"

func programName(arg0 string) string {
	base := filepath.Base(arg0)
	if ext := filepath.Ext(base); strings.EqualFold(ext, ".exe") {
		base = base[:len(base)-len(ext)]
	}
	if strings.EqualFold(base, cli.AppAlias) {
		return cli.AppAlias
	}
	return cli.AppBinaryName
}

func main() {
	os.Exit(cli.Run(programName(os.Args[0]), version, os.Args[1:], os.Stdout, os.Stderr))
}
