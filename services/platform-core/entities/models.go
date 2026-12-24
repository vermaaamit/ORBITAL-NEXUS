package entities

// User represents a platform user account (PasswordHash is never serialized).
type User struct {
	ID           string   `json:"id"`
	Email        string   `json:"email"`
	FullName     string   `json:"full_name"`
	PasswordHash string   `json:"password_hash"`
	Roles        []string `json:"roles"`
	Active       bool     `json:"active"`
	CreatedAt    string   `json:"created_at"`
}

// Session tracks issued JWT session IDs for revocation.
type Session struct {
	JTI       string `json:"jti"`
	UserID    string `json:"user_id"`
	ExpiresAt string `json:"expires_at"`
	Revoked   bool   `json:"revoked"`
	CreatedAt string `json:"created_at"`
}

// ConnectionProfile represents an external telecom platform connection.
// Secrets are referenced via SecretRef (never stored plaintext).
type ConnectionProfile struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Vendor       string   `json:"vendor"`
	DomainType   string   `json:"domain_type"`
	Protocol     string   `json:"protocol"`
	Endpoint     string   `json:"endpoint"`
	Port         int      `json:"port"`
	AuthType     string   `json:"auth_type"`
	SecretRef    string   `json:"secret_ref"`
	TLSVerify    bool     `json:"tls_verify"`
	Status       string   `json:"status"`
	Version      string   `json:"version"`
	Capabilities []string `json:"capabilities"`
	RetryCount   int      `json:"retry_count"`
	LastSeenAt   string   `json:"last_seen_at"`
	LastError    string   `json:"last_error"`
	DataOrigin   string   `json:"data_origin"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

// ConfigItem represents a platform setting or feature flag.
type ConfigItem struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Category    string `json:"category"`
	Description string `json:"description"`
	UpdatedAt   string `json:"updated_at"`
	UpdatedBy   string `json:"updated_by"`
}

// NotificationRecord represents an operator alert/notification.
type NotificationRecord struct {
	ID            string `json:"id"`
	Severity      string `json:"severity"`
	Title         string `json:"title"`
	Message       string `json:"message"`
	ResourceID    string `json:"resource_id"`
	CorrelationID string `json:"correlation_id"`
	CreatedAt     string `json:"created_at"`
}

// AuditRecord represents an append-only audit log entry.
type AuditRecord struct {
	ID            string   `json:"id"`
	Actor         string   `json:"actor"`
	Roles         []string `json:"roles"`
	Action        string   `json:"action"`
	ResourceType  string   `json:"resource_type"`
	ResourceID    string   `json:"resource_id"`
	Outcome       string   `json:"outcome"`
	Details       string   `json:"details"`
	CorrelationID string   `json:"correlation_id"`
	SourceService string   `json:"source_service"`
	DataOrigin    string   `json:"data_origin"`
	Timestamp     string   `json:"timestamp"`
}
