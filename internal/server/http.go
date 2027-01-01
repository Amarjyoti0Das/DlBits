package server

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	jsonReadDeadline = 10 * time.Second
	maxJobIDLength   = 128
	idleTimeout      = 60 * time.Second
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		w.Header().Set(core.HeaderContentType, core.MediaTypeJSONUTF8)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"encode response failed"}` + "\n"))
		return
	}
	w.Header().Set(core.HeaderContentType, core.MediaTypeJSONUTF8)
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}

func defaultErrorCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusMethodNotAllowed:
		return "method_not_allowed"
	case http.StatusRequestEntityTooLarge:
		return "payload_too_large"
	case http.StatusUnsupportedMediaType:
		return "unsupported_media_type"
	default:
		if status >= 500 {
			return "internal_error"
		}
		return "error"
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeErrorCode(w, status, defaultErrorCode(status), message)
}

func writeErrorCode(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, core.APIErrorResponse{
		Error: core.SanitizeText(message),
		Code:  code,
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if ct := strings.TrimSpace(r.Header.Get(core.HeaderContentType)); ct != "" {
		mediaType, _, err := mime.ParseMediaType(ct)
		if err != nil || !strings.EqualFold(mediaType, core.MediaTypeJSON) {
			writeError(w, http.StatusUnsupportedMediaType, core.HeaderContentType+" must be "+core.MediaTypeJSON)
			return false
		}
	} else {
		writeError(w, http.StatusUnsupportedMediaType, core.HeaderContentType+" must be "+core.MediaTypeJSON)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, core.MaxBodyBytes)
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(jsonReadDeadline))
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return false
		}
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return false
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		writeError(w, http.StatusBadRequest, "unexpected trailing JSON data")
		return false
	}
	return true
}
