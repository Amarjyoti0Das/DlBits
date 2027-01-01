package core

const (
	HeaderLastEventID        = "Last-Event-ID"
	HeaderContentRange       = "Content-Range"
	HeaderContentDisposition = "Content-Disposition"
	HeaderRange              = "Range"
	HeaderIfRange            = "If-Range"
	HeaderRetryAfter         = "Retry-After"
	HeaderETag               = "ETag"
	HeaderLastModified       = "Last-Modified"
	HeaderXAccelBuffering    = "X-Accel-Buffering"

	SSERetryLine     = "retry: 1000\n\n"
	SSEKeepaliveLine = ": keepalive\n\n"
)
