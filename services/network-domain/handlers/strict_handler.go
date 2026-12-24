package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/orbital-nexus/network-domain/api"
	"github.com/orbital-nexus/network-domain/entities"
	"github.com/orbital-nexus/network-domain/services"
	"github.com/orbital-nexus/network-domain/utils"
)

type StrictHandler struct {
	svc        *services.NetworkService
	storeMode  string
	dataOrigin string
}

func NewStrictHandler(svc *services.NetworkService, storeMode, dataOrigin string) *StrictHandler {
	return &StrictHandler{svc: svc, storeMode: storeMode, dataOrigin: dataOrigin}
}

func toElAPI(el entities.NetworkElement) api.NetworkElement {
	return api.NetworkElement{
		Id:          el.ID,
		Name:        el.Name,
		ElementType: el.ElementType,
		Domain:      el.Domain,
		Vendor:      utils.Ptr(el.Vendor),
		Model:       utils.Ptr(el.Model),
		SwVersion:   utils.Ptr(el.SWVersion),
		SiteId:      utils.Ptr(el.SiteID),
		Status:      el.Status,
		SourceId:    utils.Ptr(el.SourceID),
		DataOrigin:  el.DataOrigin,
		UpdatedAt:   utils.Ptr(el.UpdatedAt),
	}
}

func toEdgeAPI(e entities.TopologyEdge) api.TopologyEdge {
	return api.TopologyEdge{
		Id:           e.ID,
		SourceId:     e.SourceID,
		TargetId:     e.TargetID,
		Relationship: e.Relationship,
		Provenance:   e.Provenance,
		Confidence:   e.Confidence,
		ConflictFlag: utils.Ptr(e.ConflictFlag),
		Version:      utils.Ptr(e.Version),
		DataOrigin:   e.DataOrigin,
		UpdatedAt:    utils.Ptr(e.UpdatedAt),
	}
}

func toIncAPI(i entities.IncidentRecord) api.IncidentRecord {
	return api.IncidentRecord{
		Id:         i.ID,
		ElementId:  i.ElementID,
		Severity:   i.Severity,
		Status:     i.Status,
		Summary:    i.Summary,
		Evidence:   i.Evidence,
		AlarmIds:   utils.Ptr(i.AlarmIDs),
		DataOrigin: i.DataOrigin,
		CreatedAt:  i.CreatedAt,
		UpdatedAt:  i.UpdatedAt,
	}
}

func actorFromCtx(ctx context.Context) string {
	if c := utils.ClaimsFromContext(ctx); c != nil {
		return c.Email
	}
	return "internal-service"
}

func (h *StrictHandler) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: "ok", Service: "network-domain", Version: "1.0.0", StoreMode: h.storeMode, DataOrigin: h.dataOrigin, Timestamp: utils.Ptr(utils.NowRFC3339())}, nil
}

func (h *StrictHandler) GetReadiness(ctx context.Context, _ api.GetReadinessRequestObject) (api.GetReadinessResponseObject, error) {
	return api.GetReadiness200JSONResponse{Status: "ready", Service: "network-domain", Version: "1.0.0", StoreMode: h.storeMode, DataOrigin: h.dataOrigin, Timestamp: utils.Ptr(utils.NowRFC3339())}, nil
}

func (h *StrictHandler) ListInventory(ctx context.Context, req api.ListInventoryRequestObject) (api.ListInventoryResponseObject, error) {
	items := h.svc.ListElements(utils.Deref(req.Params.ElementType))
	out := make(api.ListInventory200JSONResponse, 0, len(items))
	for _, el := range items {
		out = append(out, toElAPI(el))
	}
	return out, nil
}

func (h *StrictHandler) CreateInventoryElement(ctx context.Context, req api.CreateInventoryElementRequestObject) (api.CreateInventoryElementResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if !utils.HasAnyRole(utils.ClaimsFromContext(ctx), "admin", "operator") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "admin or operator role required", cid)
	}
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	el, err := h.svc.CreateElement(entities.NetworkElement{
		ID:          req.Body.Id,
		Name:        req.Body.Name,
		ElementType: req.Body.ElementType,
		Domain:      req.Body.Domain,
		Vendor:      utils.Deref(req.Body.Vendor),
		Model:       utils.Deref(req.Body.Model),
		SWVersion:   utils.Deref(req.Body.SwVersion),
		SiteID:      utils.Deref(req.Body.SiteId),
		Status:      req.Body.Status,
		SourceID:    utils.Deref(req.Body.SourceId),
		DataOrigin:  req.Body.DataOrigin,
	})
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.CreateInventoryElement201JSONResponse(toElAPI(el)), nil
}

func (h *StrictHandler) GetTopology(ctx context.Context, _ api.GetTopologyRequestObject) (api.GetTopologyResponseObject, error) {
	ver, nodes, edges, conflicts := h.svc.GetTopology()
	apiNodes := make([]api.NetworkElement, 0, len(nodes))
	for _, n := range nodes {
		apiNodes = append(apiNodes, toElAPI(n))
	}
	apiEdges := make([]api.TopologyEdge, 0, len(edges))
	for _, e := range edges {
		apiEdges = append(apiEdges, toEdgeAPI(e))
	}
	return api.GetTopology200JSONResponse{
		Version:       ver,
		Nodes:         apiNodes,
		Edges:         apiEdges,
		ConflictCount: conflicts,
		DataOrigin:    h.dataOrigin,
		UpdatedAt:     utils.Ptr(utils.NowRFC3339()),
	}, nil
}

func (h *StrictHandler) AddTopologyEdge(ctx context.Context, req api.AddTopologyEdgeRequestObject) (api.AddTopologyEdgeResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if !utils.HasAnyRole(utils.ClaimsFromContext(ctx), "admin", "operator") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "admin or operator role required", cid)
	}
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	edge, err := h.svc.AddEdge(entities.TopologyEdge{
		ID:           req.Body.Id,
		SourceID:     req.Body.SourceId,
		TargetID:     req.Body.TargetId,
		Relationship: req.Body.Relationship,
		Provenance:   req.Body.Provenance,
		Confidence:   req.Body.Confidence,
		DataOrigin:   req.Body.DataOrigin,
	})
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.AddTopologyEdge201JSONResponse(toEdgeAPI(edge)), nil
}

func (h *StrictHandler) IngestTelemetry(ctx context.Context, req api.IngestTelemetryRequestObject) (api.IngestTelemetryResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	samples := make([]entities.KPISample, 0, len(req.Body.Samples))
	for _, s := range req.Body.Samples {
		samples = append(samples, entities.KPISample{
			ElementID:  s.ElementId,
			MetricName: s.MetricName,
			Value:      s.Value,
			Unit:       s.Unit,
			Timestamp:  utils.Deref(s.Timestamp),
		})
	}
	origin := utils.Deref(req.Body.DataOrigin)
	if origin == "" {
		origin = h.dataOrigin
	}
	acc, alm, inc := h.svc.IngestTelemetry(req.Body.SourceId, origin, samples, cid, actorFromCtx(ctx))
	return api.IngestTelemetry202JSONResponse{AcceptedCount: acc, AlarmsTriggered: alm, IncidentIds: inc, DataOrigin: origin}, nil
}

func (h *StrictHandler) SimulateDegradation(ctx context.Context, req api.SimulateDegradationRequestObject) (api.SimulateDegradationResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if !utils.HasAnyRole(utils.ClaimsFromContext(ctx), "admin", "approver", "operator") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "operator/approver/admin role required", cid)
	}
	el := "cell-del-001-c1"
	if req.Body != nil && req.Body.ElementId != "" {
		el = req.Body.ElementId
	}
	samples := []entities.KPISample{
		{ElementID: el, MetricName: "prb_utilization_pct", Value: 94.6, Unit: "%"},
		{ElementID: el, MetricName: "dl_throughput_mbps", Value: 82.4, Unit: "Mbps"},
		{ElementID: el, MetricName: "sinr_db", Value: 4.1, Unit: "dB"},
		{ElementID: el, MetricName: "handover_failure_pct", Value: 7.3, Unit: "%"},
		{ElementID: el, MetricName: "rrc_setup_success_pct", Value: 92.8, Unit: "%"},
	}
	acc, alm, inc := h.svc.IngestTelemetry("conn-sim-ric-01", "SIMULATED", samples, cid, actorFromCtx(ctx))
	return api.SimulateDegradation200JSONResponse{AcceptedCount: acc, AlarmsTriggered: alm, IncidentIds: inc, DataOrigin: "SIMULATED"}, nil
}

func (h *StrictHandler) SimulateRecovery(ctx context.Context, req api.SimulateRecoveryRequestObject) (api.SimulateRecoveryResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	el := "cell-del-001-c1"
	if req.Body != nil && req.Body.ElementId != "" {
		el = req.Body.ElementId
	}
	samples := []entities.KPISample{
		{ElementID: el, MetricName: "prb_utilization_pct", Value: 61.2, Unit: "%"},
		{ElementID: el, MetricName: "dl_throughput_mbps", Value: 368.0, Unit: "Mbps"},
		{ElementID: el, MetricName: "sinr_db", Value: 14.8, Unit: "dB"},
		{ElementID: el, MetricName: "handover_failure_pct", Value: 1.4, Unit: "%"},
		{ElementID: el, MetricName: "rrc_setup_success_pct", Value: 99.1, Unit: "%"},
	}
	acc, alm, inc := h.svc.IngestTelemetry("conn-sim-ric-01", "SIMULATED", samples, cid, actorFromCtx(ctx))
	h.svc.ClearAlarmsForElement(el)
	return api.SimulateRecovery200JSONResponse{AcceptedCount: acc, AlarmsTriggered: alm, IncidentIds: inc, DataOrigin: "SIMULATED"}, nil
}

func (h *StrictHandler) ListKPIs(ctx context.Context, req api.ListKPIsRequestObject) (api.ListKPIsResponseObject, error) {
	items := h.svc.ListKPIs(utils.Deref(req.Params.ElementId), utils.Deref(req.Params.MetricName))
	out := make(api.ListKPIs200JSONResponse, 0, len(items))
	for _, k := range items {
		out = append(out, api.KPISample{
			Id:         k.ID,
			ElementId:  k.ElementID,
			MetricName: k.MetricName,
			Value:      k.Value,
			Unit:       k.Unit,
			Quality:    k.Quality,
			SourceId:   utils.Ptr(k.SourceID),
			Timestamp:  k.Timestamp,
			DataOrigin: k.DataOrigin,
		})
	}
	return out, nil
}

func (h *StrictHandler) ListAlarms(ctx context.Context, _ api.ListAlarmsRequestObject) (api.ListAlarmsResponseObject, error) {
	items := h.svc.ListAlarms()
	out := make(api.ListAlarms200JSONResponse, 0, len(items))
	for _, a := range items {
		out = append(out, api.AlarmRecord{
			Id:                   a.ID,
			ElementId:            a.ElementID,
			Severity:             a.Severity,
			Code:                 a.Code,
			Summary:              a.Summary,
			Status:               a.Status,
			OccurrenceCount:      a.OccurrenceCount,
			CorrelatedIncidentId: utils.Ptr(a.CorrelatedIncidentID),
			DataOrigin:           a.DataOrigin,
			FirstSeenAt:          a.FirstSeenAt,
			LastSeenAt:           a.LastSeenAt,
		})
	}
	return out, nil
}

func (h *StrictHandler) ListIncidents(ctx context.Context, _ api.ListIncidentsRequestObject) (api.ListIncidentsResponseObject, error) {
	items := h.svc.ListIncidents()
	out := make(api.ListIncidents200JSONResponse, 0, len(items))
	for _, i := range items {
		out = append(out, toIncAPI(i))
	}
	return out, nil
}

func (h *StrictHandler) UpdateIncidentStatus(ctx context.Context, req api.UpdateIncidentStatusRequestObject) (api.UpdateIncidentStatusResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	inc, err := h.svc.UpdateIncident(req.Id, req.Body.Status, utils.Deref(req.Body.Note), cid, actorFromCtx(ctx))
	if errors.Is(err, services.ErrNotFound) {
		return nil, utils.HTTPError(http.StatusNotFound, "NOT_FOUND", err.Error(), cid)
	}
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.UpdateIncidentStatus200JSONResponse(toIncAPI(inc)), nil
}

func (h *StrictHandler) GetHealthSLA(ctx context.Context, req api.GetHealthSLARequestObject) (api.GetHealthSLAResponseObject, error) {
	items := h.svc.ComputeHealthSLA(utils.Deref(req.Params.ElementId))
	out := make(api.GetHealthSLA200JSONResponse, 0, len(items))
	for _, hs := range items {
		out = append(out, api.HealthSnapshot{
			ElementId:     hs.ElementID,
			HealthScore:   hs.HealthScore,
			SlaStatus:     hs.SLAStatus,
			ActiveAlarms:  hs.ActiveAlarms,
			KeyIndicators: utils.Ptr(hs.KeyIndicators),
			DataOrigin:    hs.DataOrigin,
			EvaluatedAt:   hs.EvaluatedAt,
		})
	}
	return out, nil
}
