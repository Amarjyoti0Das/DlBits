package server

import (
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type updateConfigRequest struct {
	core.Config
	ExternalRPCSecretSet   *bool `json:"external_rpc_secret_set,omitempty"`
	ClearExternalRPCSecret bool  `json:"clear_external_rpc_secret,omitempty"`
}

func maskConfig(cfg core.Config) core.APIConfigView {
	hasSecret := strings.TrimSpace(cfg.ExternalRPCSecret) != ""
	cfg.ExternalRPCSecret = ""
	return core.APIConfigView{
		Config:               cfg,
		ExternalRPCSecretSet: hasSecret,
	}
}

type classifyRequest struct {
	Input  string      `json:"input"`
	Engine core.Engine `json:"engine"`
}

type okResponse struct {
	OK bool `json:"ok"`
}
