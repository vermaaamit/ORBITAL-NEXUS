package store

import (
	"sync"

	"github.com/orbital-nexus/intelligence/entities"
	"github.com/orbital-nexus/intelligence/utils"
)

type Store interface {
	ListModels() []entities.ModelRecord
	SaveModel(m entities.ModelRecord) error

	ListPolicies() []entities.PolicyRule
	SavePolicy(p entities.PolicyRule) error

	ListIntents() []entities.IntentRecord
	SaveIntent(i entities.IntentRecord) error

	ListRCAReports() []entities.RCAReport
	SaveRCAReport(r entities.RCAReport) error

	SaveFeature(f map[string]any) error
	ListFeatures() []map[string]any
}

type snapshot struct {
	Models     map[string]entities.ModelRecord   `json:"models"`
	Policies   map[string]entities.PolicyRule    `json:"policies"`
	Intents    map[string]entities.IntentRecord  `json:"intents"`
	RCAReports []entities.RCAReport              `json:"rca_reports"`
	Features   []map[string]any                  `json:"features"`
}

type EmbeddedStore struct {
	mu        sync.RWMutex
	persister *utils.JSONPersister
	data      snapshot
}

func NewEmbeddedStore(dataDir string) (*EmbeddedStore, error) {
	p := utils.NewJSONPersister(dataDir, "intelligence.json")
	s := &EmbeddedStore{
		persister: p,
		data: snapshot{
			Models:     map[string]entities.ModelRecord{},
			Policies:   map[string]entities.PolicyRule{},
			Intents:    map[string]entities.IntentRecord{},
			RCAReports: []entities.RCAReport{},
			Features:   []map[string]any{},
		},
	}
	if err := p.Load(&s.data); err != nil {
		return nil, err
	}
	if s.data.Models == nil {
		s.data.Models = map[string]entities.ModelRecord{}
	}
	if s.data.Policies == nil {
		s.data.Policies = map[string]entities.PolicyRule{}
	}
	if s.data.Intents == nil {
		s.data.Intents = map[string]entities.IntentRecord{}
	}
	return s, nil
}

func (s *EmbeddedStore) persistLocked() error { return s.persister.Save(&s.data) }

func (s *EmbeddedStore) ListModels() []entities.ModelRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.ModelRecord, 0, len(s.data.Models))
	for _, m := range s.data.Models {
		out = append(out, m)
	}
	return out
}

func (s *EmbeddedStore) SaveModel(m entities.ModelRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Models[m.ID] = m
	return s.persistLocked()
}

func (s *EmbeddedStore) ListPolicies() []entities.PolicyRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.PolicyRule, 0, len(s.data.Policies))
	for _, p := range s.data.Policies {
		out = append(out, p)
	}
	return out
}

func (s *EmbeddedStore) SavePolicy(p entities.PolicyRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Policies[p.ID] = p
	return s.persistLocked()
}

func (s *EmbeddedStore) ListIntents() []entities.IntentRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.IntentRecord, 0, len(s.data.Intents))
	for _, i := range s.data.Intents {
		out = append(out, i)
	}
	return out
}

func (s *EmbeddedStore) SaveIntent(i entities.IntentRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Intents[i.ID] = i
	return s.persistLocked()
}

func (s *EmbeddedStore) ListRCAReports() []entities.RCAReport {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.RCAReport, len(s.data.RCAReports))
	copy(out, s.data.RCAReports)
	return out
}

func (s *EmbeddedStore) SaveRCAReport(r entities.RCAReport) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.RCAReports = append([]entities.RCAReport{r}, s.data.RCAReports...)
	if len(s.data.RCAReports) > 100 {
		s.data.RCAReports = s.data.RCAReports[:100]
	}
	return s.persistLocked()
}

func (s *EmbeddedStore) SaveFeature(f map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Features = append([]map[string]any{f}, s.data.Features...)
	if len(s.data.Features) > 200 {
		s.data.Features = s.data.Features[:200]
	}
	return s.persistLocked()
}

func (s *EmbeddedStore) ListFeatures() []map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]map[string]any, len(s.data.Features))
	copy(out, s.data.Features)
	return out
}
