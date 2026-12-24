package dto

// ServiceConfig holds runtime settings and sibling endpoints for network-domain.
type ServiceConfig struct {
	ListenAddr      string
	StoreMode       string
	DataDir         string
	DataOrigin      string
	JWTSecret       string
	PlatformCoreURL string
}
