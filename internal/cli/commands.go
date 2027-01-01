package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/daemon"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

func isHeadlessCommand(cmd string) bool {
	switch cmd {
	case "add", "list", "ls", "pause", "resume", "cancel", "retry", "remove", "rm":
		return true
	default:
		return false
	}
}

func runHeadlessCommand(name, version, cmd string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(name+" "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		dir         string
		configPath  string
		serverURL   string
		token       string
		engineName  string
		statusFilt  string
		queryFilt   string
		deleteFiles bool
		asJSON      bool
	)
	fs.StringVar(&configPath, "config", "", "override config file path")
	fs.StringVar(&serverURL, "server", "", "connect to a running "+core.AppBinaryName+" serve URL")
	fs.StringVar(&token, "token", "", "Bearer token for remote API access")
	fs.BoolVar(&asJSON, "json", false, "output JSON")
	if cmd == "add" {
		fs.StringVar(&dir, "dir", "", "override download directory")
		fs.StringVar(&engineName, "engine", string(core.EngineAuto), "download engine (auto|aria2|ytdlp)")
	}
	if cmd == "list" || cmd == "ls" {
		fs.StringVar(&statusFilt, "status", "", "filter by status")
		fs.StringVar(&queryFilt, "q", "", "filter by title/url/id")
	}
	if cmd == "remove" || cmd == "rm" {
		fs.BoolVar(&deleteFiles, "delete-files", false, "also delete downloaded files from disk")
	}

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if strings.TrimSpace(token) == "" {
		token = strings.TrimSpace(os.Getenv(core.EnvToken))
	}

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	client, err := connectHeadlessClient(ctx, configPath, serverURL, token, version)
	if err != nil {
		writeCLIError(stderr, name, err.Error(), asJSON)
		return 1
	}
	defer client.Close()

	pos := fs.Args()
	switch cmd {
	case "add":
		if len(pos) == 0 {
			writeCLIError(stderr, name, "add requires at least one URL or file path", asJSON)
			return 2
		}
		var allAdded []core.Download
		var addErrs []string
		for _, item := range pos {
			added, addErr := client.Add(core.AddRequest{
				Input:  item,
				Dir:    strings.TrimSpace(dir),
				Engine: core.Engine(strings.TrimSpace(engineName)),
			})
			allAdded = append(allAdded, added...)
			if addErr != nil {
				addErrs = append(addErrs, core.SanitizeText(addErr.Error()))
			}
		}
		if asJSON {
			_ = json.NewEncoder(stdout).Encode(map[string]any{"downloads": allAdded, "errors": addErrs})
		} else {
			for _, dl := range allAdded {
				_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", dl.ID, dl.Status, core.SanitizeText(dl.Title))
			}
			for _, e := range addErrs {
				_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, e)
			}
		}
		if len(addErrs) > 0 && len(allAdded) == 0 {
			return 1
		}
		return 0

	case "list", "ls":
		snap := client.Snapshot()
		sf := strings.ToLower(strings.TrimSpace(statusFilt))
		qf := strings.ToLower(strings.TrimSpace(queryFilt))
		items := make([]core.Download, 0, len(snap.Downloads))
		for _, dl := range snap.Downloads {
			if sf != "" && strings.ToLower(string(dl.Status)) != sf {
				continue
			}
			if qf != "" &&
				!strings.Contains(strings.ToLower(dl.Title), qf) &&
				!strings.Contains(strings.ToLower(dl.Source), qf) &&
				!strings.Contains(strings.ToLower(dl.ID), qf) {
				continue
			}
			items = append(items, dl)
		}
		if asJSON {
			_ = json.NewEncoder(stdout).Encode(items)
		} else {
			for _, dl := range items {
				_, _ = fmt.Fprintf(stdout, "%s\t%s\t%.1f%%\t%s\n", dl.ID, dl.Status, dl.Progress, core.SanitizeText(dl.Title))
			}
		}
		return 0

	case "pause", "resume", "cancel", "retry", "remove", "rm":
		if len(pos) != 1 {
			writeCLIError(stderr, name, cmd+" requires exactly one download id", asJSON)
			return 2
		}
		id := pos[0]
		var actErr error
		switch cmd {
		case "pause":
			actErr = client.Pause(id)
		case "resume":
			actErr = client.Resume(id)
		case "cancel":
			actErr = client.Cancel(id)
		case "retry":
			actErr = client.Retry(id)
		case "remove", "rm":
			actErr = client.Remove(id, deleteFiles)
		}
		if actErr != nil {
			writeCLIError(stderr, name, actErr.Error(), asJSON)
			return 1
		}
		if asJSON {
			_ = json.NewEncoder(stdout).Encode(map[string]any{"ok": true, "id": id, "action": cmd})
		} else {
			_, _ = fmt.Fprintf(stdout, "%s: %s %s\n", cmd, id, "ok")
		}
		return 0
	}
	return 2
}

func connectHeadlessClient(ctx context.Context, configPath, serverURL, token, version string) (*daemon.Client, error) {
	url := strings.TrimSpace(serverURL)
	tok := strings.TrimSpace(token)
	if url == "" {
		paths, err := storage.ResolvePaths(configPath)
		if err != nil {
			return nil, err
		}
		exe, err := os.Executable()
		if err != nil {
			return nil, err
		}
		st, _, err := daemon.EnsureLocal(ctx, daemon.EnsureOptions{
			Executable: exe,
			StatePath:  paths.DaemonStateFile,
			Version:    version,
			ConfigPath: paths.ConfigFile,
		})
		if err != nil {
			return nil, err
		}
		url = st.URL
		tok = st.Token
	}
	client := daemon.NewClient(url, tok)
	if err := client.Connect(ctx); err != nil {
		client.Close()
		return nil, err
	}
	return client, nil
}

func writeCLIError(stderr io.Writer, name, msg string, asJSON bool) {
	clean := core.SanitizeText(msg)
	if asJSON {
		_ = json.NewEncoder(stderr).Encode(map[string]string{"error": clean})
		return
	}
	_, _ = fmt.Fprintf(stderr, "%s: %s\n", name, clean)
}
