package handlers

import (
	"context"

	"github.com/orbital-nexus/gateway/api"
	"github.com/orbital-nexus/gateway/services"
	"github.com/orbital-nexus/gateway/utils"
)

// StrictHandler implements api.StrictServerInterface for the API Gateway.
type StrictHandler struct {
	svc        *services.GatewayService
	dataOrigin string
}

// NewStrictHandler constructs a StrictHandler.
func NewStrictHandler(svc *services.GatewayService, dataOrigin string) *StrictHandler {
	return &StrictHandler{svc: svc, dataOrigin: dataOrigin}
}

func (h *StrictHandler) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	overall, svcs := h.svc.AggregateHealth(ctx)
	return api.GetHealth200JSONResponse{
		Status:     overall,
		Service:    "gateway",
		Version:    "1.0.0",
		DataOrigin: h.dataOrigin,
		Timestamp:  utils.Ptr(utils.NowRFC3339()),
		Services:   svcs,
	}, nil
}

func (h *StrictHandler) GetReadiness(ctx context.Context, _ api.GetReadinessRequestObject) (api.GetReadinessResponseObject, error) {
	overall, svcs := h.svc.AggregateHealth(ctx)
	return api.GetReadiness200JSONResponse{
		Status:     overall,
		Service:    "gateway",
		Version:    "1.0.0",
		DataOrigin: h.dataOrigin,
		Timestamp:  utils.Ptr(utils.NowRFC3339()),
		Services:   svcs,
	}, nil
}
