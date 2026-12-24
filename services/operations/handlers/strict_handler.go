package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/orbital-nexus/operations/api"
	"github.com/orbital-nexus/operations/entities"
	"github.com/orbital-nexus/operations/services"
	"github.com/orbital-nexus/operations/utils"
)

type StrictHandler struct {
	svc        *services.OperationsService
	storeMode  string
	dataOrigin string
}

func NewStrictHandler(svc *services.OperationsService, storeMode, dataOrigin string) *StrictHandler {
	return &StrictHandler{svc: svc, storeMode: storeMode, dataOrigin: dataOrigin}
}

func actorFromCtx(ctx context.Context) string {
	if c := utils.ClaimsFromContext(ctx); c != nil {
		return c.Email
	}
	return "anonymous"
}

func toApprovalAPI(a entities.ApprovalRecord) api.ApprovalRecord {
	return api.ApprovalRecord{
		Id:              a.ID,
		ElementId:       a.ElementID,
		IncidentId:      utils.Ptr(a.IncidentID),
		ActionType:      a.ActionType,
		ControllerId:    a.ControllerID,
		PrbDeltaPct:     utils.Ptr(a.PRBDeltaPct),
		Rationale:       utils.Ptr(a.Rationale),
		Status:          a.Status,
		RequestedBy:     a.RequestedBy,
		DecidedBy:       utils.Ptr(a.DecidedBy),
		DecisionComment: utils.Ptr(a.DecisionComment),
		PolicyAllowed:   a.PolicyAllowed,
		PolicyReason:    utils.Ptr(a.PolicyReason),
		ActionId:        utils.Ptr(a.ActionID),
		ExpiresAt:       a.ExpiresAt,
		DataOrigin:      a.DataOrigin,
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       utils.Ptr(a.UpdatedAt),
	}
}

func toActionAPI(a entities.ActionRecord) api.ActionRecord {
	return api.ActionRecord{
		Id:                  a.ID,
		ApprovalId:          a.ApprovalID,
		IncidentId:          utils.Ptr(a.IncidentID),
		ElementId:           a.ElementID,
		ActionType:          a.ActionType,
		ControllerId:        a.ControllerID,
		Status:              a.Status,
		DryRun:              a.DryRun,
		IdempotencyKey:      utils.Ptr(a.IdempotencyKey),
		ControllerResponse:  utils.Ptr(a.ControllerResponse),
		VerificationOutcome: utils.Ptr(a.VerificationOutcome),
		DataOrigin:          a.DataOrigin,
		CreatedAt:           a.CreatedAt,
		UpdatedAt:           utils.Ptr(a.UpdatedAt),
	}
}

func toVerAPI(v entities.VerificationRecord) api.VerificationRecord {
	return api.VerificationRecord{
		Id:         v.ID,
		ActionId:   v.ActionID,
		ElementId:  v.ElementID,
		Outcome:    v.Outcome,
		PostKpis:   v.PostKPIs,
		Notes:      v.Notes,
		DataOrigin: v.DataOrigin,
		VerifiedAt: v.VerifiedAt,
	}
}

func (h *StrictHandler) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: "ok", Service: "operations", Version: "1.0.0", StoreMode: h.storeMode, DataOrigin: h.dataOrigin, Timestamp: utils.Ptr(utils.NowRFC3339())}, nil
}

func (h *StrictHandler) GetReadiness(ctx context.Context, _ api.GetReadinessRequestObject) (api.GetReadinessResponseObject, error) {
	return api.GetReadiness200JSONResponse{Status: "ready", Service: "operations", Version: "1.0.0", StoreMode: h.storeMode, DataOrigin: h.dataOrigin, Timestamp: utils.Ptr(utils.NowRFC3339())}, nil
}

func (h *StrictHandler) ListControllers(ctx context.Context, _ api.ListControllersRequestObject) (api.ListControllersResponseObject, error) {
	items := h.svc.ListControllers()
	out := make(api.ListControllers200JSONResponse, 0, len(items))
	for _, c := range items {
		out = append(out, api.ControllerInfo{
			Id: c.ID, Name: utils.Ptr(c.Name), InterfaceType: c.InterfaceType,
			Version: c.Version, SupportedModes: c.SupportedModes, DataOrigin: c.DataOrigin,
		})
	}
	return out, nil
}

func (h *StrictHandler) ListApprovals(ctx context.Context, _ api.ListApprovalsRequestObject) (api.ListApprovalsResponseObject, error) {
	items := h.svc.ListApprovals()
	out := make(api.ListApprovals200JSONResponse, 0, len(items))
	for _, a := range items {
		out = append(out, toApprovalAPI(a))
	}
	return out, nil
}

func (h *StrictHandler) CreateApproval(ctx context.Context, req api.CreateApprovalRequestObject) (api.CreateApprovalResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if !utils.HasAnyRole(utils.ClaimsFromContext(ctx), "admin", "approver", "operator") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "operator/approver/admin role required", cid)
	}
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	app, err := h.svc.CreateApproval(
		actorFromCtx(ctx),
		req.Body.ElementId,
		utils.Deref(req.Body.IncidentId),
		req.Body.ActionType,
		req.Body.ControllerId,
		utils.Deref(req.Body.Rationale),
		utils.Deref(req.Body.PrbDeltaPct),
		utils.Deref(req.Body.TtlMinutes),
		cid,
	)
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.CreateApproval201JSONResponse(toApprovalAPI(app)), nil
}

func (h *StrictHandler) DecideApproval(ctx context.Context, req api.DecideApprovalRequestObject) (api.DecideApprovalResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if !utils.HasAnyRole(utils.ClaimsFromContext(ctx), "admin", "approver") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "approver or admin role required", cid)
	}
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	app, err := h.svc.DecideApproval(actorFromCtx(ctx), req.Id, req.Body.Decision, utils.Deref(req.Body.Comment), cid)
	if errors.Is(err, services.ErrNotFound) {
		return nil, utils.HTTPError(http.StatusNotFound, "NOT_FOUND", err.Error(), cid)
	}
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.DecideApproval200JSONResponse(toApprovalAPI(app)), nil
}

func (h *StrictHandler) ListActions(ctx context.Context, _ api.ListActionsRequestObject) (api.ListActionsResponseObject, error) {
	items := h.svc.ListActions()
	out := make(api.ListActions200JSONResponse, 0, len(items))
	for _, a := range items {
		out = append(out, toActionAPI(a))
	}
	return out, nil
}

func (h *StrictHandler) ExecuteAction(ctx context.Context, req api.ExecuteActionRequestObject) (api.ExecuteActionResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if !utils.HasAnyRole(utils.ClaimsFromContext(ctx), "admin", "approver") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "approver or admin role required", cid)
	}
	dryRun := false
	idem := ""
	if req.Body != nil {
		dryRun = req.Body.DryRun
		idem = utils.Deref(req.Body.IdempotencyKey)
	}
	act, err := h.svc.ExecuteAction(actorFromCtx(ctx), req.Id, dryRun, idem, cid)
	if errors.Is(err, services.ErrNotFound) {
		return nil, utils.HTTPError(http.StatusNotFound, "NOT_FOUND", err.Error(), cid)
	}
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.ExecuteAction200JSONResponse(toActionAPI(act)), nil
}

func (h *StrictHandler) VerifyAction(ctx context.Context, req api.VerifyActionRequestObject) (api.VerifyActionResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if !utils.HasAnyRole(utils.ClaimsFromContext(ctx), "admin", "approver", "operator") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "operator/approver/admin role required", cid)
	}
	ver, err := h.svc.VerifyAction(actorFromCtx(ctx), req.Id, cid)
	if errors.Is(err, services.ErrNotFound) {
		return nil, utils.HTTPError(http.StatusNotFound, "NOT_FOUND", err.Error(), cid)
	}
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.VerifyAction200JSONResponse(toVerAPI(ver)), nil
}

func (h *StrictHandler) RollbackAction(ctx context.Context, req api.RollbackActionRequestObject) (api.RollbackActionResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if !utils.HasAnyRole(utils.ClaimsFromContext(ctx), "admin", "approver") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "approver or admin role required", cid)
	}
	act, err := h.svc.RollbackAction(actorFromCtx(ctx), req.Id, cid)
	if errors.Is(err, services.ErrNotFound) {
		return nil, utils.HTTPError(http.StatusNotFound, "NOT_FOUND", err.Error(), cid)
	}
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.RollbackAction200JSONResponse(toActionAPI(act)), nil
}

func (h *StrictHandler) ListVerifications(ctx context.Context, _ api.ListVerificationsRequestObject) (api.ListVerificationsResponseObject, error) {
	items := h.svc.ListVerifications()
	out := make(api.ListVerifications200JSONResponse, 0, len(items))
	for _, v := range items {
		out = append(out, toVerAPI(v))
	}
	return out, nil
}

func (h *StrictHandler) QueryCopilot(ctx context.Context, req api.QueryCopilotRequestObject) (api.QueryCopilotResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if req.Body == nil || req.Body.Prompt == "" {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "prompt is required", cid)
	}
	ans, ev, next := h.svc.QueryCopilot(req.Body.Prompt)
	return api.QueryCopilot200JSONResponse{
		Answer:               ans,
		Evidence:             ev,
		RecommendedNextSteps: utils.Ptr(next),
		SafetyNotice:         "Copilot is read-only and evidence-backed. Network changes always require policy pass and human approval.",
		DataOrigin:           h.dataOrigin,
		AnsweredAt:           utils.NowRFC3339(),
	}, nil
}

func (h *StrictHandler) GetSummaryReport(ctx context.Context, _ api.GetSummaryReportRequestObject) (api.GetSummaryReportResponseObject, error) {
	return api.GetSummaryReport200JSONResponse(h.svc.SummaryReport()), nil
}
