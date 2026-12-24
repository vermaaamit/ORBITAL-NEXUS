package dto

type ServiceConfig struct {
	ListenAddr       string
	StoreMode        string
	DataDir          string
	DataOrigin       string
	JWTSecret        string
	NetworkDomainURL string
	PlatformCoreURL  string
	AIEngineURL      string
}
