//go:build !nowebui

package server

import (
	"embed"
	"io/fs"
)

//go:embed webui/*
var webUIFS embed.FS

var webUIFiles fs.FS = webUIFS
