package core

import "slices"

func DownloadFieldsEqualIgnoringLogs(a, b Download) bool {
	if a.ID != b.ID ||
		a.ParentID != b.ParentID ||
		a.IsGroup != b.IsGroup ||
		a.ExternalID != b.ExternalID ||
		a.Source != b.Source ||
		a.SourceKind != b.SourceKind ||
		a.Engine != b.Engine ||
		a.Title != b.Title ||
		a.Dir != b.Dir ||
		a.TotalBytes != b.TotalBytes ||
		a.CompletedBytes != b.CompletedBytes ||
		a.DownloadSpeed != b.DownloadSpeed ||
		a.UploadSpeed != b.UploadSpeed ||
		a.ETA != b.ETA ||
		a.Connections != b.Connections ||
		a.Seeders != b.Seeders ||
		a.Peers != b.Peers ||
		a.Progress != b.Progress ||
		a.IsMerging != b.IsMerging ||
		a.PlaylistIndex != b.PlaylistIndex ||
		a.PlaylistCount != b.PlaylistCount ||
		a.Category != b.Category ||
		a.Format != b.Format ||
		a.SpeedLimit != b.SpeedLimit ||
		a.Status != b.Status ||
		a.ErrorMessage != b.ErrorMessage ||
		!MediaOptionsEqual(a.Media, b.Media) ||
		!a.AddedAt.Equal(b.AddedAt) ||
		a.ExternalOnly != b.ExternalOnly {
		return false
	}
	if !slices.Equal(a.Tags, b.Tags) {
		return false
	}
	if (a.MergeProgress == nil) != (b.MergeProgress == nil) {
		return false
	}
	if a.MergeProgress != nil && *a.MergeProgress != *b.MergeProgress {
		return false
	}
	if !slices.Equal(a.Files, b.Files) {
		return false
	}
	return slices.Equal(a.Subfiles, b.Subfiles)
}

func MediaOptionsEqual(a, b MediaOptions) bool {
	return a.Preset == b.Preset &&
		a.FormatID == b.FormatID &&
		a.Playlist == b.Playlist &&
		a.AudioFormat == b.AudioFormat &&
		a.VideoFormat == b.VideoFormat &&
		a.Subtitles == b.Subtitles &&
		a.UseAria2Downloader == b.UseAria2Downloader &&
		a.CookiesFile == b.CookiesFile &&
		a.OutputName == b.OutputName &&
		slices.Equal(a.SelectedItems, b.SelectedItems) &&
		slices.Equal(a.SelectedFiles, b.SelectedFiles)
}

func CloneDownload(d Download) Download {
	cp := d
	cp.Files = slices.Clone(d.Files)
	cp.Subfiles = slices.Clone(d.Subfiles)
	cp.LogTail = slices.Clone(d.LogTail)
	cp.FollowedBy = slices.Clone(d.FollowedBy)
	cp.Tags = slices.Clone(d.Tags)
	cp.Media.SelectedItems = slices.Clone(d.Media.SelectedItems)
	cp.Media.SelectedFiles = slices.Clone(d.Media.SelectedFiles)
	if d.MergeProgress != nil {
		pct := *d.MergeProgress
		cp.MergeProgress = &pct
	}
	return cp
}
