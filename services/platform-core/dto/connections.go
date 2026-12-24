package dto

// ServiceConfig holds runtime listener and persistence configuration.
// Secrets are injected strictly via environment variables or secret references.
type ServiceConfig struct {
	ListenAddr           string
	StoreMode            string
	DataDir              string
	DataOrigin           string
	JWTSecret            string
	InternalServiceToken string
	SeedAdminEmail       string
	SeedAdminPassword    string
	SeedApproverEmail    string
	SeedApproverPassword string
	SeedViewerEmail      string
	SeedViewerPassword   string
	PostgresDSN          string
}

// SiblingEndpoints holds host/port locations for inter-module communication.
type SiblingEndpoints struct {
	NetworkDomainURL string
	IntelligenceURL  string
	OperationsURL    string
}
