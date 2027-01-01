package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/fsutil"
)

func (m *Manager) addAria2TorrentOrMagnet(opCtx context.Context, a2Client Aria2Client, a2Ext bool, ic addItemContext) (core.Download, bool, error) {
	if ic.kind == core.SourceHTTP && core.IsRemoteTorrentURL(ic.item) {
		data, fetchErr := fetchRemoteTorrent(opCtx, ic.item, ic.cfg)
		if fetchErr != nil {
			return core.Download{}, true, fmt.Errorf("%s: %w", core.SanitizeText(ic.item), fetchErr)
		}
		dl, addErr := m.submitTorrentData(opCtx, a2Client, ic.item, core.SourceTorrentFile, ic.dir, data, nil, ic.now, "")
		return dl, true, addErr
	}
	if ic.kind == core.SourceTorrentFile {
		data, readErr := fsutil.ReadBoundedFile(ic.item, maxTorrentFetchBytes, "torrent file")
		if readErr != nil {
			return core.Download{}, true, fmt.Errorf("%s: %w", core.SanitizeText(ic.item), readErr)
		}
		dl, addErr := m.submitTorrentData(opCtx, a2Client, ic.item, ic.kind, ic.dir, data, nil, ic.now, "")
		return dl, true, addErr
	}
	if ic.kind == core.SourceMagnet && !a2Ext && core.MagnetInfoHash(ic.item) != "" {
		dl, magErr := m.addMagnetEntry(opCtx, a2Client, ic.item, ic.dir, ic.now)
		if magErr != nil {
			return core.Download{}, true, fmt.Errorf("%s: %w", core.SanitizeText(ic.item), magErr)
		}
		return dl, true, nil
	}
	return core.Download{}, false, nil
}

func (m *Manager) resolveDirectPreMeta(opCtx context.Context, ic addItemContext) core.DirectMetadata {
	if ic.preTitle != "" || ic.preTotalBytes > 0 {
		return core.DirectMetadata{
			FileName: ic.preTitle,
			Size:     ic.preTotalBytes,
		}
	}
	if (ic.kind == core.SourceHTTP && !core.IsRemoteTorrentURL(ic.item)) || ic.kind == core.SourceMagnet {
		probeCtx, probeCancel := context.WithTimeout(opCtx, directPreProbeTimeout)
		defer probeCancel()
		if meta, probeErr := m.ProbeDirect(probeCtx, ic.item); probeErr == nil {
			return meta
		}
	}
	return core.DirectMetadata{}
}

func (m *Manager) addAria2Entry(baseCtx context.Context, a2Client Aria2Client, a2Avail bool, a2Ext bool, ic addItemContext) (core.Download, Aria2Client, bool, error) {
	opCtx, client, cancel, prepareErr := m.prepareAria2Op(baseCtx, a2Client, a2Avail, !a2Ext)
	if prepareErr != nil {
		return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(ic.item), prepareErr)
	}
	defer cancel()
	a2Client = client
	a2Avail = true

	if dl, handled, specialErr := m.addAria2TorrentOrMagnet(opCtx, a2Client, a2Ext, ic); handled {
		return dl, a2Client, a2Avail, specialErr
	}

	folderID, folderErr := newJobID("aria2")
	if folderErr != nil {
		return core.Download{}, a2Client, a2Avail, folderErr
	}
	preMeta := m.resolveDirectPreMeta(opCtx, ic)
	targetDir := jobDownloadDir(ic.dir, folderID)
	resolvedOut := ic.outputName
	if resolvedOut == "" && preMeta.FileName != "" {
		resolvedOut = core.SanitizeFileName(preMeta.FileName)
	}
	gid, addErr := addAria2Item(opCtx, a2Client, ic.item, ic.kind, targetDir, resolvedOut)
	if addErr != nil {
		return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(ic.item), addErr)
	}

	title := initialTitle(ic.item, ic.kind)
	if ic.outputName == "" && preMeta.FileName != "" {
		title = core.SanitizeText(preMeta.FileName)
	}
	dl := core.Download{
		ID:           core.Aria2IDPrefix + gid,
		ExternalID:   gid,
		Source:       ic.item,
		SourceKind:   ic.kind,
		Engine:       core.EngineAria2,
		Title:        title,
		Dir:          targetDir,
		TotalBytes:   preMeta.Size,
		Format:       ic.preFormat,
		Status:       core.StatusQueued,
		AddedAt:      ic.now,
		UpdatedAt:    ic.now,
		ExternalOnly: false,
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		cleanupOrphanedAria2GID(a2Client, gid)
		return core.Download{}, a2Client, a2Avail, errManagerStopped
	}
	m.reg.MarkSubmitted(gid)
	m.reg.Upsert(&dl)
	m.mu.Unlock()

	return core.CloneDownload(dl), a2Client, a2Avail, nil
}

func cleanupOrphanedAria2GID(client Aria2Client, gid string) {
	if client == nil || gid == "" {
		return
	}
	rmCtx, rmCancel := context.WithTimeout(context.Background(), rpcOpTimeout)
	defer rmCancel()
	_ = client.ForceRemove(rmCtx, gid)
	_ = client.RemoveDownloadResult(rmCtx, gid)
}

func addAria2Item(ctx context.Context, client Aria2Client, source string, kind core.SourceKind, dir string, outputName string) (string, error) {
	opts := make(map[string]string)
	if strings.TrimSpace(dir) != "" {
		opts["dir"] = dir
	}
	if kind == core.SourceHTTP && outputName != "" {
		opts["out"] = outputName
	}
	switch kind {
	case core.SourceTorrentFile:
		return client.AddTorrent(ctx, source, opts)
	case core.SourceMetalinkFile:
		return client.AddMetalink(ctx, source, opts)
	default:
		return client.AddURI(ctx, source, opts)
	}
}

func initialTitle(source string, kind core.SourceKind) string {
	if kind == core.SourceMagnet {
		if dn := core.MagnetDisplayName(source); dn != "" {
			return dn
		}
		if hash := core.MagnetInfoHash(source); hash != "" {
			return core.SanitizeText("magnet:" + hash)
		}
	}
	if kind == core.SourceTorrentFile || kind == core.SourceMetalinkFile {
		base := filepath.Base(source)
		if base != "" && base != "." && base != string(filepath.Separator) {
			return core.SanitizeText(base)
		}
	}
	return core.SanitizeText(source)
}

func aria2GID(job *core.Download) string {
	if job == nil {
		return ""
	}
	if gid := strings.TrimSpace(job.ExternalID); gid != "" {
		return gid
	}
	return strings.TrimSpace(strings.TrimPrefix(job.ID, core.Aria2IDPrefix))
}
