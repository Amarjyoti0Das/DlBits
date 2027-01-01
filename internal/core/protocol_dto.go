package core

type APIDownloadsListResponse struct {
	Downloads []APIDownloadView `json:"downloads"`
	Total     int               `json:"total"`
	Offset    int               `json:"offset"`
	Limit     int               `json:"limit"`
}

type APIDownloadView struct {
	Download
	CanDeleteFiles bool `json:"can_delete_files"`
}

type APIConfigView struct {
	Config
	ExternalRPCSecretSet bool `json:"external_rpc_secret_set"`
}

type APISnapshotResponse struct {
	Downloads []APIDownloadView `json:"downloads"`
	Stats     GlobalStats       `json:"stats"`
	Health    EngineHealth      `json:"health"`
	Config    APIConfigView     `json:"config"`
}

type APIAddMediaRequest struct {
	MediaOptions
	UseAria2Downloader *bool `json:"use_aria2_downloader,omitempty"`
	Subtitles          *bool `json:"subtitles,omitempty"`
}

type APIAddRequest struct {
	Input      string             `json:"input"`
	Dir        string             `json:"dir"`
	Engine     Engine             `json:"engine"`
	Media      APIAddMediaRequest `json:"media"`
	Title      string             `json:"title,omitempty"`
	TotalBytes int64              `json:"total_bytes,omitempty"`
	Format     string             `json:"format,omitempty"`
}

type APIAddResponse struct {
	Downloads []Download `json:"downloads"`
	Error     string     `json:"error,omitempty"`
}
