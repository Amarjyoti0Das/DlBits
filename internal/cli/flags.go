package cli

import (
	"flag"
	"io"
	"strings"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	"github.com/Amarjyoti0Dev/DlBits/internal/server"
)

const defaultProgramName = core.AppDirName

type cliOptions struct {
	Dir         string
	Config      string
	RPCURL      string
	RPCSecret   string
	Host        string
	Port        int
	Token       string
	ShowVersion bool
	Args        []string
}

func resolveProgramName(programName string) string {
	trimmed := strings.TrimSpace(programName)
	if trimmed == "" {
		return defaultProgramName
	}
	return core.SanitizeText(trimmed)
}

func parseFlags(programName string, args []string, stderr io.Writer) (cliOptions, error) {
	var opts cliOptions
	fs := flag.NewFlagSet(programName, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.Dir, "dir", "", "override download directory for this session")
	fs.StringVar(&opts.Config, "config", "", "override config file path")
	fs.StringVar(&opts.RPCURL, "rpc-url", "", "connect to external aria2c JSON-RPC endpoint")
	fs.StringVar(&opts.RPCSecret, "rpc-secret", "", "RPC secret for external aria2c daemon")
	fs.StringVar(&opts.Host, "host", server.DefaultHost, "bind host for serve mode")
	fs.IntVar(&opts.Port, "port", server.DefaultPort, "bind port for serve mode")
	fs.StringVar(&opts.Token, "token", "", "Bearer token required for serve API access")
	fs.BoolVar(&opts.ShowVersion, "version", false, "print version and exit")
	if err := fs.Parse(args); err != nil {
		return cliOptions{}, err
	}
	opts.Args = append([]string(nil), fs.Args()...)
	return opts, nil
}
