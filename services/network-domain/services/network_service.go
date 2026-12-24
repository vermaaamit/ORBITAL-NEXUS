package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/orbital-nexus/network-domain/dto"
	"github.com/orbital-nexus/network-domain/entities"
	"github.com/orbital-nexus/network-domain/store"
	"github.com/orbital-nexus/network-domain/utils"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrBadRequest = errors.New("invalid request")
)

type NetworkService struct {
	st     store.Store
	cfg    dto.ServiceConfig
	client *http.Client
}

func NewNetworkService(st store.Store, cfg dto.ServiceConfig) *NetworkService {
	ns := &NetworkService{st: st, cfg: cfg, client: &http.Client{Timeout: 3 * time.Second}}
	ns.seedTopology()
	return ns
}

func (s *NetworkService) seedTopology() {
	if len(s.st.ListElements("")) > 0 {
		return
	}
	now := utils.NowRFC3339()
	elements := []entities.NetworkElement{
		{ID: "site-del-001", Name: "Delhi Central Macro Site", ElementType: "SITE", Domain: "5G-RAN", Vendor: "ORBITAL-SIM", Model: "MacroSite-v1", SiteID: "site-del-001", Status: "ACTIVE", SourceID: "conn-sim-smo-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "gnb-del-001", Name: "gNB-DEL-001", ElementType: "GNB", Domain: "5G-RAN", Vendor: "ORBITAL-SIM", Model: "O-gNB-5GNR", SWVersion: "Rel17.2-SIM", SiteID: "site-del-001", Status: "ACTIVE", SourceID: "conn-sim-smo-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "cu-del-001", Name: "O-CU-DEL-001", ElementType: "CU", Domain: "O-RAN", Vendor: "ORBITAL-SIM", Model: "O-CU-CP/UP", SWVersion: "2.4-SIM", SiteID: "site-del-001", Status: "ACTIVE", SourceID: "conn-sim-smo-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "du-del-001", Name: "O-DU-DEL-001", ElementType: "DU", Domain: "O-RAN", Vendor: "ORBITAL-SIM", Model: "O-DU-Midband", SWVersion: "2.4-SIM", SiteID: "site-del-001", Status: "ACTIVE", SourceID: "conn-sim-smo-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "ru-del-001-s1", Name: "O-RU-DEL-001-Sector1", ElementType: "RU", Domain: "O-RAN", Vendor: "ORBITAL-SIM", Model: "mMIMO-64T64R-n78", SWVersion: "1.9-SIM", SiteID: "site-del-001", Status: "ACTIVE", SourceID: "conn-sim-smo-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "cell-del-001-c1", Name: "NR-Cell-DEL-001-C1 (n78 100MHz)", ElementType: "CELL", Domain: "5G-NR", Vendor: "ORBITAL-SIM", Model: "NR-TDD-n78", SWVersion: "Rel17.2-SIM", SiteID: "site-del-001", Status: "ACTIVE", SourceID: "conn-sim-ric-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "cell-del-001-c2", Name: "NR-Cell-DEL-001-C2 (n78 Neighbor)", ElementType: "CELL", Domain: "5G-NR", Vendor: "ORBITAL-SIM", Model: "NR-TDD-n78", SWVersion: "Rel17.2-SIM", SiteID: "site-del-001", Status: "ACTIVE", SourceID: "conn-sim-ric-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "amf-del-01", Name: "AMF-DEL-01", ElementType: "AMF", Domain: "5G-CORE", Vendor: "ORBITAL-SIM", Model: "CloudCore-AMF", SWVersion: "Rel17-SIM", Status: "ACTIVE", SourceID: "conn-sim-core-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "smf-del-01", Name: "SMF-DEL-01", ElementType: "SMF", Domain: "5G-CORE", Vendor: "ORBITAL-SIM", Model: "CloudCore-SMF", SWVersion: "Rel17-SIM", Status: "ACTIVE", SourceID: "conn-sim-core-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "upf-del-01", Name: "UPF-DEL-01", ElementType: "UPF", Domain: "5G-CORE", Vendor: "ORBITAL-SIM", Model: "CloudCore-UPF", SWVersion: "Rel17-SIM", Status: "ACTIVE", SourceID: "conn-sim-core-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "slice-embb-01", Name: "Slice eMBB SST=1 SD=000001", ElementType: "SLICE", Domain: "5G-CORE", Vendor: "ORBITAL-SIM", Status: "ACTIVE", SourceID: "conn-sim-core-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "ric-nearrt-01", Name: "Near-RT RIC Cluster 01", ElementType: "CONTROLLER", Domain: "O-RAN", Vendor: "ORBITAL-SIM", SWVersion: "E2AP-v3-SIM", Status: "ACTIVE", SourceID: "conn-sim-ric-01", DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "ntn-sat-leo-01", Name: "NTN LEO Placeholder Sat-01", ElementType: "SATELLITE", Domain: "NTN", Vendor: "ORBITAL-SIM", Status: "PLANNED", SourceID: "manual-seed", DataOrigin: "SIMULATED", UpdatedAt: now},
	}
	for _, el := range elements {
		_ = s.st.SaveElement(el)
	}

	edges := []entities.TopologyEdge{
		{ID: "edge-1", SourceID: "site-del-001", TargetID: "gnb-del-001", Relationship: "CONTAINS", Provenance: "conn-sim-smo-01", Confidence: 0.99, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-2", SourceID: "gnb-del-001", TargetID: "cu-del-001", Relationship: "CONTAINS", Provenance: "conn-sim-smo-01", Confidence: 0.99, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-3", SourceID: "gnb-del-001", TargetID: "du-del-001", Relationship: "CONTAINS", Provenance: "conn-sim-smo-01", Confidence: 0.99, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-4", SourceID: "du-del-001", TargetID: "ru-del-001-s1", Relationship: "CONNECTS_TO", Provenance: "conn-sim-smo-01", Confidence: 0.97, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-5", SourceID: "ru-del-001-s1", TargetID: "cell-del-001-c1", Relationship: "SERVES", Provenance: "conn-sim-smo-01", Confidence: 0.99, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-6", SourceID: "cell-del-001-c1", TargetID: "cell-del-001-c2", Relationship: "NEIGHBOR_OF", Provenance: "conn-sim-ric-01", Confidence: 0.95, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-7", SourceID: "cell-del-001-c1", TargetID: "ric-nearrt-01", Relationship: "CONTROLLED_BY", Provenance: "conn-sim-ric-01", Confidence: 1.0, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-8", SourceID: "cu-del-001", TargetID: "amf-del-01", Relationship: "DEPENDS_ON", Provenance: "conn-sim-core-01", Confidence: 0.96, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-9", SourceID: "cu-del-001", TargetID: "upf-del-01", Relationship: "DEPENDS_ON", Provenance: "conn-sim-core-01", Confidence: 0.96, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-10", SourceID: "amf-del-01", TargetID: "smf-del-01", Relationship: "CONNECTS_TO", Provenance: "conn-sim-core-01", Confidence: 0.98, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-11", SourceID: "smf-del-01", TargetID: "upf-del-01", Relationship: "CONNECTS_TO", Provenance: "conn-sim-core-01", Confidence: 0.98, DataOrigin: "SIMULATED", UpdatedAt: now},
		{ID: "edge-12", SourceID: "cell-del-001-c1", TargetID: "slice-embb-01", Relationship: "SERVES", Provenance: "conn-sim-core-01", Confidence: 0.94, DataOrigin: "SIMULATED", UpdatedAt: now},
	}
	for _, e := range edges {
		_ = s.st.SaveEdge(e)
	}

	// Seed healthy baseline KPIs for cell-del-001-c1 and neighbor cell-del-001-c2.
	baseline := []struct {
		el, metric, unit string
		val              float64
	}{
		{"cell-del-001-c1", "prb_utilization_pct", "%", 52.0},
		{"cell-del-001-c1", "dl_throughput_mbps", "Mbps", 410.0},
		{"cell-del-001-c1", "sinr_db", "dB", 16.5},
		{"cell-del-001-c1", "rsrp_dbm", "dBm", -84.0},
		{"cell-del-001-c1", "handover_failure_pct", "%", 1.1},
		{"cell-del-001-c1", "rrc_setup_success_pct", "%", 99.4},
		{"cell-del-001-c2", "prb_utilization_pct", "%", 38.0},
		{"cell-del-001-c2", "dl_throughput_mbps", "Mbps", 460.0},
		{"cell-del-001-c2", "sinr_db", "dB", 18.2},
	}
	for _, b := range baseline {
		_ = s.st.AppendKPI(entities.KPISample{
			ID:         uuid.NewString(),
			ElementID:  b.el,
			MetricName: b.metric,
			Value:      b.val,
			Unit:       b.unit,
			Quality:    "VALID",
			SourceID:   "conn-sim-ric-01",
			Timestamp:  now,
			DataOrigin: "SIMULATED",
		})
	}
}

func (s *NetworkService) ListElements(elementType string) []entities.NetworkElement {
	return s.st.ListElements(elementType)
}

func (s *NetworkService) CreateElement(el entities.NetworkElement) (entities.NetworkElement, error) {
	if el.ID == "" || el.Name == "" || el.ElementType == "" {
		return entities.NetworkElement{}, ErrBadRequest
	}
	if el.DataOrigin == "" {
		el.DataOrigin = s.cfg.DataOrigin
	}
	el.UpdatedAt = utils.NowRFC3339()
	return el, s.st.SaveElement(el)
}

func (s *NetworkService) GetTopology() (version int, nodes []entities.NetworkElement, edges []entities.TopologyEdge, conflicts int) {
	nodes = s.st.ListElements("")
	edges = s.st.ListEdges()
	for _, e := range edges {
		if e.ConflictFlag {
			conflicts++
		}
	}
	return s.st.GetTopologyVersion(), nodes, edges, conflicts
}

func (s *NetworkService) AddEdge(edge entities.TopologyEdge) (entities.TopologyEdge, error) {
	if edge.SourceID == "" || edge.TargetID == "" || edge.Relationship == "" {
		return entities.TopologyEdge{}, ErrBadRequest
	}
	if edge.ID == "" {
		edge.ID = "edge-" + uuid.NewString()[:8]
	}
	if edge.DataOrigin == "" {
		edge.DataOrigin = s.cfg.DataOrigin
	}
	_, srcOK := s.st.GetElement(edge.SourceID)
	_, dstOK := s.st.GetElement(edge.TargetID)
	if !srcOK || !dstOK {
		// Never invent missing relationships silently — flag incomplete/conflicting.
		edge.ConflictFlag = true
	}
	edge.UpdatedAt = utils.NowRFC3339()
	return edge, s.st.SaveEdge(edge)
}

func (s *NetworkService) IngestTelemetry(sourceID, dataOrigin string, inputs []entities.KPISample, correlationID, actor string) (accepted int, alarmsTriggered int, incidentIDs []string) {
	if dataOrigin == "" {
		dataOrigin = s.cfg.DataOrigin
	}
	incidentSet := map[string]bool{}
	for _, in := range inputs {
		ts := in.Timestamp
		if ts == "" {
			ts = utils.NowRFC3339()
		}
		sample := entities.KPISample{
			ID:         uuid.NewString(),
			ElementID:  in.ElementID,
			MetricName: in.MetricName,
			Value:      in.Value,
			Unit:       in.Unit,
			Quality:    "VALID",
			SourceID:   sourceID,
			Timestamp:  ts,
			DataOrigin: dataOrigin,
		}
		if sample.Value < -200 || sample.Value > 100000 {
			sample.Quality = "OUT_OF_RANGE"
		}
		_ = s.st.AppendKPI(sample)
		accepted++

		if code, sev, summary, breach := evaluateThreshold(sample); breach {
			alarm, inc := s.raiseAlarmAndCorrelate(sample, code, sev, summary)
			alarmsTriggered++
			if inc.ID != "" {
				incidentSet[inc.ID] = true
			}
			s.emitAudit(actor, "alarm.raised", "alarm", alarm.ID, "RECORDED", summary, correlationID, dataOrigin)
		}
	}
	incidentIDs = make([]string, 0, len(incidentSet))
	for id := range incidentSet {
		incidentIDs = append(incidentIDs, id)
	}
	return accepted, alarmsTriggered, incidentIDs
}

func evaluateThreshold(s entities.KPISample) (code, sev, summary string, breach bool) {
	switch s.MetricName {
	case "prb_utilization_pct":
		if s.Value >= 90 {
			return "RAN_PRB_CONGESTION", "CRITICAL", fmt.Sprintf("PRB utilization critical at %.1f%% on %s", s.Value, s.ElementID), true
		}
		if s.Value >= 80 {
			return "RAN_PRB_HIGH", "MAJOR", fmt.Sprintf("PRB utilization elevated at %.1f%% on %s", s.Value, s.ElementID), true
		}
	case "dl_throughput_mbps":
		if s.Value < 120 {
			return "RAN_DL_THROUGHPUT_DROP", "CRITICAL", fmt.Sprintf("DL throughput degraded to %.1f Mbps on %s", s.Value, s.ElementID), true
		}
	case "sinr_db":
		if s.Value < 6 {
			return "RF_LOW_SINR", "MAJOR", fmt.Sprintf("SINR degraded to %.1f dB on %s", s.Value, s.ElementID), true
		}
	case "handover_failure_pct":
		if s.Value >= 5 {
			return "RAN_HO_FAILURE_HIGH", "MAJOR", fmt.Sprintf("Handover failure rate elevated at %.1f%% on %s", s.Value, s.ElementID), true
		}
	}
	return "", "", "", false
}

func (s *NetworkService) raiseAlarmAndCorrelate(sample entities.KPISample, code, sev, summary string) (entities.AlarmRecord, entities.IncidentRecord) {
	now := utils.NowRFC3339()
	alarm, exists := s.st.FindActiveAlarm(sample.ElementID, code)
	if exists {
		alarm.OccurrenceCount++
		alarm.LastSeenAt = now
		alarm.Summary = summary
	} else {
		alarm = entities.AlarmRecord{
			ID:              "alm-" + uuid.NewString()[:8],
			ElementID:       sample.ElementID,
			Severity:        sev,
			Code:            code,
			Summary:         summary,
			Status:          "ACTIVE",
			OccurrenceCount: 1,
			DataOrigin:      sample.DataOrigin,
			FirstSeenAt:     now,
			LastSeenAt:      now,
		}
	}

	inc, hasOpen := s.st.FindOpenIncident(sample.ElementID)
	if !hasOpen {
		inc = entities.IncidentRecord{
			ID:         "inc-" + uuid.NewString()[:8],
			ElementID:  sample.ElementID,
			Severity:   sev,
			Status:     "OPEN",
			Summary:    "Service degradation detected on " + sample.ElementID,
			Evidence:   []string{summary},
			AlarmIDs:   []string{alarm.ID},
			DataOrigin: sample.DataOrigin,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
	} else {
		inc.UpdatedAt = now
		if sev == "CRITICAL" {
			inc.Severity = "CRITICAL"
		}
		inc.Evidence = append(inc.Evidence, summary)
		hasAlarm := false
		for _, id := range inc.AlarmIDs {
			if id == alarm.ID {
				hasAlarm = true
			}
		}
		if !hasAlarm {
			inc.AlarmIDs = append(inc.AlarmIDs, alarm.ID)
		}
	}
	alarm.CorrelatedIncidentID = inc.ID
	_ = s.st.SaveIncident(inc)
	_ = s.st.SaveAlarm(alarm)

	if el, ok := s.st.GetElement(sample.ElementID); ok {
		el.Status = "DEGRADED"
		el.UpdatedAt = now
		_ = s.st.SaveElement(el)
	}
	return alarm, inc
}

func (s *NetworkService) ClearAlarmsForElement(elementID string) {
	now := utils.NowRFC3339()
	for _, a := range s.st.ListAlarms() {
		if a.ElementID == elementID && a.Status != "CLEARED" {
			a.Status = "CLEARED"
			a.LastSeenAt = now
			_ = s.st.SaveAlarm(a)
		}
	}
	if el, ok := s.st.GetElement(elementID); ok {
		el.Status = "ACTIVE"
		el.UpdatedAt = now
		_ = s.st.SaveElement(el)
	}
}

func (s *NetworkService) ListKPIs(elementID, metric string) []entities.KPISample {
	return s.st.ListKPIs(elementID, metric)
}

func (s *NetworkService) ListAlarms() []entities.AlarmRecord { return s.st.ListAlarms() }

func (s *NetworkService) ListIncidents() []entities.IncidentRecord { return s.st.ListIncidents() }

func (s *NetworkService) UpdateIncident(id, status, note, correlationID, actor string) (entities.IncidentRecord, error) {
	inc, ok := s.st.GetIncident(id)
	if !ok {
		return entities.IncidentRecord{}, ErrNotFound
	}
	inc.Status = status
	inc.UpdatedAt = utils.NowRFC3339()
	if note != "" {
		inc.Evidence = append(inc.Evidence, note)
	}
	if err := s.st.SaveIncident(inc); err != nil {
		return entities.IncidentRecord{}, err
	}
	s.emitAudit(actor, "incident.update", "incident", inc.ID, status, note, correlationID, inc.DataOrigin)
	return inc, nil
}

func (s *NetworkService) ComputeHealthSLA(elementID string) []entities.HealthSnapshot {
	elements := s.st.ListElements("")
	alarms := s.st.ListAlarms()
	now := utils.NowRFC3339()
	out := make([]entities.HealthSnapshot, 0)
	for _, el := range elements {
		if elementID != "" && el.ID != elementID {
			continue
		}
		if el.ElementType != "CELL" && el.ElementType != "GNB" && el.ElementType != "AMF" && el.ElementType != "UPF" && el.ElementType != "SLICE" {
			continue
		}
		active := 0
		penalty := 0.0
		for _, a := range alarms {
			if a.ElementID == el.ID && a.Status != "CLEARED" {
				active++
				if a.Severity == "CRITICAL" {
					penalty += 30
				} else {
					penalty += 15
				}
			}
		}
		latest := map[string]float64{}
		for _, k := range s.st.ListKPIs(el.ID, "") {
			if _, seen := latest[k.MetricName]; !seen {
				latest[k.MetricName] = k.Value
			}
		}
		score := 100.0 - penalty
		if prb, ok := latest["prb_utilization_pct"]; ok && prb > 85 {
			score -= 10
		}
		if score < 0 {
			score = 0
		}
		sla := "COMPLIANT"
		if score < 60 {
			sla = "BREACHED"
		} else if score < 85 {
			sla = "AT_RISK"
		}
		out = append(out, entities.HealthSnapshot{
			ElementID:     el.ID,
			HealthScore:   score,
			SLAStatus:     sla,
			ActiveAlarms:  active,
			KeyIndicators: latest,
			DataOrigin:    el.DataOrigin,
			EvaluatedAt:   now,
		})
	}
	return out
}

func (s *NetworkService) emitAudit(actor, action, resType, resID, outcome, details, cid, origin string) {
	if s.cfg.PlatformCoreURL == "" {
		return
	}
	payload := map[string]any{
		"actor":          actor,
		"action":         action,
		"resource_type":  resType,
		"resource_id":    resID,
		"outcome":        outcome,
		"details":        details,
		"source_service": "network-domain",
		"data_origin":    origin,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	req, err := http.NewRequest(http.MethodPost, s.cfg.PlatformCoreURL+"/api/v1/audit", bytes.NewReader(b))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(utils.CorrelationIDHeader, cid)
	resp, err := s.client.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
}
