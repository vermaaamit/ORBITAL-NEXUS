package services

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/orbital-nexus/platform-core/dto"
	"github.com/orbital-nexus/platform-core/entities"
	"github.com/orbital-nexus/platform-core/store"
	"github.com/orbital-nexus/platform-core/utils"
)

var (
	ErrUnauthorized = errors.New("invalid credentials")
	ErrNotFound     = errors.New("resource not found")
	ErrBadRequest   = errors.New("invalid request")
	ErrConflict     = errors.New("resource already exists")
)

// PlatformService encapsulates platform-core business logic.
type PlatformService struct {
	st  store.Store
	cfg dto.ServiceConfig
}

// NewPlatformService constructs PlatformService and seeds baseline dev state.
func NewPlatformService(st store.Store, cfg dto.ServiceConfig) (*PlatformService, error) {
	ps := &PlatformService{st: st, cfg: cfg}
	if err := ps.seedDefaults(); err != nil {
		return nil, err
	}
	return ps, nil
}

func (s *PlatformService) seedDefaults() error {
	seeds := []struct {
		email, name, pass string
		roles             []string
	}{
		{s.cfg.SeedAdminEmail, "Orbital Platform Admin", s.cfg.SeedAdminPassword, []string{"admin", "approver", "operator", "viewer"}},
		{s.cfg.SeedApproverEmail, "Senior RAN Engineer", s.cfg.SeedApproverPassword, []string{"approver", "operator", "viewer"}},
		{s.cfg.SeedViewerEmail, "NOC Read-Only Viewer", s.cfg.SeedViewerPassword, []string{"viewer"}},
	}
	for _, u := range seeds {
		if _, ok := s.st.GetUserByEmail(u.email); ok {
			continue
		}
		hash, err := utils.HashPassword(u.pass)
		if err != nil {
			return err
		}
		if err := s.st.SaveUser(entities.User{
			ID:           uuid.NewString(),
			Email:        u.email,
			FullName:     u.name,
			PasswordHash: hash,
			Roles:        u.roles,
			Active:       true,
			CreatedAt:    utils.NowRFC3339(),
		}); err != nil {
			return err
		}
	}

	if len(s.st.ListConfigs()) == 0 {
		now := utils.NowRFC3339()
		defaults := []entities.ConfigItem{
			{Key: "automation.require_human_approval", Value: "true", Category: "governance", Description: "Enforce server-side approval for all network-changing actions.", UpdatedAt: now, UpdatedBy: "system"},
			{Key: "oran.default_mode", Value: "dry-run-capable", Category: "integration", Description: "Default mode for external controller adapters.", UpdatedAt: now, UpdatedBy: "system"},
			{Key: "telemetry.data_origin", Value: s.cfg.DataOrigin, Category: "provenance", Description: "Marks telemetry ingested by built-in adapters.", UpdatedAt: now, UpdatedBy: "system"},
		}
		for _, item := range defaults {
			_ = s.st.SaveConfig(item)
		}
	}

	if len(s.st.ListConnections()) == 0 {
		now := utils.NowRFC3339()
		seeds := []entities.ConnectionProfile{
			{
				ID:           "conn-sim-smo-01",
				Name:         "Simulated O-RAN SMO (O1/CM)",
				Vendor:       "ORBITAL-SIM",
				DomainType:   "O-RAN-SMO",
				Protocol:     "HTTPS/REST",
				Endpoint:     "sim-smo.internal.orbital",
				Port:         8443,
				AuthType:     "OAUTH2_BEARER",
				SecretRef:    "env://ORAN_SMO_TOKEN",
				TLSVerify:    true,
				Status:       "CONNECTED",
				Version:      "O1-R003-SIM",
				Capabilities: []string{"O1_READ_INVENTORY", "O1_READ_PM", "O1_CM_DRY_RUN", "O1_CM_EXECUTE", "O1_ROLLBACK"},
				LastSeenAt:   now,
				DataOrigin:   "SIMULATED",
				CreatedAt:    now,
				UpdatedAt:    now,
			},
			{
				ID:           "conn-sim-ric-01",
				Name:         "Simulated Near-RT RIC (E2)",
				Vendor:       "ORBITAL-SIM",
				DomainType:   "NEAR-RT-RIC",
				Protocol:     "gRPC/TLS",
				Endpoint:     "sim-ric.internal.orbital",
				Port:         36421,
				AuthType:     "MTLS_CERT",
				SecretRef:    "env://ORAN_RIC_TOKEN",
				TLSVerify:    true,
				Status:       "CONNECTED",
				Version:      "E2AP-v3-SIM",
				Capabilities: []string{"E2_KPM_READ", "E2_RC_DRY_RUN", "E2_RC_PRB_SHARE", "E2_RC_POWER_TUNE", "E2_ROLLBACK"},
				LastSeenAt:   now,
				DataOrigin:   "SIMULATED",
				CreatedAt:    now,
				UpdatedAt:    now,
			},
			{
				ID:           "conn-sim-core-01",
				Name:         "Simulated 5G Core OAM (AMF/SMF/UPF)",
				Vendor:       "ORBITAL-SIM",
				DomainType:   "5G-CORE",
				Protocol:     "HTTPS/REST",
				Endpoint:     "sim-core.internal.orbital",
				Port:         8444,
				AuthType:     "OAUTH2_BEARER",
				SecretRef:    "env://CORE_OAM_TOKEN",
				TLSVerify:    true,
				Status:       "CONNECTED",
				Version:      "3GPP-Rel17-SIM",
				Capabilities: []string{"CORE_NF_HEALTH", "CORE_SESSION_STATS", "CORE_SLICE_QOS_READ"},
				LastSeenAt:   now,
				DataOrigin:   "SIMULATED",
				CreatedAt:    now,
				UpdatedAt:    now,
			},
		}
		for _, c := range seeds {
			_ = s.st.SaveConnection(c)
		}
	}
	return nil
}

func (s *PlatformService) Login(email, password, correlationID string) (token string, exp time.Time, user entities.User, err error) {
	u, ok := s.st.GetUserByEmail(strings.TrimSpace(email))
	if !ok || !u.Active || !utils.VerifyPassword(password, u.PasswordHash) {
		_ = s.RecordAudit(email, nil, "auth.login", "user", email, "DENIED", "invalid credentials", correlationID, "platform-core", s.cfg.DataOrigin)
		return "", time.Time{}, entities.User{}, ErrUnauthorized
	}
	token, jti, exp, err := utils.IssueJWT(s.cfg.JWTSecret, u.ID, u.Email, u.Roles, 8*time.Hour)
	if err != nil {
		return "", time.Time{}, entities.User{}, err
	}
	_ = s.st.SaveSession(entities.Session{
		JTI:       jti,
		UserID:    u.ID,
		ExpiresAt: exp.UTC().Format(time.RFC3339),
		Revoked:   false,
		CreatedAt: utils.NowRFC3339(),
	})
	_ = s.RecordAudit(u.Email, u.Roles, "auth.login", "session", jti, "SUCCESS", "issued JWT access token", correlationID, "platform-core", s.cfg.DataOrigin)
	return token, exp, u, nil
}

func (s *PlatformService) Logout(claims *utils.AuthClaims, correlationID string) error {
	if claims == nil {
		return ErrUnauthorized
	}
	if err := s.st.RevokeSession(claims.JTI); err != nil {
		return err
	}
	return s.RecordAudit(claims.Email, claims.Roles, "auth.logout", "session", claims.JTI, "SUCCESS", "session revoked", correlationID, "platform-core", s.cfg.DataOrigin)
}

func (s *PlatformService) IsSessionRevoked(jti string) bool {
	return s.st.IsSessionRevoked(jti)
}

func (s *PlatformService) GetUserByID(id string) (entities.User, bool) {
	return s.st.GetUserByID(id)
}

func (s *PlatformService) ListUsers() []entities.User {
	return s.st.ListUsers()
}

func (s *PlatformService) CreateUser(actor *utils.AuthClaims, email, fullName, password string, roles []string, correlationID string) (entities.User, error) {
	if email == "" || fullName == "" || len(password) < 8 || len(roles) == 0 {
		return entities.User{}, ErrBadRequest
	}
	if _, exists := s.st.GetUserByEmail(email); exists {
		return entities.User{}, ErrConflict
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return entities.User{}, err
	}
	u := entities.User{
		ID:           uuid.NewString(),
		Email:        strings.TrimSpace(email),
		FullName:     strings.TrimSpace(fullName),
		PasswordHash: hash,
		Roles:        roles,
		Active:       true,
		CreatedAt:    utils.NowRFC3339(),
	}
	if err := s.st.SaveUser(u); err != nil {
		return entities.User{}, err
	}
	_ = s.RecordAudit(actor.Email, actor.Roles, "user.create", "user", u.ID, "SUCCESS", "created user "+u.Email, correlationID, "platform-core", s.cfg.DataOrigin)
	return u, nil
}

func (s *PlatformService) ListConnections() []entities.ConnectionProfile {
	return s.st.ListConnections()
}

func (s *PlatformService) GetConnection(id string) (entities.ConnectionProfile, bool) {
	return s.st.GetConnection(id)
}

func (s *PlatformService) CreateConnection(actor *utils.AuthClaims, c entities.ConnectionProfile, correlationID string) (entities.ConnectionProfile, error) {
	if c.Name == "" || c.Endpoint == "" || c.Port <= 0 || c.SecretRef == "" {
		return entities.ConnectionProfile{}, ErrBadRequest
	}
	// Reject inline plaintext secrets passed directly into secret_ref.
	if !strings.Contains(c.SecretRef, "://") {
		return entities.ConnectionProfile{}, errors.New("secret_ref must use a scheme such as env:// or vault:// (never plaintext secrets)")
	}
	now := utils.NowRFC3339()
	c.ID = "conn-" + uuid.NewString()[:8]
	c.Status = "REGISTERED"
	if c.DataOrigin == "" {
		c.DataOrigin = s.cfg.DataOrigin
	}
	if c.Capabilities == nil {
		c.Capabilities = []string{}
	}
	c.CreatedAt = now
	c.UpdatedAt = now
	if err := s.st.SaveConnection(c); err != nil {
		return entities.ConnectionProfile{}, err
	}
	_ = s.RecordAudit(actor.Email, actor.Roles, "connection.create", "connection", c.ID, "SUCCESS", "registered "+c.Name+" ("+c.Protocol+")", correlationID, "platform-core", c.DataOrigin)
	return c, nil
}

func (s *PlatformService) DiscoverConnection(actor *utils.AuthClaims, id, correlationID string) (entities.ConnectionProfile, error) {
	c, ok := s.st.GetConnection(id)
	if !ok {
		return entities.ConnectionProfile{}, ErrNotFound
	}
	if c.Status == "REVOKED" {
		return entities.ConnectionProfile{}, ErrBadRequest
	}
	now := utils.NowRFC3339()
	switch strings.ToUpper(c.DomainType) {
	case "NEAR-RT-RIC":
		c.Version = "E2AP-v3-SIM"
		c.Capabilities = []string{"E2_KPM_READ", "E2_RC_DRY_RUN", "E2_RC_PRB_SHARE", "E2_RC_POWER_TUNE", "E2_ROLLBACK"}
	case "NON-RT-RIC":
		c.Version = "A1-v2-SIM"
		c.Capabilities = []string{"A1_POLICY_CREATE", "A1_POLICY_STATUS", "RAPP_ENRICHMENT_READ"}
	case "O-RAN-SMO":
		c.Version = "O1-R003-SIM"
		c.Capabilities = []string{"O1_READ_INVENTORY", "O1_READ_PM", "O1_CM_DRY_RUN", "O1_CM_EXECUTE", "O1_ROLLBACK"}
	case "5G-CORE":
		c.Version = "3GPP-Rel17-SIM"
		c.Capabilities = []string{"CORE_NF_HEALTH", "CORE_SESSION_STATS", "CORE_SLICE_QOS_READ"}
	default:
		c.Version = "REST-v1-SIM"
		c.Capabilities = []string{"INVENTORY_READ", "TELEMETRY_READ"}
	}
	c.Status = "CONNECTED"
	c.LastSeenAt = now
	c.UpdatedAt = now
	c.LastError = ""
	if err := s.st.SaveConnection(c); err != nil {
		return entities.ConnectionProfile{}, err
	}
	_ = s.RecordAudit(actor.Email, actor.Roles, "connection.discover", "connection", c.ID, "SUCCESS", "discovered "+c.Version, correlationID, "platform-core", c.DataOrigin)
	return c, nil
}

func (s *PlatformService) RevokeConnection(actor *utils.AuthClaims, id, correlationID string) (entities.ConnectionProfile, error) {
	c, ok := s.st.GetConnection(id)
	if !ok {
		return entities.ConnectionProfile{}, ErrNotFound
	}
	c.Status = "REVOKED"
	c.UpdatedAt = utils.NowRFC3339()
	if err := s.st.SaveConnection(c); err != nil {
		return entities.ConnectionProfile{}, err
	}
	_ = s.RecordAudit(actor.Email, actor.Roles, "connection.revoke", "connection", c.ID, "SUCCESS", "revoked connection "+c.Name, correlationID, "platform-core", c.DataOrigin)
	return c, nil
}

func (s *PlatformService) ListConfigs() []entities.ConfigItem {
	return s.st.ListConfigs()
}

func (s *PlatformService) UpsertConfig(actor *utils.AuthClaims, item entities.ConfigItem, correlationID string) (entities.ConfigItem, error) {
	if item.Key == "" {
		return entities.ConfigItem{}, ErrBadRequest
	}
	item.UpdatedAt = utils.NowRFC3339()
	item.UpdatedBy = actor.Email
	if err := s.st.SaveConfig(item); err != nil {
		return entities.ConfigItem{}, err
	}
	_ = s.RecordAudit(actor.Email, actor.Roles, "config.upsert", "config", item.Key, "SUCCESS", "updated configuration value", correlationID, "platform-core", s.cfg.DataOrigin)
	return item, nil
}

func (s *PlatformService) ListNotifications() []entities.NotificationRecord {
	return s.st.ListNotifications()
}

func (s *PlatformService) CreateNotification(severity, title, message, resourceID, correlationID string) (entities.NotificationRecord, error) {
	n := entities.NotificationRecord{
		ID:            uuid.NewString(),
		Severity:      severity,
		Title:         title,
		Message:       message,
		ResourceID:    resourceID,
		CorrelationID: correlationID,
		CreatedAt:     utils.NowRFC3339(),
	}
	if err := s.st.SaveNotification(n); err != nil {
		return entities.NotificationRecord{}, err
	}
	return n, nil
}

func (s *PlatformService) ListAudit(correlationID string, limit int) []entities.AuditRecord {
	return s.st.ListAudit(correlationID, limit)
}

func (s *PlatformService) RecordAudit(actor string, roles []string, action, resourceType, resourceID, outcome, details, correlationID, sourceService, dataOrigin string) error {
	if sourceService == "" {
		sourceService = "platform-core"
	}
	if dataOrigin == "" {
		dataOrigin = s.cfg.DataOrigin
	}
	if roles == nil {
		roles = []string{}
	}
	return s.st.AppendAudit(entities.AuditRecord{
		ID:            uuid.NewString(),
		Actor:         actor,
		Roles:         roles,
		Action:        action,
		ResourceType:  resourceType,
		ResourceID:    resourceID,
		Outcome:       outcome,
		Details:       details,
		CorrelationID: correlationID,
		SourceService: sourceService,
		DataOrigin:    dataOrigin,
		Timestamp:     utils.NowRFC3339(),
	})
}
