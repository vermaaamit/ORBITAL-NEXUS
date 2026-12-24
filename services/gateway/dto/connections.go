package dto

// GatewayConfig defines gateway listener and downstream module routes.
type GatewayConfig struct {
	ListenAddr       string
	DataOrigin       string
	PlatformCoreURL  string
	NetworkDomainURL string
	IntelligenceURL  string
	OperationsURL    string
	RateLimitRPS     float64
}
