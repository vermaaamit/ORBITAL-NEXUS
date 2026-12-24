package store

import (
	"sync"

	"github.com/orbital-nexus/network-domain/entities"
	"github.com/orbital-nexus/network-domain/utils"
)

// Store defines the persistence contract owned by network-domain.
type Store interface {
	ListElements(elementType string) []entities.NetworkElement
	GetElement(id string) (entities.NetworkElement, bool)
	SaveElement(el entities.NetworkElement) error

	GetTopologyVersion() int
	ListEdges() []entities.TopologyEdge
	SaveEdge(edge entities.TopologyEdge) error

	AppendKPI(s entities.KPISample) error
	ListKPIs(elementID, metricName string) []entities.KPISample

	ListAlarms() []entities.AlarmRecord
	FindActiveAlarm(elementID, code string) (entities.AlarmRecord, bool)
	SaveAlarm(a entities.AlarmRecord) error

	ListIncidents() []entities.IncidentRecord
	GetIncident(id string) (entities.IncidentRecord, bool)
	FindOpenIncident(elementID string) (entities.IncidentRecord, bool)
	SaveIncident(inc entities.IncidentRecord) error
}

type snapshot struct {
	TopologyVersion int                                `json:"topology_version"`
	Elements        map[string]entities.NetworkElement `json:"elements"`
	Edges           map[string]entities.TopologyEdge   `json:"edges"`
	KPIs            []entities.KPISample               `json:"kpis"`
	Alarms          map[string]entities.AlarmRecord    `json:"alarms"`
	Incidents       map[string]entities.IncidentRecord `json:"incidents"`
}

type EmbeddedStore struct {
	mu        sync.RWMutex
	persister *utils.JSONPersister
	data      snapshot
}

func NewEmbeddedStore(dataDir string) (*EmbeddedStore, error) {
	p := utils.NewJSONPersister(dataDir, "network-domain.json")
	s := &EmbeddedStore{
		persister: p,
		data: snapshot{
			TopologyVersion: 1,
			Elements:        map[string]entities.NetworkElement{},
			Edges:           map[string]entities.TopologyEdge{},
			KPIs:            []entities.KPISample{},
			Alarms:          map[string]entities.AlarmRecord{},
			Incidents:       map[string]entities.IncidentRecord{},
		},
	}
	if err := p.Load(&s.data); err != nil {
		return nil, err
	}
	if s.data.Elements == nil {
		s.data.Elements = map[string]entities.NetworkElement{}
	}
	if s.data.Edges == nil {
		s.data.Edges = map[string]entities.TopologyEdge{}
	}
	if s.data.Alarms == nil {
		s.data.Alarms = map[string]entities.AlarmRecord{}
	}
	if s.data.Incidents == nil {
		s.data.Incidents = map[string]entities.IncidentRecord{}
	}
	if s.data.TopologyVersion == 0 {
		s.data.TopologyVersion = 1
	}
	return s, nil
}

func (s *EmbeddedStore) persistLocked() error { return s.persister.Save(&s.data) }

func (s *EmbeddedStore) ListElements(elementType string) []entities.NetworkElement {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.NetworkElement, 0, len(s.data.Elements))
	for _, el := range s.data.Elements {
		if elementType != "" && el.ElementType != elementType {
			continue
		}
		out = append(out, el)
	}
	return out
}

func (s *EmbeddedStore) GetElement(id string) (entities.NetworkElement, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	el, ok := s.data.Elements[id]
	return el, ok
}

func (s *EmbeddedStore) SaveElement(el entities.NetworkElement) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Elements[el.ID] = el
	s.data.TopologyVersion++
	return s.persistLocked()
}

func (s *EmbeddedStore) GetTopologyVersion() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.TopologyVersion
}

func (s *EmbeddedStore) ListEdges() []entities.TopologyEdge {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.TopologyEdge, 0, len(s.data.Edges))
	for _, e := range s.data.Edges {
		out = append(out, e)
	}
	return out
}

func (s *EmbeddedStore) SaveEdge(edge entities.TopologyEdge) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.TopologyVersion++
	edge.Version = s.data.TopologyVersion
	s.data.Edges[edge.ID] = edge
	return s.persistLocked()
}

func (s *EmbeddedStore) AppendKPI(sample entities.KPISample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.KPIs = append([]entities.KPISample{sample}, s.data.KPIs...)
	if len(s.data.KPIs) > 2000 {
		s.data.KPIs = s.data.KPIs[:2000]
	}
	return s.persistLocked()
}

func (s *EmbeddedStore) ListKPIs(elementID, metricName string) []entities.KPISample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.KPISample, 0, 128)
	for _, k := range s.data.KPIs {
		if elementID != "" && k.ElementID != elementID {
			continue
		}
		if metricName != "" && k.MetricName != metricName {
			continue
		}
		out = append(out, k)
	}
	return out
}

func (s *EmbeddedStore) ListAlarms() []entities.AlarmRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.AlarmRecord, 0, len(s.data.Alarms))
	for _, a := range s.data.Alarms {
		out = append(out, a)
	}
	return out
}

func (s *EmbeddedStore) FindActiveAlarm(elementID, code string) (entities.AlarmRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, a := range s.data.Alarms {
		if a.ElementID == elementID && a.Code == code && a.Status != "CLEARED" {
			return a, true
		}
	}
	return entities.AlarmRecord{}, false
}

func (s *EmbeddedStore) SaveAlarm(a entities.AlarmRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Alarms[a.ID] = a
	return s.persistLocked()
}

func (s *EmbeddedStore) ListIncidents() []entities.IncidentRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entities.IncidentRecord, 0, len(s.data.Incidents))
	for _, i := range s.data.Incidents {
		out = append(out, i)
	}
	return out
}

func (s *EmbeddedStore) GetIncident(id string) (entities.IncidentRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	i, ok := s.data.Incidents[id]
	return i, ok
}

func (s *EmbeddedStore) FindOpenIncident(elementID string) (entities.IncidentRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, i := range s.data.Incidents {
		if i.ElementID == elementID && i.Status != "RECOVERED" && i.Status != "CLOSED" {
			return i, true
		}
	}
	return entities.IncidentRecord{}, false
}

func (s *EmbeddedStore) SaveIncident(inc entities.IncidentRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Incidents[inc.ID] = inc
	return s.persistLocked()
}
