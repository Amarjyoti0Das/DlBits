package cli

import (
	"flag"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/server"
)

const (
	defaultProgramName = core.AppDirName
	AppBinaryName      = core.AppBinaryName
	AppAlias           = core.AppAlias
)

type cliOptions struct {
	Dir             string
	Config          string
	RPCURL          string
	RPCSecret       string
	Host            string
	Port            int
	Token           string
	TokenSet        bool
	Server          string
	IdleTimeout     time.Duration
	IdleTimeoutSet  bool
	Managed         bool
	AllowShellHooks bool
	ShowVersion     bool
	Args            []string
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
	fs.StringVar(&opts.Token, "token", "", "Bearer token for serve or remote TUI API access")
	fs.StringVar(&opts.Server, "server", "", "connect TUI to a running "+core.AppBinaryName+" serve URL")
	fs.DurationVar(&opts.IdleTimeout, "idle-timeout", 0, "auto-exit serve mode after being idle (0 disables)")
	fs.BoolVar(&opts.Managed, "managed", false, "run serve as a shared local managed daemon")
	fs.BoolVar(&opts.AllowShellHooks, "allow-shell-hooks", false, "allow lifecycle hooks to execute shell commands")
	fs.BoolVar(&opts.ShowVersion, "version", false, "print version and exit")
	if err := fs.Parse(args); err != nil {
		return cliOptions{}, err
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "idle-timeout":
			opts.IdleTimeoutSet = true
		case "token":
			opts.TokenSet = true
		}
	})
	if strings.TrimSpace(opts.Token) == "" {
		opts.Token = strings.TrimSpace(os.Getenv(core.EnvToken))
	}
	if strings.TrimSpace(opts.RPCSecret) == "" {
		opts.RPCSecret = strings.TrimSpace(os.Getenv(core.EnvRPCSecret))
	}
	opts.Args = append([]string(nil), fs.Args()...)
	return opts, nil
}
