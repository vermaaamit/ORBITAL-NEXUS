package handlers

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/orbital-nexus/intelligence/api"
	"github.com/orbital-nexus/intelligence/entities"
	"github.com/orbital-nexus/intelligence/services"
	"github.com/orbital-nexus/intelligence/utils"
)

type StrictHandler struct {
	svc        *services.IntelligenceService
	storeMode  string
	dataOrigin string
}

func NewStrictHandler(svc *services.IntelligenceService, storeMode, dataOrigin string) *StrictHandler {
	return &StrictHandler{svc: svc, storeMode: storeMode, dataOrigin: dataOrigin}
}

func toRCAAPI(r entities.RCAReport) api.RCAReport {
	causes := make([]api.RCACause, 0, len(r.ProbableCauses))
	for _, c := range r.ProbableCauses {
		causes = append(causes, api.RCACause{
			Rank:                  c.Rank,
			Cause:                 c.Cause,
			Classification:        c.Classification,
			Confidence:            c.Confidence,
			SupportingEvidence:    c.SupportingEvidence,
			ContradictoryEvidence: utils.Ptr(c.ContradictoryEvidence),
		})
	}
	return api.RCAReport{
		Id:                 r.ID,
		ElementId:          r.ElementID,
		Status:             r.Status,
		ProbableCauses:     causes,
		MissingInformation: r.MissingInformation,
		AffectedServices:   r.AffectedServices,
		ModelVersion:       r.ModelVersion,
		DataOrigin:         r.DataOrigin,
		EvaluatedAt:        r.EvaluatedAt,
	}
}

func (h *StrictHandler) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: "ok", Service: "intelligence", Version: "1.0.0", StoreMode: h.storeMode, DataOrigin: h.dataOrigin, Timestamp: utils.Ptr(utils.NowRFC3339())}, nil
}

func (h *StrictHandler) GetReadiness(ctx context.Context, _ api.GetReadinessRequestObject) (api.GetReadinessResponseObject, error) {
	return api.GetReadiness200JSONResponse{Status: "ready", Service: "intelligence", Version: "1.0.0", StoreMode: h.storeMode, DataOrigin: h.dataOrigin, Timestamp: utils.Ptr(utils.NowRFC3339())}, nil
}

func (h *StrictHandler) ListFeatures(ctx context.Context, _ api.ListFeaturesRequestObject) (api.ListFeaturesResponseObject, error) {
	return api.ListFeatures200JSONResponse(h.svc.ListFeatures()), nil
}

func (h *StrictHandler) DetectAnomalies(ctx context.Context, req api.DetectAnomaliesRequestObject) (api.DetectAnomaliesResponseObject, error) {
	el := "cell-del-001-c1"
	if req.Body != nil && req.Body.ElementId != "" {
		el = req.Body.ElementId
	}
	det, score, risk, findings := h.svc.DetectAnomalies(el)
	return api.DetectAnomalies200JSONResponse{
		Id:              "anom-" + uuid.NewString()[:8],
		ElementId:       el,
		AnomalyDetected: det,
		AnomalyScore:    score,
		DegradationRisk: utils.Ptr(risk),
		Findings:        utils.Ptr(findings),
		ModelVersion:    "mdl-anom-zscore@1.0.0",
		InputWindow:     utils.Ptr("latest-snapshot"),
		DataOrigin:      h.dataOrigin,
		EvaluatedAt:     utils.NowRFC3339(),
	}, nil
}

func (h *StrictHandler) ForecastDegradation(ctx context.Context, req api.ForecastDegradationRequestObject) (api.ForecastDegradationResponseObject, error) {
	el := "cell-del-001-c1"
	if req.Body != nil && req.Body.ElementId != "" {
		el = req.Body.ElementId
	}
	prb, dl, conf, risk, src := h.svc.ForecastDegradation(el)
	return api.ForecastDegradation200JSONResponse{
		ElementId:       el,
		HorizonMinutes:  30,
		PredictedPrbPct: prb,
		PredictedDlMbps: utils.Ptr(dl),
		RiskLevel:       risk,
		Confidence:      conf,
		ModelVersion:    "mdl-forecast-lin@1.0.0",
		EngineSource:    utils.Ptr(src),
		DataOrigin:      h.dataOrigin,
		EvaluatedAt:     utils.Ptr(utils.NowRFC3339()),
	}, nil
}

func (h *StrictHandler) ListModels(ctx context.Context, _ api.ListModelsRequestObject) (api.ListModelsResponseObject, error) {
	items := h.svc.ListModels()
	out := make(api.ListModels200JSONResponse, 0, len(items))
	for _, m := range items {
		out = append(out, api.ModelRecord{
			Id: m.ID, Name: m.Name, Version: m.Version, Domain: m.Domain,
			Status: m.Status, DriftStatus: m.DriftStatus, Notes: utils.Ptr(m.Notes), DataOrigin: m.DataOrigin,
		})
	}
	return out, nil
}

func (h *StrictHandler) AnalyzeRCA(ctx context.Context, req api.AnalyzeRCARequestObject) (api.AnalyzeRCAResponseObject, error) {
	el := "cell-del-001-c1"
	if req.Body != nil && req.Body.ElementId != "" {
		el = req.Body.ElementId
	}
	return api.AnalyzeRCA200JSONResponse(toRCAAPI(h.svc.AnalyzeRCA(el))), nil
}

func (h *StrictHandler) ListRCAReports(ctx context.Context, _ api.ListRCAReportsRequestObject) (api.ListRCAReportsResponseObject, error) {
	items := h.svc.ListRCAReports()
	out := make(api.ListRCAReports200JSONResponse, 0, len(items))
	for _, r := range items {
		out = append(out, toRCAAPI(r))
	}
	return out, nil
}

func (h *StrictHandler) GetKnowledgeGraph(ctx context.Context, _ api.GetKnowledgeGraphRequestObject) (api.GetKnowledgeGraphResponseObject, error) {
	topo := h.svc.FetchTopology()
	return api.GetKnowledgeGraph200JSONResponse{
		"topology_version": topo.Version,
		"node_count":       len(topo.Nodes),
		"edge_count":       len(topo.Edges),
		"conflict_count":   topo.ConflictCount,
		"nodes":            topo.Nodes,
		"edges":            topo.Edges,
		"backing_store":    "relational-projection (Master Plan Section 8)",
		"data_origin":      h.dataOrigin,
	}, nil
}

func (h *StrictHandler) EvaluateTwinScenario(ctx context.Context, req api.EvaluateTwinScenarioRequestObject) (api.EvaluateTwinScenarioResponseObject, error) {
	el := "cell-del-001-c1"
	sc := "PRB_LOAD_BALANCE"
	if req.Body != nil {
		if req.Body.ElementId != "" {
			el = req.Body.ElementId
		}
		if req.Body.ScenarioType != "" {
			sc = req.Body.ScenarioType
		}
	}
	ver, prb, dl, sinr, risk, fid, assump, lim := h.svc.EvaluateTwin(el, sc)
	return api.EvaluateTwinScenario200JSONResponse{
		Id:              "twin-" + uuid.NewString()[:8],
		ElementId:       el,
		ScenarioType:    sc,
		TopologyVersion: ver,
		ExpectedPrbPct:  prb,
		ExpectedDlMbps:  dl,
		ExpectedSinrDb:  sinr,
		RiskScore:       utils.Ptr(risk),
		FidelityScore:   fid,
		Assumptions:     assump,
		Limitations:     lim,
		DataOrigin:      h.dataOrigin,
		EvaluatedAt:     utils.Ptr(utils.NowRFC3339()),
	}, nil
}

func (h *StrictHandler) RecommendHACR(ctx context.Context, req api.RecommendHACRRequestObject) (api.RecommendHACRResponseObject, error) {
	el := "cell-del-001-c1"
	if req.Body != nil && req.Body.ElementId != "" {
		el = req.Body.ElementId
	}
	cands := h.svc.RecommendHACR(el)
	out := make([]api.HACRCandidate, 0, len(cands))
	for _, c := range cands {
		out = append(out, api.HACRCandidate{
			Rank:            c.Rank,
			ActionType:      c.ActionType,
			ControllerId:    c.ControllerID,
			Score:           c.Score,
			RiskLevel:       c.RiskLevel,
			ExpectedBenefit: c.ExpectedBenefit,
			HorizonMinutes:  c.HorizonMinutes,
			PrbDeltaPct:     utils.Ptr(c.PRBDeltaPct),
			Feasible:        utils.Ptr(c.Feasible),
			Explanation:     c.Explanation,
		})
	}
	return api.RecommendHACR200JSONResponse{
		Id:          "hacr-" + uuid.NewString()[:8],
		ElementId:   el,
		Candidates:  out,
		DataOrigin:  h.dataOrigin,
		EvaluatedAt: utils.NowRFC3339(),
	}, nil
}

func (h *StrictHandler) ListPolicies(ctx context.Context, _ api.ListPoliciesRequestObject) (api.ListPoliciesResponseObject, error) {
	items := h.svc.ListPolicies()
	out := make(api.ListPolicies200JSONResponse, 0, len(items))
	for _, p := range items {
		out = append(out, api.PolicyRule{
			Id: p.ID, Name: p.Name, Effect: p.Effect, Domain: utils.Ptr(p.Domain),
			MaxPrbDeltaPct: p.MaxPRBDeltaPct, RequireApproval: p.RequireApproval, Enabled: p.Enabled, Description: utils.Ptr(p.Description),
		})
	}
	return out, nil
}

func (h *StrictHandler) CreatePolicy(ctx context.Context, req api.CreatePolicyRequestObject) (api.CreatePolicyResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if !utils.HasAnyRole(utils.ClaimsFromContext(ctx), "admin") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "admin role required", cid)
	}
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	p := h.svc.CreatePolicy(entities.PolicyRule{
		ID: req.Body.Id, Name: req.Body.Name, Effect: req.Body.Effect, Domain: utils.Deref(req.Body.Domain),
		MaxPRBDeltaPct: req.Body.MaxPrbDeltaPct, RequireApproval: req.Body.RequireApproval, Enabled: req.Body.Enabled, Description: utils.Deref(req.Body.Description),
	})
	return api.CreatePolicy201JSONResponse{
		Id: p.ID, Name: p.Name, Effect: p.Effect, Domain: utils.Ptr(p.Domain),
		MaxPrbDeltaPct: p.MaxPRBDeltaPct, RequireApproval: p.RequireApproval, Enabled: p.Enabled, Description: utils.Ptr(p.Description),
	}, nil
}

func (h *StrictHandler) EvaluatePolicy(ctx context.Context, req api.EvaluatePolicyRequestObject) (api.EvaluatePolicyResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	allowed, reqApp, matched, conflicts, reason := h.svc.EvaluatePolicy(req.Body.ElementId, req.Body.ActionType, req.Body.ControllerId, utils.Deref(req.Body.PrbDeltaPct))
	return api.EvaluatePolicy200JSONResponse{
		Allowed: allowed, RequireApproval: reqApp, MatchedPolicies: matched, Conflicts: conflicts, Reason: reason,
	}, nil
}

func (h *StrictHandler) ListIntents(ctx context.Context, _ api.ListIntentsRequestObject) (api.ListIntentsResponseObject, error) {
	items := h.svc.ListIntents()
	out := make(api.ListIntents200JSONResponse, 0, len(items))
	for _, i := range items {
		out = append(out, api.IntentRecord{
			Id: i.ID, Name: i.Name, TargetElementId: i.TargetElementID, Objective: i.Objective,
			ThresholdMetric: utils.Ptr(i.ThresholdMetric), ThresholdValue: utils.Ptr(i.ThresholdValue),
			Status: i.Status, CreatedAt: utils.Ptr(i.CreatedAt),
		})
	}
	return out, nil
}

func (h *StrictHandler) CreateIntent(ctx context.Context, req api.CreateIntentRequestObject) (api.CreateIntentResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if !utils.HasAnyRole(utils.ClaimsFromContext(ctx), "admin", "operator") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "admin or operator role required", cid)
	}
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	i := h.svc.CreateIntent(entities.IntentRecord{
		ID: req.Body.Id, Name: req.Body.Name, TargetElementID: req.Body.TargetElementId, Objective: req.Body.Objective,
		ThresholdMetric: utils.Deref(req.Body.ThresholdMetric), ThresholdValue: utils.Deref(req.Body.ThresholdValue), Status: req.Body.Status,
	})
	return api.CreateIntent201JSONResponse{
		Id: i.ID, Name: i.Name, TargetElementId: i.TargetElementID, Objective: i.Objective,
		ThresholdMetric: utils.Ptr(i.ThresholdMetric), ThresholdValue: utils.Ptr(i.ThresholdValue),
		Status: i.Status, CreatedAt: utils.Ptr(i.CreatedAt),
	}, nil
}
