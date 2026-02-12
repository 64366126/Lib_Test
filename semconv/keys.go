package semconv

const (
	// Log fields.
	FieldService     = "service"
	FieldEnvironment = "environment"
	FieldVersion     = "version"
	FieldRegion      = "region"
	FieldBackend     = "backend"
	FieldTraceID     = "trace_id"
	FieldSpanID      = "span_id"
	FieldRequestID   = "request_id"
	FieldUserID      = "user_id"
	FieldTenantID    = "tenant_id"

	// Resource and span attributes.
	AttrServiceName     = "service.name"
	AttrServiceVersion  = "service.version"
	AttrDeploymentEnv   = "deployment.environment"
	AttrCloudRegion     = "cloud.region"
	AttrEnduserID       = "enduser.id"
	AttrTenantID        = "tenant.id"
	AttrRequestID       = "request_id"
	AttrOBSBackend      = "obs.backend"
	AttrHTTPMethod      = "http.method"
	AttrHTTPRoute       = "http.route"
	AttrHTTPTarget      = "http.target"
	AttrHTTPStatusCode  = "http.status_code"
	AttrHTTPUserAgent   = "http.user_agent"
	AttrNetPeerIP       = "net.peer.ip"
	AttrHTTPRespSize    = "http.response.size"
	AttrRequestDuration = "http.server.duration_ms"
)
