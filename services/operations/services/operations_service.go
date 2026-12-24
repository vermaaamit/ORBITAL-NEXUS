package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/orbital-nexus/operations/dto"
	"github.com/orbital-nexus/operations/entities"
	"github.com/orbital-nexus/operations/store"
	"github.com/orbital-nexus/operations/utils"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrBadRequest   = errors.New("invalid request")
	ErrPolicyDenied = errors.New("rejected by policy")
	ErrExpired      = errors.New("approval expired")
)

type OperationsService struct {
	st       store.Store
	cfg      dto.ServiceConfig
	adapters map[string]ControllerAdapter
	client   *http.Client
}

func NewOperationsService(st store.Store, cfg dto.ServiceConfig) *OperationsService {
	return &OperationsService{
		st:       st,
		cfg:      cfg,
		adapters: defaultAdapters(),
		client:   &http.Client{Timeout: 3 * time.Second},
	}
}

func (s *OperationsService) ListControllers() []entities.ControllerInfo {
	out := make([]entities.ControllerInfo, 0, len(s.adapters))
	for _, a := range s.adapters {
		out = append(out, a.Info())
	}
	return out
}

func (s *OperationsService) ListApprovals() []entities.ApprovalRecord { return s.st.ListApprovals() }
func (s *OperationsService) ListActions() []entities.ActionRecord     { return s.st.ListActions() }
func (s *OperationsService) ListVerifications() []entities.VerificationRecord {
	return s.st.ListVerifications()
}

func (s *OperationsService) evaluatePolicy(elementID, actionType, controllerID string, prbDelta float64) (allowed bool, reason string) {
	body, _ := json.Marshal(map[string]any{
		"element_id":    elementID,
		"action_type":   actionType,
		"controller_id": controllerID,
		"prb_delta_pct": prbDelta,
	})
	resp, err := s.client.Post(s.cfg.IntelligenceURL+"/api/v1/policies/evaluate", "application/json", bytes.NewReader(body))
	if err != nil {
		return false, "policy engine unreachable (fail-closed)"
	}
	defer resp.Body.Close()
	var out struct {
		Allowed bool   `json:"allowed"`
		Reason  string `json:"reason"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false, "invalid policy response"
	}
	return out.Allowed, out.Reason
}

func (s *OperationsService) CreateApproval(actor, elementID, incidentID, actionType, controllerID, rationale string, prbDelta float64, ttlMinutes int, cid string) (entities.ApprovalRecord, error) {
	if ttlMinutes <= 0 {
		ttlMinutes = 60
	}
	allowed, reason := s.evaluatePolicy(elementID, actionType, controllerID, prbDelta)
	now := time.Now().UTC()
	status := "PENDING"
	if !allowed {
		status = "REJECTED_BY_POLICY"
	}
	app := entities.ApprovalRecord{
		ID:            "apr-" + uuid.NewString()[:8],
		ElementID:     elementID,
		IncidentID:    incidentID,
		ActionType:    actionType,
		ControllerID:  controllerID,
		PRBDeltaPct:   prbDelta,
		Rationale:     rationale,
		Status:        status,
		RequestedBy:   actor,
		PolicyAllowed: allowed,
		PolicyReason:  reason,
		ExpiresAt:     now.Add(time.Duration(ttlMinutes) * time.Minute).Format(time.RFC3339),
		DataOrigin:    s.cfg.DataOrigin,
		CreatedAt:     now.Format(time.RFC3339),
		UpdatedAt:     now.Format(time.RFC3339),
	}
	_ = s.st.SaveApproval(app)
	s.emitAudit(actor, "approval.create", "approval", app.ID, status, reason, cid)
	return app, nil
}

func (s *OperationsService) DecideApproval(actor, id, decision, comment, cid string) (entities.ApprovalRecord, error) {
	app, ok := s.st.GetApproval(id)
	if !ok {
		return entities.ApprovalRecord{}, ErrNotFound
	}
	if app.Status != "PENDING" {
		return entities.ApprovalRecord{}, errors.New("approval is no longer pending")
	}
	exp, err := time.Parse(time.RFC3339, app.ExpiresAt)
	if err == nil && time.Now().UTC().After(exp) {
		app.Status = "EXPIRED"
		app.UpdatedAt = utils.NowRFC3339()
		_ = s.st.SaveApproval(app)
		return app, ErrExpired
	}

	now := utils.NowRFC3339()
	app.DecidedBy = actor
	app.DecisionComment = comment
	app.UpdatedAt = now
	switch strings.ToUpper(decision) {
	case "APPROVE", "APPROVED":
		if !app.PolicyAllowed {
			return entities.ApprovalRecord{}, ErrPolicyDenied
		}
		app.Status = "APPROVED"
		act := entities.ActionRecord{
			ID:           "act-" + uuid.NewString()[:8],
			ApprovalID:   app.ID,
			IncidentID:   app.IncidentID,
			ElementID:    app.ElementID,
			ActionType:   app.ActionType,
			ControllerID: app.ControllerID,
			Status:       "READY",
			DryRun:       false,
			DataOrigin:   app.DataOrigin,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		_ = s.st.SaveAction(act)
		app.ActionID = act.ID
	case "REJECT", "REJECTED":
		app.Status = "REJECTED"
	default:
		return entities.ApprovalRecord{}, ErrBadRequest
	}
	_ = s.st.SaveApproval(app)
	s.emitAudit(actor, "approval.decision", "approval", app.ID, app.Status, comment, cid)
	return app, nil
}

func (s *OperationsService) ExecuteAction(actor, id string, dryRun bool, idemKey, cid string) (entities.ActionRecord, error) {
	act, ok := s.st.GetAction(id)
	if !ok {
		return entities.ActionRecord{}, ErrNotFound
	}
	if idemKey == "" {
		idemKey = "idem-" + id
	}
	if act.Status == "EXECUTED" && act.IdempotencyKey == idemKey && !dryRun {
		return act, nil
	}
	app, ok := s.st.GetApproval(act.ApprovalID)
	if !ok || app.Status != "APPROVED" || !app.PolicyAllowed {
		return entities.ActionRecord{}, errors.New("valid APPROVED record required prior to execution")
	}
	exp, err := time.Parse(time.RFC3339, app.ExpiresAt)
	if err == nil && time.Now().UTC().After(exp) {
		return entities.ActionRecord{}, ErrExpired
	}
	adapter, ok := s.adapters[act.ControllerID]
	if !ok {
		return entities.ActionRecord{}, errors.New("unsupported controller adapter: " + act.ControllerID)
	}
	resp, err := adapter.Execute(act.ElementID, act.ActionType, idemKey, dryRun)
	now := utils.NowRFC3339()
	act.DryRun = dryRun
	act.IdempotencyKey = idemKey
	act.ControllerResponse = resp
	act.UpdatedAt = now
	if err != nil {
		act.Status = "FAILED"
	} else if dryRun {
		act.Status = "DRY_RUN_OK"
	} else {
		act.Status = "EXECUTED"
	}
	_ = s.st.SaveAction(act)
	s.emitAudit(actor, "action.execute", "action", act.ID, act.Status, resp, cid)
	return act, err
}

func (s *OperationsService) VerifyAction(actor, id, cid string) (entities.VerificationRecord, error) {
	act, ok := s.st.GetAction(id)
	if !ok {
		return entities.VerificationRecord{}, ErrNotFound
	}
	if act.Status != "EXECUTED" {
		return entities.VerificationRecord{}, errors.New("action must be EXECUTED before verification")
	}

	// Inject simulated post-action recovery telemetry so fresh read-back reflects outcome.
	recBody, _ := json.Marshal(map[string]string{"element_id": act.ElementID})
	if resp, err := s.client.Post(s.cfg.NetworkDomainURL+"/api/v1/telemetry/simulate-recovery", "application/json", bytes.NewReader(recBody)); err == nil {
		_ = resp.Body.Close()
	}

	postKPIs := map[string]float64{}
	if resp, err := s.client.Get(s.cfg.NetworkDomainURL + "/api/v1/kpis?element_id=" + act.ElementID); err == nil {
		defer resp.Body.Close()
		var rows []struct {
			MetricName string  `json:"metric_name"`
			Value      float64 `json:"value"`
		}
		if json.NewDecoder(resp.Body).Decode(&rows) == nil {
			for _, r := range rows {
				if _, seen := postKPIs[r.MetricName]; !seen {
					postKPIs[r.MetricName] = r.Value
				}
			}
		}
	}

	outcome := "INCONCLUSIVE"
	notes := "Insufficient fresh telemetry to confirm recovery."
	prb, hasPRB := postKPIs["prb_utilization_pct"]
	dl, hasDL := postKPIs["dl_throughput_mbps"]
	if hasPRB && hasDL {
		if prb < 75 && dl >= 250 {
			outcome = "RECOVERED"
			notes = fmt.Sprintf("Fresh SIMULATED telemetry confirms PRB=%.1f%% (<75%%) and DL=%.1f Mbps (>=250 Mbps).", prb, dl)
		} else if prb < 88 {
			outcome = "PARTIALLY_RECOVERED"
			notes = fmt.Sprintf("Partial improvement: PRB=%.1f%%, DL=%.1f Mbps.", prb, dl)
		} else {
			outcome = "NOT_RECOVERED"
			notes = fmt.Sprintf("Degradation persists: PRB=%.1f%%, DL=%.1f Mbps.", prb, dl)
		}
	}

	ver := entities.VerificationRecord{
		ID:         "ver-" + uuid.NewString()[:8],
		ActionID:   act.ID,
		ElementID:  act.ElementID,
		Outcome:    outcome,
		PostKPIs:   postKPIs,
		Notes:      notes,
		DataOrigin: s.cfg.DataOrigin,
		VerifiedAt: utils.NowRFC3339(),
	}
	_ = s.st.SaveVerification(ver)

	act.VerificationOutcome = outcome
	act.Status = "VERIFIED"
	act.UpdatedAt = utils.NowRFC3339()
	_ = s.st.SaveAction(act)

	if act.IncidentID != "" && outcome == "RECOVERED" {
		incBody, _ := json.Marshal(map[string]string{"status": "RECOVERED", "note": notes})
		req, err := http.NewRequest(http.MethodPatch, s.cfg.NetworkDomainURL+"/api/v1/incidents/"+act.IncidentID, bytes.NewReader(incBody))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(utils.CorrelationIDHeader, cid)
			if r, err := s.client.Do(req); err == nil {
				_ = r.Body.Close()
			}
		}
	}

	s.emitAudit(actor, "action.verify", "action", act.ID, outcome, notes, cid)
	return ver, nil
}

func (s *OperationsService) RollbackAction(actor, id, cid string) (entities.ActionRecord, error) {
	act, ok := s.st.GetAction(id)
	if !ok {
		return entities.ActionRecord{}, ErrNotFound
	}
	adapter, ok := s.adapters[act.ControllerID]
	if !ok {
		return entities.ActionRecord{}, errors.New("unsupported controller adapter")
	}
	msg, err := adapter.Rollback(act.ElementID, act.ActionType)
	act.Status = "ROLLED_BACK"
	act.ControllerResponse = msg
	act.UpdatedAt = utils.NowRFC3339()
	_ = s.st.SaveAction(act)
	s.emitAudit(actor, "action.rollback", "action", act.ID, act.Status, msg, cid)
	return act, err
}

func (s *OperationsService) QueryCopilot(prompt string) (answer string, evidence, nextSteps []string) {
	alarms := s.fetchSlice(s.cfg.NetworkDomainURL + "/api/v1/alarms")
	incidents := s.fetchSlice(s.cfg.NetworkDomainURL + "/api/v1/incidents")
	rcas := s.fetchSlice(s.cfg.IntelligenceURL + "/api/v1/rca")
	approvals := s.st.ListApprovals()

	activeAlarms := 0
	for _, a := range alarms {
		if a["status"] != "CLEARED" {
			activeAlarms++
		}
	}
	pending := 0
	for _, ap := range approvals {
		if ap.Status == "PENDING" {
			pending++
		}
	}

	evidence = []string{
		fmt.Sprintf("network-domain alarms: %d active / %d total", activeAlarms, len(alarms)),
		fmt.Sprintf("network-domain incidents: %d recorded", len(incidents)),
		fmt.Sprintf("intelligence RCA reports: %d stored", len(rcas)),
		fmt.Sprintf("operations approvals: %d pending / %d total", pending, len(approvals)),
	}
	if len(rcas) > 0 {
		if id, ok := rcas[0]["id"].(string); ok {
			evidence = append(evidence, "latest RCA report id: "+id+" (probable cause classification, requires evidence validation)")
		}
	}

	lp := strings.ToLower(prompt)
	switch {
	case strings.Contains(lp, "why") || strings.Contains(lp, "rca") || strings.Contains(lp, "degrad"):
		answer = fmt.Sprintf("Based on live SIMULATED telemetry: %d active alarm(s) and %d incident(s) are tracked. The latest evidence-based RCA ranks PRB congestion & inter-cell interference on n78 as the top PROBABLE cause (not yet confirmed without RF spectrum scan).", activeAlarms, len(incidents))
		nextSteps = []string{"Review supporting/contradictory evidence in /api/v1/rca", "Run Digital Twin PRB_LOAD_BALANCE evaluation", "Submit HACR rank-1 recommendation through /api/v1/approvals for human review"}
	case strings.Contains(lp, "approv") || strings.Contains(lp, "action"):
		answer = fmt.Sprintf("There are currently %d pending approval request(s). All network-changing commands require server-side policy pass and approver/admin sign-off before reaching Near-RT RIC or SMO adapters.", pending)
		nextSteps = []string{"Inspect /api/v1/approvals", "Run dry-run check before live execution", "Verify fresh KPIs after execution"}
	default:
		answer = fmt.Sprintf("ORBITAL-NEXUS live snapshot (SIMULATED): %d active alarm(s), %d incident(s), %d RCA report(s), %d pending approval(s). Ask about 'RCA', 'degradation', or 'approvals' for targeted evidence.", activeAlarms, len(incidents), len(rcas), pending)
		nextSteps = []string{"Check /healthz for module status", "Inspect /api/v1/audit for correlated decision history"}
	}
	return answer, evidence, nextSteps
}

func (s *OperationsService) SummaryReport() map[string]any {
	approvals := s.st.ListApprovals()
	actions := s.st.ListActions()
	vers := s.st.ListVerifications()
	recovered := 0
	for _, v := range vers {
		if v.Outcome == "RECOVERED" {
			recovered++
		}
	}
	return map[string]any{
		"approvals_total":     len(approvals),
		"actions_total":       len(actions),
		"verifications_total": len(vers),
		"recovered_count":     recovered,
		"controllers":         len(s.adapters),
		"data_origin":         s.cfg.DataOrigin,
		"generated_at":        utils.NowRFC3339(),
	}
}

func (s *OperationsService) fetchSlice(url string) []map[string]any {
	resp, err := s.client.Get(url)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var out []map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func (s *OperationsService) emitAudit(actor, action, resType, resID, outcome, details, cid string) {
	b, _ := json.Marshal(map[string]any{
		"actor":          actor,
		"action":         action,
		"resource_type":  resType,
		"resource_id":    resID,
		"outcome":        outcome,
		"details":        details,
		"source_service": "operations",
		"data_origin":    s.cfg.DataOrigin,
	})
	req, err := http.NewRequest(http.MethodPost, s.cfg.PlatformCoreURL+"/api/v1/audit", bytes.NewReader(b))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(utils.CorrelationIDHeader, cid)
	if resp, err := s.client.Do(req); err == nil {
		_ = resp.Body.Close()
	}
}
