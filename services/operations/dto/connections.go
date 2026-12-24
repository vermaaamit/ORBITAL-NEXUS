package dto

type ServiceConfig struct {
	ListenAddr       string
	StoreMode        string
	DataDir          string
	DataOrigin       string
	JWTSecret        string
	PlatformCoreURL  string
	NetworkDomainURL string
	IntelligenceURL  string
}
