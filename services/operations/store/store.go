package store

import (
	"sync"

	"github.com/orbital-nexus/operations/entities"
	"github.com/orbital-nexus/operations/utils"
)

type Store interface {
	ListApprovals() []entities.ApprovalRecord
	GetApproval(id string) (entities.ApprovalRecord, bool)
	SaveApproval(a entities.ApprovalRecord) error

	ListActions() []entities.ActionRecord
	GetAction(id string) (entities.ActionRecord, bool)
	SaveAction(a entities.ActionRecord) error

	ListVerifications() []entities.VerificationRecord
	SaveVerification(v entities.VerificationRecord) error
}

type snapshot struct {
	Approvals     map[string]entities.ApprovalRecord `json:"approvals"`
	Actions       map[string]entities.ActionRecord   `json:"actions"`
	Verifications []entities.VerificationRecord      `json:"verifications"`
}

type EmbeddedStore struct {
	mu        sync.RWMutex
	persister *utils.JSONPersister
	data      snapshot
}

func NewEmbeddedStore(dataDir string) (*EmbeddedStore, error) {
	p := utils.NewJSONPersister(dataDir, "operations.json")
	s := &EmbeddedStore{
		persister: p,
		data: snapshot{
			Approvals:     map[string]entities.ApprovalRecord{},
			Actions:       map[string]entities.ActionRecord{},
			Verifications: []entities.VerificationRecord{},
		},
	}
	if err := p.Load(&s.data); err != nil {
		return nil, err
	}
	if s.data.Approvals == nil {
		s.data.Approvals = map[string]entities.ApprovalRecord{}
	}
	if s.data.Actions == nil {
		s.data.Actions = map[string]entities.ActionRecord{}
	}
	return s, nil
}

func (s *EmbeddedStore) persistLocked() error { return s.persister.Save(&s.data) }

func (s *EmbeddedStore) ListApprovals() []entities.ApprovalRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.ApprovalRecord, 0, len(s.data.Approvals))
	for _, a := range s.data.Approvals {
		out = append(out, a)
	}
	return out
}

func (s *EmbeddedStore) GetApproval(id string) (entities.ApprovalRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.data.Approvals[id]
	return a, ok
}

func (s *EmbeddedStore) SaveApproval(a entities.ApprovalRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Approvals[a.ID] = a
	return s.persistLocked()
}

func (s *EmbeddedStore) ListActions() []entities.ActionRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.ActionRecord, 0, len(s.data.Actions))
	for _, a := range s.data.Actions {
		out = append(out, a)
	}
	return out
}

func (s *EmbeddedStore) GetAction(id string) (entities.ActionRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.data.Actions[id]
	return a, ok
}

func (s *EmbeddedStore) SaveAction(a entities.ActionRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Actions[a.ID] = a
	return s.persistLocked()
}

func (s *EmbeddedStore) ListVerifications() []entities.VerificationRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.VerificationRecord, len(s.data.Verifications))
	copy(out, s.data.Verifications)
	return out
}

func (s *EmbeddedStore) SaveVerification(v entities.VerificationRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Verifications = append([]entities.VerificationRecord{v}, s.data.Verifications...)
	if len(s.data.Verifications) > 200 {
		s.data.Verifications = s.data.Verifications[:200]
	}
	return s.persistLocked()
}
