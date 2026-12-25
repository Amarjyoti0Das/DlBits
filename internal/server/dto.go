package server

import (
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type errorResponse struct {
	Error string `json:"error"`
}

type healthResponse struct {
	Status       string `json:"status"`
	Program      string `json:"program"`
	Version      string `json:"version"`
	APIVersion   int    `json:"api_version"`
	AuthRequired bool   `json:"auth_required"`
	Bind         string `json:"bind"`
}

type downloadView struct {
	core.Download
	CanDeleteFiles bool `json:"can_delete_files"`
}

type configResponse struct {
	core.Config
	ExternalRPCSecretSet bool `json:"external_rpc_secret_set"`
}

type updateConfigRequest struct {
	core.Config
	ExternalRPCSecretSet   *bool `json:"external_rpc_secret_set,omitempty"`
	ClearExternalRPCSecret bool  `json:"clear_external_rpc_secret,omitempty"`
}

func maskConfig(cfg core.Config) configResponse {
	hasSecret := strings.TrimSpace(cfg.ExternalRPCSecret) != ""
	cfg.ExternalRPCSecret = ""
	return configResponse{
		Config:               cfg,
		ExternalRPCSecretSet: hasSecret,
	}
}

type snapshotResponse struct {
	Downloads []downloadView    `json:"downloads"`
	Stats     core.GlobalStats  `json:"stats"`
	Health    core.EngineHealth `json:"health"`
	Config    configResponse    `json:"config"`
}

type addMediaRequest struct {
	core.MediaOptions
	UseAria2Downloader *bool `json:"use_aria2_downloader,omitempty"`
	Subtitles          *bool `json:"subtitles,omitempty"`
}

type addRequest struct {
	Input  string          `json:"input"`
	Dir    string          `json:"dir"`
	Engine core.Engine     `json:"engine"`
	Media  addMediaRequest `json:"media"`
}

type addResponse struct {
	Downloads []core.Download `json:"downloads"`
	Error     string          `json:"error,omitempty"`
}

type probeRequest struct {
	URL string `json:"url"`
}

type classifyRequest struct {
	Input  string      `json:"input"`
	Engine core.Engine `json:"engine"`
}

type deleteRequest struct {
	DeleteFiles bool `json:"delete_files"`
}

type clearRequest struct {
	Scope string `json:"scope"`
}

type clearResponse struct {
	Cleared int `json:"cleared"`
}

type retryAllResponse struct {
	Retried int `json:"retried"`
}

type priorityRequest struct {
	Delta int `json:"delta"`
}

type okResponse struct {
	OK bool `json:"ok"`
}
