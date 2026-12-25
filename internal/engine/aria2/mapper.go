package aria2

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type aria2URI struct {
	URI    string `json:"uri"`
	Status string `json:"status"`
}

type aria2File struct {
	Path            string     `json:"path"`
	Length          string     `json:"length"`
	CompletedLength string     `json:"completedLength"`
	Selected        string     `json:"selected"`
	URIs            []aria2URI `json:"uris"`
}

type aria2BitTorrentInfo struct {
	Name string `json:"name"`
}

type aria2BitTorrent struct {
	Info *aria2BitTorrentInfo `json:"info"`
}

type aria2Status struct {
	GID             string           `json:"gid"`
	Status          string           `json:"status"`
	TotalLength     string           `json:"totalLength"`
	CompletedLength string           `json:"completedLength"`
	DownloadSpeed   string           `json:"downloadSpeed"`
	UploadSpeed     string           `json:"uploadSpeed"`
	Connections     string           `json:"connections"`
	NumSeeders      string           `json:"numSeeders"`
	Dir             string           `json:"dir"`
	ErrorMessage    string           `json:"errorMessage"`
	InfoHash        string           `json:"infoHash"`
	FollowedBy      []string         `json:"followedBy"`
	Files           []aria2File      `json:"files"`
	BitTorrent      *aria2BitTorrent `json:"bittorrent"`
}

type aria2GlobalStat struct {
	DownloadSpeed string `json:"downloadSpeed"`
	UploadSpeed   string `json:"uploadSpeed"`
	NumActive     string `json:"numActive"`
	NumWaiting    string `json:"numWaiting"`
	NumStopped    string `json:"numStopped"`
}

func mapAria2Downloads(items []aria2Status) []core.Download {
	out := make([]core.Download, 0, len(items))
	for _, item := range items {
		out = append(out, mapAria2Download(item))
	}
	return out
}

func mapAria2Download(item aria2Status) core.Download {
	gid := strings.TrimSpace(item.GID)
	status := core.MapAria2Status(item.Status, item.ErrorMessage)
	totalBytes := parseNonNegativeInt64(item.TotalLength)
	completedBytes := parseNonNegativeInt64(item.CompletedLength)
	downloadSpeed := parseNonNegativeInt64(item.DownloadSpeed)
	uploadSpeed := parseNonNegativeInt64(item.UploadSpeed)

	progress := calcProgress(status, totalBytes, completedBytes)
	eta := calcETA(status, totalBytes, completedBytes, downloadSpeed)
	files := extractFiles(item.Files)
	subfiles := extractSubfiles(item.Files, item.Dir, status)
	infoHash := strings.TrimSpace(item.InfoHash)
	source := extractSource(item.Files, infoHash)
	sourceKind := resolveSourceKind(source, infoHash)
	title := resolveTitle(item, files, source, gid)

	return core.Download{
		ID:             core.Aria2IDPrefix + gid,
		ExternalID:     gid,
		Source:         source,
		SourceKind:     sourceKind,
		Engine:         core.EngineAria2,
		Title:          core.SanitizeText(title),
		Dir:            item.Dir,
		Files:          files,
		Subfiles:       subfiles,
		TotalBytes:     totalBytes,
		CompletedBytes: completedBytes,
		DownloadSpeed:  downloadSpeed,
		UploadSpeed:    uploadSpeed,
		ETA:            eta,
		Connections:    parseNonNegativeInt(item.Connections),
		Seeders:        parseNonNegativeInt(item.NumSeeders),
		Progress:       progress,
		Status:         status,
		ErrorMessage:   core.SanitizeText(strings.TrimSpace(item.ErrorMessage)),
		FollowedBy:     extractFollowedBy(item.FollowedBy),
	}
}

func extractFollowedBy(raw []string) []string {
	if len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, g := range raw {
		if trimmed := strings.TrimSpace(g); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func calcProgress(status core.Status, totalBytes, completedBytes int64) float64 {
	if status == core.StatusCompleted {
		return 100
	}
	if totalBytes <= 0 {
		return 0
	}
	return core.ClampProgress((float64(completedBytes) / float64(totalBytes)) * 100.0)
}

func calcETA(status core.Status, totalBytes, completedBytes, downloadSpeed int64) time.Duration {
	if status != core.StatusActive || downloadSpeed <= 0 || totalBytes <= completedBytes {
		return 0
	}
	remaining := totalBytes - completedBytes
	secs := float64(remaining) / float64(downloadSpeed)
	const maxSeconds = float64(math.MaxInt64/int64(time.Second) - 1)
	if secs >= maxSeconds {
		return time.Duration(math.MaxInt64)
	}
	return time.Duration(math.Round(secs * float64(time.Second)))
}

func extractFiles(rawFiles []aria2File) []string {
	files := make([]string, 0, len(rawFiles))
	for _, f := range rawFiles {
		if strings.TrimSpace(f.Path) != "" {
			files = append(files, f.Path)
		}
	}
	return files
}

func extractSubfiles(rawFiles []aria2File, dir string, parentStatus core.Status) []core.Subfile {
	if len(rawFiles) <= 1 {
		return nil
	}
	subs := make([]core.Subfile, 0, len(rawFiles))
	for i, f := range rawFiles {
		if strings.EqualFold(strings.TrimSpace(f.Selected), "false") {
			continue
		}
		fp := strings.TrimSpace(f.Path)
		title := fp
		if fp != "" {
			if core.IsPathWithinDir(dir, fp) {
				if rel, err := filepath.Rel(dir, fp); err == nil {
					title = filepath.ToSlash(rel)
				} else {
					title = filepath.Base(fp)
				}
			} else {
				title = filepath.Base(fp)
			}
		}
		total := parseNonNegativeInt64(f.Length)
		done := parseNonNegativeInt64(f.CompletedLength)
		subStatus := parentStatus
		if total > 0 && done >= total {
			subStatus = core.StatusCompleted
		}
		progress := calcProgress(subStatus, total, done)
		subs = append(subs, core.Subfile{
			ID:             fmt.Sprintf("file-%d", i+1),
			Title:          core.SanitizeText(title),
			Kind:           "file",
			TotalBytes:     total,
			CompletedBytes: done,
			Progress:       progress,
			Status:         subStatus,
		})
	}
	if len(subs) <= 1 {
		return nil
	}
	return subs
}

func extractSource(rawFiles []aria2File, infoHash string) string {
	for _, f := range rawFiles {
		for _, u := range f.URIs {
			if trimmed := strings.TrimSpace(u.URI); trimmed != "" {
				return trimmed
			}
		}
	}
	if infoHash != "" {
		return "magnet:?xt=urn:btih:" + infoHash
	}
	return ""
}

func resolveSourceKind(source, infoHash string) core.SourceKind {
	if core.IsRemoteTorrentURL(source) || strings.HasSuffix(strings.ToLower(source), ".torrent") {
		return core.SourceTorrentFile
	}
	if infoHash != "" {
		return core.SourceMagnet
	}
	return core.SourceHTTP
}

func resolveTitle(item aria2Status, files []string, source, gid string) string {
	if item.BitTorrent != nil && item.BitTorrent.Info != nil {
		if name := strings.TrimSpace(item.BitTorrent.Info.Name); name != "" {
			return name
		}
	}
	if len(files) > 0 {
		base := filepath.Base(files[0])
		if base != "" && base != "." && base != string(filepath.Separator) {
			return base
		}
	}
	if source != "" {
		return source
	}
	return gid
}

func parseNonNegativeInt64(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func parseNonNegativeInt(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 0 {
		return 0
	}
	return n
}
