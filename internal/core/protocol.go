package core

const (
	APIPrefix = APISpecPrefix

	HeaderAuthorization       = "Authorization"
	HeaderAccept              = "Accept"
	HeaderContentType         = "Content-Type"
	HeaderCacheControl        = "Cache-Control"
	HeaderXContentTypeOptions = "X-Content-Type-Options"
	HeaderWWWAuthenticate     = "WWW-Authenticate"
	HeaderUserAgent           = "User-Agent"

	AuthSchemeBearer           = "Bearer"
	MediaTypeJSON              = "application/json"
	MediaTypeJSONUTF8          = "application/json; charset=utf-8"
	MediaTypeEventStream       = "text/event-stream"
	CacheControlNoStore        = "no-store"
	CacheControlNoCacheNoStore = "no-cache, no-store"
	ContentTypeOptionsNoSniff  = "nosniff"

	SSEEventMessage = "message"
	SSEFieldEvent   = "event:"
	SSEFieldData    = "data:"

	DefaultHost           = "127.0.0.1"
	LoopbackLocalhost     = "localhost"
	DefaultPort           = 7654
	DefaultExternalRPCURL = "http://127.0.0.1:6800/jsonrpc"
)
