package store

import (
	"strings"
	"sync"

	"github.com/orbital-nexus/platform-core/entities"
	"github.com/orbital-nexus/platform-core/utils"
)

// Store defines the persistence contract owned by platform-core.
// PostgreSQL implementations plug in cleanly without changing services/.
type Store interface {
	GetUserByEmail(email string) (entities.User, bool)
	GetUserByID(id string) (entities.User, bool)
	ListUsers() []entities.User
	SaveUser(u entities.User) error

	SaveSession(s entities.Session) error
	RevokeSession(jti string) error
	IsSessionRevoked(jti string) bool

	ListConnections() []entities.ConnectionProfile
	GetConnection(id string) (entities.ConnectionProfile, bool)
	SaveConnection(c entities.ConnectionProfile) error

	ListConfigs() []entities.ConfigItem
	SaveConfig(c entities.ConfigItem) error

	ListNotifications() []entities.NotificationRecord
	SaveNotification(n entities.NotificationRecord) error

	ListAudit(correlationID string, limit int) []entities.AuditRecord
	AppendAudit(a entities.AuditRecord) error
}

type snapshot struct {
	Users         map[string]entities.User              `json:"users"`
	Sessions      map[string]entities.Session           `json:"sessions"`
	Connections   map[string]entities.ConnectionProfile `json:"connections"`
	Configs       map[string]entities.ConfigItem        `json:"configs"`
	Notifications []entities.NotificationRecord         `json:"notifications"`
	Audit         []entities.AuditRecord                `json:"audit"`
}

// EmbeddedStore is a thread-safe in-memory store persisted to a JSON snapshot.
type EmbeddedStore struct {
	mu        sync.RWMutex
	persister *utils.JSONPersister
	data      snapshot
}

// NewEmbeddedStore loads existing snapshot state from dataDir if present.
func NewEmbeddedStore(dataDir string) (*EmbeddedStore, error) {
	p := utils.NewJSONPersister(dataDir, "platform-core.json")
	s := &EmbeddedStore{
		persister: p,
		data: snapshot{
			Users:         map[string]entities.User{},
			Sessions:      map[string]entities.Session{},
			Connections:   map[string]entities.ConnectionProfile{},
			Configs:       map[string]entities.ConfigItem{},
			Notifications: []entities.NotificationRecord{},
			Audit:         []entities.AuditRecord{},
		},
	}
	if err := p.Load(&s.data); err != nil {
		return nil, err
	}
	if s.data.Users == nil {
		s.data.Users = map[string]entities.User{}
	}
	if s.data.Sessions == nil {
		s.data.Sessions = map[string]entities.Session{}
	}
	if s.data.Connections == nil {
		s.data.Connections = map[string]entities.ConnectionProfile{}
	}
	if s.data.Configs == nil {
		s.data.Configs = map[string]entities.ConfigItem{}
	}
	return s, nil
}

func (s *EmbeddedStore) persistLocked() error {
	return s.persister.Save(&s.data)
}

func (s *EmbeddedStore) GetUserByEmail(email string) (entities.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.data.Users {
		if strings.EqualFold(u.Email, email) {
			return u, true
		}
	}
	return entities.User{}, false
}

func (s *EmbeddedStore) GetUserByID(id string) (entities.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.data.Users[id]
	return u, ok
}

func (s *EmbeddedStore) ListUsers() []entities.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.User, 0, len(s.data.Users))
	for _, u := range s.data.Users {
		out = append(out, u)
	}
	return out
}

func (s *EmbeddedStore) SaveUser(u entities.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Users[u.ID] = u
	return s.persistLocked()
}

func (s *EmbeddedStore) SaveSession(sess entities.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Sessions[sess.JTI] = sess
	return s.persistLocked()
}

func (s *EmbeddedStore) RevokeSession(jti string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.data.Sessions[jti]; ok {
		sess.Revoked = true
		s.data.Sessions[jti] = sess
		return s.persistLocked()
	}
	s.data.Sessions[jti] = entities.Session{JTI: jti, Revoked: true, CreatedAt: utils.NowRFC3339()}
	return s.persistLocked()
}

func (s *EmbeddedStore) IsSessionRevoked(jti string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.data.Sessions[jti]
	return ok && sess.Revoked
}

func (s *EmbeddedStore) ListConnections() []entities.ConnectionProfile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.ConnectionProfile, 0, len(s.data.Connections))
	for _, c := range s.data.Connections {
		out = append(out, c)
	}
	return out
}

func (s *EmbeddedStore) GetConnection(id string) (entities.ConnectionProfile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.data.Connections[id]
	return c, ok
}

func (s *EmbeddedStore) SaveConnection(c entities.ConnectionProfile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Connections[c.ID] = c
	return s.persistLocked()
}

func (s *EmbeddedStore) ListConfigs() []entities.ConfigItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.ConfigItem, 0, len(s.data.Configs))
	for _, c := range s.data.Configs {
		out = append(out, c)
	}
	return out
}

func (s *EmbeddedStore) SaveConfig(c entities.ConfigItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Configs[c.Key] = c
	return s.persistLocked()
}

func (s *EmbeddedStore) ListNotifications() []entities.NotificationRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.NotificationRecord, len(s.data.Notifications))
	copy(out, s.data.Notifications)
	return out
}

func (s *EmbeddedStore) SaveNotification(n entities.NotificationRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Notifications = append([]entities.NotificationRecord{n}, s.data.Notifications...)
	if len(s.data.Notifications) > 500 {
		s.data.Notifications = s.data.Notifications[:500]
	}
	return s.persistLocked()
}

func (s *EmbeddedStore) ListAudit(correlationID string, limit int) []entities.AuditRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	out := make([]entities.AuditRecord, 0, len(s.data.Audit))
	for i := len(s.data.Audit) - 1; i >= 0; i-- {
		rec := s.data.Audit[i]
		if correlationID != "" && rec.CorrelationID != correlationID {
			continue
		}
		out = append(out, rec)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func (s *EmbeddedStore) AppendAudit(a entities.AuditRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Audit = append(s.data.Audit, a)
	if len(s.data.Audit) > 5000 {
		s.data.Audit = s.data.Audit[len(s.data.Audit)-5000:]
	}
	return s.persistLocked()
}
