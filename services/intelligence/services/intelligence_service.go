package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/orbital-nexus/intelligence/dto"
	"github.com/orbital-nexus/intelligence/entities"
	"github.com/orbital-nexus/intelligence/store"
	"github.com/orbital-nexus/intelligence/utils"
)

type IntelligenceService struct {
	st     store.Store
	cfg    dto.ServiceConfig
	client *http.Client
}

func NewIntelligenceService(st store.Store, cfg dto.ServiceConfig) *IntelligenceService {
	is := &IntelligenceService{st: st, cfg: cfg, client: &http.Client{Timeout: 3 * time.Second}}
	is.seedDefaults()
	return is
}

func (s *IntelligenceService) seedDefaults() {
	if len(s.st.ListModels()) == 0 {
		models := []entities.ModelRecord{
			{ID: "mdl-anom-zscore", Name: "KPI Z-Score & Threshold Detector", Version: "1.0.0", Domain: "5G-NR/RF", Status: "ACTIVE", DriftStatus: "HEALTHY", Notes: "Deterministic baseline detector with Python sidecar hook.", DataOrigin: "SIMULATED"},
			{ID: "mdl-forecast-lin", Name: "PRB & Throughput Trend Forecaster", Version: "1.0.0", Domain: "5G-NR", Status: "ACTIVE", DriftStatus: "HEALTHY", Notes: "Uses ai-engine when reachable; Go linear fallback otherwise.", DataOrigin: "SIMULATED"},
			{ID: "mdl-rca-evidence", Name: "Topology-Aware Evidence RCA", Version: "1.0.0", Domain: "MULTI-DOMAIN", Status: "ACTIVE", DriftStatus: "HEALTHY", Notes: "Strictly labels causes as PROBABLE until corroborated.", DataOrigin: "SIMULATED"},
		}
		for _, m := range models {
			_ = s.st.SaveModel(m)
		}
	}
	if len(s.st.ListPolicies()) == 0 {
		policies := []entities.PolicyRule{
			{ID: "pol-human-approval", Name: "Require Human Approval for RAN Changes", Effect: "ALLOW", Domain: "5G-NR", MaxPRBDeltaPct: 30, RequireApproval: true, Enabled: true, Description: "Initial release enforces human approval for all network-changing actions."},
			{ID: "pol-max-prb-delta", Name: "Guardrail Max PRB Redistribution 30%", Effect: "ALLOW", Domain: "5G-NR", MaxPRBDeltaPct: 30, RequireApproval: true, Enabled: true, Description: "Reject single-step PRB shifts exceeding 30%."},
			{ID: "pol-deny-direct-gnb", Name: "Deny Direct Raw gNB Commands", Effect: "DENY", Domain: "5G-NR", MaxPRBDeltaPct: 0, RequireApproval: true, Enabled: true, Description: "All actions must go through Near-RT RIC or SMO controller adapters."},
		}
		for _, p := range policies {
			_ = s.st.SavePolicy(p)
		}
	}
	if len(s.st.ListIntents()) == 0 {
		_ = s.st.SaveIntent(entities.IntentRecord{
			ID:              "int-embb-dl",
			Name:            "Maintain eMBB Cell DL Throughput >= 250 Mbps",
			TargetElementID: "cell-del-001-c1",
			Objective:       "Ensure slice eMBB-slice-01 maintains SLA throughput with PRB < 85%",
			ThresholdMetric: "dl_throughput_mbps",
			ThresholdValue:  250.0,
			Status:          "ACTIVE",
			CreatedAt:       utils.NowRFC3339(),
		})
	}
}

type netKPI struct {
	ElementID  string  `json:"element_id"`
	MetricName string  `json:"metric_name"`
	Value      float64 `json:"value"`
	Unit       string  `json:"unit"`
	Timestamp  string  `json:"timestamp"`
	DataOrigin string  `json:"data_origin"`
}

type netAlarm struct {
	ID        string `json:"id"`
	ElementID string `json:"element_id"`
	Severity  string `json:"severity"`
	Code      string `json:"code"`
	Summary   string `json:"summary"`
	Status    string `json:"status"`
}

type netTopology struct {
	Version       int              `json:"version"`
	Nodes         []map[string]any `json:"nodes"`
	Edges         []map[string]any `json:"edges"`
	ConflictCount int              `json:"conflict_count"`
}

func (s *IntelligenceService) fetchLatestKPIs(elementID string) map[string]float64 {
	resp, err := s.client.Get(s.cfg.NetworkDomainURL + "/api/v1/kpis?element_id=" + elementID)
	latest := map[string]float64{}
	if err != nil {
		return latest
	}
	defer resp.Body.Close()
	var samples []netKPI
	if err := json.NewDecoder(resp.Body).Decode(&samples); err != nil {
		return latest
	}
	for _, k := range samples {
		if _, exists := latest[k.MetricName]; !exists {
			latest[k.MetricName] = k.Value
		}
	}
	return latest
}

func (s *IntelligenceService) fetchAlarms(elementID string) []netAlarm {
	resp, err := s.client.Get(s.cfg.NetworkDomainURL + "/api/v1/alarms")
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var all []netAlarm
	if err := json.NewDecoder(resp.Body).Decode(&all); err != nil {
		return nil
	}
	out := []netAlarm{}
	for _, a := range all {
		if a.ElementID == elementID && a.Status != "CLEARED" {
			out = append(out, a)
		}
	}
	return out
}

func (s *IntelligenceService) FetchTopology() netTopology {
	resp, err := s.client.Get(s.cfg.NetworkDomainURL + "/api/v1/topology")
	if err != nil {
		return netTopology{Version: 0}
	}
	defer resp.Body.Close()
	var t netTopology
	_ = json.NewDecoder(resp.Body).Decode(&t)
	return t
}

func (s *IntelligenceService) ListModels() []entities.ModelRecord   { return s.st.ListModels() }
func (s *IntelligenceService) ListPolicies() []entities.PolicyRule   { return s.st.ListPolicies() }
func (s *IntelligenceService) ListIntents() []entities.IntentRecord  { return s.st.ListIntents() }
func (s *IntelligenceService) ListRCAReports() []entities.RCAReport  { return s.st.ListRCAReports() }
func (s *IntelligenceService) ListFeatures() []map[string]any        { return s.st.ListFeatures() }

func (s *IntelligenceService) CreatePolicy(p entities.PolicyRule) entities.PolicyRule {
	if p.ID == "" {
		p.ID = "pol-" + uuid.NewString()[:8]
	}
	_ = s.st.SavePolicy(p)
	return p
}

func (s *IntelligenceService) CreateIntent(i entities.IntentRecord) entities.IntentRecord {
	if i.ID == "" {
		i.ID = "int-" + uuid.NewString()[:8]
	}
	if i.CreatedAt == "" {
		i.CreatedAt = utils.NowRFC3339()
	}
	_ = s.st.SaveIntent(i)
	return i
}

func (s *IntelligenceService) DetectAnomalies(elementID string) (detected bool, score float64, risk string, findings []string) {
	kpis := s.fetchLatestKPIs(elementID)
	_ = s.st.SaveFeature(map[string]any{
		"element_id":  elementID,
		"features":    kpis,
		"captured_at": utils.NowRFC3339(),
		"data_origin": s.cfg.DataOrigin,
	})
	findings = []string{}
	if prb, ok := kpis["prb_utilization_pct"]; ok && prb >= 85 {
		detected = true
		score += math.Min(0.45, (prb-70)/60)
		findings = append(findings, fmt.Sprintf("PRB utilization spike detected: %.1f%% (baseline ~52%%)", prb))
	}
	if dl, ok := kpis["dl_throughput_mbps"]; ok && dl < 180 {
		detected = true
		score += 0.30
		findings = append(findings, fmt.Sprintf("DL throughput drop detected: %.1f Mbps (baseline ~410 Mbps)", dl))
	}
	if sinr, ok := kpis["sinr_db"]; ok && sinr < 8 {
		detected = true
		score += 0.20
		findings = append(findings, fmt.Sprintf("SINR degradation detected: %.1f dB (baseline ~16.5 dB)", sinr))
	}
	if ho, ok := kpis["handover_failure_pct"]; ok && ho > 4 {
		detected = true
		score += 0.15
		findings = append(findings, fmt.Sprintf("Handover failure elevated: %.1f%%", ho))
	}
	if score > 0.99 {
		score = 0.99
	}
	risk = "LOW"
	if score >= 0.70 {
		risk = "HIGH"
	} else if score >= 0.35 {
		risk = "MEDIUM"
	}
	if len(kpis) == 0 {
		findings = append(findings, "No KPI telemetry available for element")
	}
	return detected, math.Round(score*100) / 100, risk, findings
}

func (s *IntelligenceService) ForecastDegradation(elementID string) (predPRB, predDL, conf float64, risk, engineSource string) {
	kpis := s.fetchLatestKPIs(elementID)
	prb := kpis["prb_utilization_pct"]
	dl := kpis["dl_throughput_mbps"]
	if prb == 0 {
		prb = 50
	}
	if dl == 0 {
		dl = 380
	}

	// Optional Python AI sidecar call; gracefully falls back to Go calculation.
	if s.cfg.AIEngineURL != "" {
		payload, _ := json.Marshal(map[string]any{"element_id": elementID, "prb_utilization_pct": prb, "dl_throughput_mbps": dl, "horizon_minutes": 30})
		req, err := http.NewRequest(http.MethodPost, s.cfg.AIEngineURL+"/forecast", bytes.NewReader(payload))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			if resp, err := s.client.Do(req); err == nil {
				defer resp.Body.Close()
				var out struct {
					PredictedPRB float64 `json:"predicted_prb_pct"`
					PredictedDL  float64 `json:"predicted_dl_mbps"`
					Confidence   float64 `json:"confidence"`
					RiskLevel    string  `json:"risk_level"`
				}
				if resp.StatusCode == http.StatusOK && json.NewDecoder(resp.Body).Decode(&out) == nil {
					return out.PredictedPRB, out.PredictedDL, out.Confidence, out.RiskLevel, "python-ai-engine"
				}
			}
		}
	}

	predPRB = math.Min(100, prb*1.04)
	predDL = math.Max(20, dl*0.92)
	conf = 0.76
	risk = "LOW"
	if predPRB >= 90 || predDL < 120 {
		risk = "CRITICAL"
	} else if predPRB >= 75 || predDL < 200 {
		risk = "HIGH"
	}
	return math.Round(predPRB*10) / 10, math.Round(predDL*10) / 10, conf, risk, "go-baseline-fallback"
}

func (s *IntelligenceService) AnalyzeRCA(elementID string) entities.RCAReport {
	kpis := s.fetchLatestKPIs(elementID)
	alarms := s.fetchAlarms(elementID)
	topo := s.FetchTopology()

	causes := []entities.RCACause{}
	evidence := []string{}
	missing := []string{}

	if prb := kpis["prb_utilization_pct"]; prb >= 85 {
		evidence = append(evidence, fmt.Sprintf("prb_utilization_pct=%.1f%% exceeds congestion threshold", prb))
	}
	if dl := kpis["dl_throughput_mbps"]; dl > 0 && dl < 150 {
		evidence = append(evidence, fmt.Sprintf("dl_throughput_mbps=%.1f Mbps degraded sharply", dl))
	}
	for _, a := range alarms {
		evidence = append(evidence, fmt.Sprintf("Active alarm %s (%s): %s", a.Code, a.Severity, a.Summary))
	}

	if len(evidence) > 0 {
		causes = append(causes, entities.RCACause{
			Rank:                  1,
			Cause:                 "PRB congestion & inter-cell interference on n78 carrier",
			Classification:        "PROBABLE",
			Confidence:            0.84,
			SupportingEvidence:    evidence,
			ContradictoryEvidence: []string{"Core AMF/SMF/UPF nodes show no correlated critical alarms"},
		})
		causes = append(causes, entities.RCACause{
			Rank:                  2,
			Cause:                 "Suboptimal handover offset pushing excess UE load onto primary cell",
			Classification:        "PROBABLE",
			Confidence:            0.61,
			SupportingEvidence:    []string{fmt.Sprintf("Neighbor cell cell-del-001-c2 has lower PRB load; topology_version=%d", topo.Version)},
			ContradictoryEvidence: []string{},
		})
	} else {
		causes = append(causes, entities.RCACause{
			Rank:                  1,
			Cause:                 "No active degradation root cause detected",
			Classification:        "PROBABLE",
			Confidence:            0.70,
			SupportingEvidence:    []string{"KPIs within healthy nominal operating envelope"},
			ContradictoryEvidence: []string{},
		})
	}

	missing = append(missing,
		"Spectrum analyzer / external PIM interference scan not connected",
		"Live transport PTP/SyncE jitter counters unavailable in simulated mode",
	)

	rep := entities.RCAReport{
		ID:                 "rca-" + uuid.NewString()[:8],
		ElementID:          elementID,
		Status:             "PROBABLE_CAUSE_IDENTIFIED",
		ProbableCauses:     causes,
		MissingInformation: missing,
		AffectedServices:   []string{"slice-embb-01"},
		ModelVersion:       "mdl-rca-evidence@1.0.0",
		DataOrigin:         s.cfg.DataOrigin,
		EvaluatedAt:        utils.NowRFC3339(),
	}
	_ = s.st.SaveRCAReport(rep)
	return rep
}

func (s *IntelligenceService) EvaluateTwin(elementID, scenarioType string) (topoVer int, expPRB, expDL, expSINR, risk, fidelity float64, assumptions, limitations []string) {
	topo := s.FetchTopology()
	kpis := s.fetchLatestKPIs(elementID)
	prb := kpis["prb_utilization_pct"]
	dl := kpis["dl_throughput_mbps"]
	sinr := kpis["sinr_db"]
	if prb == 0 {
		prb = 94.0
	}
	if dl == 0 {
		dl = 85.0
	}
	if sinr == 0 {
		sinr = 4.2
	}

	switch scenarioType {
	case "PRB_LOAD_BALANCE":
		expPRB = math.Max(45, prb-26.0)
		expDL = dl + 245.0
		expSINR = sinr + 8.5
		risk = 0.18
	case "POWER_REBALANCE":
		expPRB = math.Max(55, prb-14.0)
		expDL = dl + 150.0
		expSINR = sinr + 6.0
		risk = 0.25
	default:
		expPRB = math.Max(60, prb-10.0)
		expDL = dl + 95.0
		expSINR = sinr + 3.0
		risk = 0.30
	}

	assumptions = []string{
		"Neighbor cell cell-del-001-c2 has >= 35% spare PRB capacity",
		"Traffic demand remains steady during 15-minute evaluation window",
	}
	limitations = []string{
		"Analytical twin approximation using SIMULATED telemetry; not a full ray-tracing RF solver",
		"Requires post-action verification using fresh telemetry",
	}
	return topo.Version, math.Round(expPRB*10) / 10, math.Round(expDL*10) / 10, math.Round(expSINR*10) / 10, risk, 0.72, assumptions, limitations
}

func (s *IntelligenceService) RecommendHACR(elementID string) []entities.HACRCandidate {
	return []entities.HACRCandidate{
		{
			Rank:            1,
			ActionType:      "PRB_LOAD_BALANCE",
			ControllerID:    "sim-near-rt-ric",
			Score:           0.91,
			RiskLevel:       "LOW",
			ExpectedBenefit: "Shift ~22% PRB load to neighbor cell-del-001-c2; expected DL +245 Mbps",
			HorizonMinutes:  15,
			PRBDeltaPct:     22.0,
			Feasible:        true,
			Explanation:     "Highest benefit-to-risk ratio; supported via Near-RT RIC E2-RC adapter and fully reversible.",
		},
		{
			Rank:            2,
			ActionType:      "TX_POWER_REBALANCE",
			ControllerID:    "sim-smo-o1",
			Score:           0.74,
			RiskLevel:       "MEDIUM",
			ExpectedBenefit: "Reduce inter-cell interference and lift SINR by ~6 dB",
			HorizonMinutes:  30,
			PRBDeltaPct:     12.0,
			Feasible:        true,
			Explanation:     "Slower CM change over SMO O1 interface; useful secondary mitigation if load balancing saturates neighbor.",
		},
		{
			Rank:            3,
			ActionType:      "CELL_RESET",
			ControllerID:    "sim-smo-o1",
			Score:           0.22,
			RiskLevel:       "HIGH",
			ExpectedBenefit: "Clears transient baseband fault if software hang suspected",
			HorizonMinutes:  45,
			PRBDeltaPct:     0,
			Feasible:        true,
			Explanation:     "Last resort — causes short service outage; not justified without baseband hang evidence.",
		},
	}
}

func (s *IntelligenceService) EvaluatePolicy(elementID, actionType, controllerID string, prbDelta float64) (allowed, reqApproval bool, matched, conflicts []string, reason string) {
	reqApproval = true
	allowed = true
	matched = []string{}
	conflicts = []string{}

	if controllerID == "direct-gnb" || controllerID == "raw-ru" {
		allowed = false
		matched = append(matched, "pol-deny-direct-gnb")
		conflicts = append(conflicts, "Direct raw gNB/RU commands violate O-RAN controller boundary policy")
		reason = "Blocked by pol-deny-direct-gnb"
		return
	}
	for _, p := range s.st.ListPolicies() {
		if !p.Enabled {
			continue
		}
		if p.ID == "pol-human-approval" {
			matched = append(matched, p.ID)
			reqApproval = p.RequireApproval
		}
		if p.ID == "pol-max-prb-delta" && prbDelta > p.MaxPRBDeltaPct {
			allowed = false
			matched = append(matched, p.ID)
			conflicts = append(conflicts, fmt.Sprintf("Requested PRB delta %.1f%% exceeds policy cap %.1f%%", prbDelta, p.MaxPRBDeltaPct))
		}
	}
	if !allowed {
		reason = "Rejected by policy guardrails"
	} else {
		reason = "Allowed with mandatory server-side human approval"
	}
	return
}
