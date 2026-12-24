package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/orbital-nexus/platform-core/api"
	"github.com/orbital-nexus/platform-core/entities"
	"github.com/orbital-nexus/platform-core/services"
	"github.com/orbital-nexus/platform-core/utils"
)

// StrictHandler implements api.StrictServerInterface for platform-core.
type StrictHandler struct {
	svc        *services.PlatformService
	storeMode  string
	dataOrigin string
}

// NewStrictHandler constructs a StrictHandler.
func NewStrictHandler(svc *services.PlatformService, storeMode, dataOrigin string) *StrictHandler {
	return &StrictHandler{svc: svc, storeMode: storeMode, dataOrigin: dataOrigin}
}

func toUserView(u entities.User) api.UserView {
	return api.UserView{
		Id:        u.ID,
		Email:     u.Email,
		FullName:  u.FullName,
		Roles:     u.Roles,
		Active:    u.Active,
		CreatedAt: u.CreatedAt,
	}
}

func toConnAPI(c entities.ConnectionProfile) api.ConnectionProfile {
	return api.ConnectionProfile{
		Id:           c.ID,
		Name:         c.Name,
		Vendor:       utils.Ptr(c.Vendor),
		DomainType:   c.DomainType,
		Protocol:     c.Protocol,
		Endpoint:     c.Endpoint,
		Port:         c.Port,
		AuthType:     c.AuthType,
		SecretRef:    c.SecretRef,
		TlsVerify:    c.TLSVerify,
		Status:       c.Status,
		Version:      utils.Ptr(c.Version),
		Capabilities: c.Capabilities,
		RetryCount:   utils.Ptr(c.RetryCount),
		LastSeenAt:   utils.Ptr(c.LastSeenAt),
		LastError:    utils.Ptr(c.LastError),
		DataOrigin:   c.DataOrigin,
		CreatedAt:    c.CreatedAt,
		UpdatedAt:    c.UpdatedAt,
	}
}

func toAuditAPI(a entities.AuditRecord) api.AuditRecord {
	return api.AuditRecord{
		Id:            a.ID,
		Actor:         a.Actor,
		Roles:         utils.Ptr(a.Roles),
		Action:        a.Action,
		ResourceType:  a.ResourceType,
		ResourceId:    a.ResourceID,
		Outcome:       a.Outcome,
		Details:       utils.Ptr(a.Details),
		CorrelationId: a.CorrelationID,
		SourceService: utils.Ptr(a.SourceService),
		DataOrigin:    a.DataOrigin,
		Timestamp:     a.Timestamp,
	}
}

func (h *StrictHandler) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{
		Status:     "ok",
		Service:    "platform-core",
		Version:    "1.0.0",
		StoreMode:  h.storeMode,
		DataOrigin: h.dataOrigin,
		Timestamp:  utils.Ptr(utils.NowRFC3339()),
	}, nil
}

func (h *StrictHandler) GetReadiness(ctx context.Context, _ api.GetReadinessRequestObject) (api.GetReadinessResponseObject, error) {
	return api.GetReadiness200JSONResponse{
		Status:     "ready",
		Service:    "platform-core",
		Version:    "1.0.0",
		StoreMode:  h.storeMode,
		DataOrigin: h.dataOrigin,
		Timestamp:  utils.Ptr(utils.NowRFC3339()),
	}, nil
}

func (h *StrictHandler) Login(ctx context.Context, req api.LoginRequestObject) (api.LoginResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if req.Body == nil || req.Body.Email == "" || req.Body.Password == "" {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "email and password are required", cid)
	}
	tok, exp, u, err := h.svc.Login(req.Body.Email, req.Body.Password, cid)
	if err != nil {
		return nil, utils.HTTPError(http.StatusUnauthorized, "UNAUTHORIZED", "invalid email or password", cid)
	}
	return api.Login200JSONResponse{
		AccessToken: tok,
		TokenType:   "Bearer",
		ExpiresAt:   exp.UTC().Format("2006-01-02T15:04:05Z"),
		User:        toUserView(u),
	}, nil
}

func (h *StrictHandler) Logout(ctx context.Context, _ api.LogoutRequestObject) (api.LogoutResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	claims := utils.ClaimsFromContext(ctx)
	if claims == nil {
		return nil, utils.HTTPError(http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", cid)
	}
	if err := h.svc.Logout(claims, cid); err != nil {
		return nil, utils.HTTPError(http.StatusInternalServerError, "INTERNAL", err.Error(), cid)
	}
	return api.Logout200JSONResponse{Message: "session revoked"}, nil
}

func (h *StrictHandler) GetMe(ctx context.Context, _ api.GetMeRequestObject) (api.GetMeResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	claims := utils.ClaimsFromContext(ctx)
	if claims == nil {
		return nil, utils.HTTPError(http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", cid)
	}
	u, ok := h.svc.GetUserByID(claims.UserID)
	if !ok {
		return nil, utils.HTTPError(http.StatusNotFound, "NOT_FOUND", "user not found", cid)
	}
	return api.GetMe200JSONResponse(toUserView(u)), nil
}

func (h *StrictHandler) ListUsers(ctx context.Context, _ api.ListUsersRequestObject) (api.ListUsersResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	claims := utils.ClaimsFromContext(ctx)
	if !utils.HasAnyRole(claims, "admin") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "admin role required", cid)
	}
	users := h.svc.ListUsers()
	out := make(api.ListUsers200JSONResponse, 0, len(users))
	for _, u := range users {
		out = append(out, toUserView(u))
	}
	return out, nil
}

func (h *StrictHandler) CreateUser(ctx context.Context, req api.CreateUserRequestObject) (api.CreateUserResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	claims := utils.ClaimsFromContext(ctx)
	if !utils.HasAnyRole(claims, "admin") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "admin role required", cid)
	}
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	u, err := h.svc.CreateUser(claims, req.Body.Email, req.Body.FullName, req.Body.Password, req.Body.Roles, cid)
	if errors.Is(err, services.ErrConflict) {
		return nil, utils.HTTPError(http.StatusConflict, "CONFLICT", err.Error(), cid)
	}
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.CreateUser201JSONResponse(toUserView(u)), nil
}

func (h *StrictHandler) ListConnections(ctx context.Context, _ api.ListConnectionsRequestObject) (api.ListConnectionsResponseObject, error) {
	items := h.svc.ListConnections()
	out := make(api.ListConnections200JSONResponse, 0, len(items))
	for _, c := range items {
		out = append(out, toConnAPI(c))
	}
	return out, nil
}

func (h *StrictHandler) CreateConnection(ctx context.Context, req api.CreateConnectionRequestObject) (api.CreateConnectionResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	claims := utils.ClaimsFromContext(ctx)
	if !utils.HasAnyRole(claims, "admin", "operator") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "admin or operator role required", cid)
	}
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	tlsVerify := true
	if req.Body.TlsVerify != nil {
		tlsVerify = *req.Body.TlsVerify
	}
	c, err := h.svc.CreateConnection(claims, entities.ConnectionProfile{
		Name:       req.Body.Name,
		Vendor:     utils.Deref(req.Body.Vendor),
		DomainType: req.Body.DomainType,
		Protocol:   req.Body.Protocol,
		Endpoint:   req.Body.Endpoint,
		Port:       req.Body.Port,
		AuthType:   req.Body.AuthType,
		SecretRef:  req.Body.SecretRef,
		TLSVerify:  tlsVerify,
		DataOrigin: utils.Deref(req.Body.DataOrigin),
	}, cid)
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.CreateConnection201JSONResponse(toConnAPI(c)), nil
}

func (h *StrictHandler) GetConnection(ctx context.Context, req api.GetConnectionRequestObject) (api.GetConnectionResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	c, ok := h.svc.GetConnection(req.Id)
	if !ok {
		return nil, utils.HTTPError(http.StatusNotFound, "NOT_FOUND", "connection not found", cid)
	}
	return api.GetConnection200JSONResponse(toConnAPI(c)), nil
}

func (h *StrictHandler) DiscoverConnection(ctx context.Context, req api.DiscoverConnectionRequestObject) (api.DiscoverConnectionResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	claims := utils.ClaimsFromContext(ctx)
	if !utils.HasAnyRole(claims, "admin", "operator") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "admin or operator role required", cid)
	}
	c, err := h.svc.DiscoverConnection(claims, req.Id, cid)
	if errors.Is(err, services.ErrNotFound) {
		return nil, utils.HTTPError(http.StatusNotFound, "NOT_FOUND", err.Error(), cid)
	}
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.DiscoverConnection200JSONResponse(toConnAPI(c)), nil
}

func (h *StrictHandler) RevokeConnection(ctx context.Context, req api.RevokeConnectionRequestObject) (api.RevokeConnectionResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	claims := utils.ClaimsFromContext(ctx)
	if !utils.HasAnyRole(claims, "admin") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "admin role required", cid)
	}
	c, err := h.svc.RevokeConnection(claims, req.Id, cid)
	if errors.Is(err, services.ErrNotFound) {
		return nil, utils.HTTPError(http.StatusNotFound, "NOT_FOUND", err.Error(), cid)
	}
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.RevokeConnection200JSONResponse(toConnAPI(c)), nil
}

func (h *StrictHandler) ListConfigs(ctx context.Context, _ api.ListConfigsRequestObject) (api.ListConfigsResponseObject, error) {
	items := h.svc.ListConfigs()
	out := make(api.ListConfigs200JSONResponse, 0, len(items))
	for _, c := range items {
		out = append(out, api.ConfigItem{
			Key:         c.Key,
			Value:       c.Value,
			Category:    c.Category,
			Description: utils.Ptr(c.Description),
			UpdatedAt:   utils.Ptr(c.UpdatedAt),
			UpdatedBy:   utils.Ptr(c.UpdatedBy),
		})
	}
	return out, nil
}

func (h *StrictHandler) UpsertConfig(ctx context.Context, req api.UpsertConfigRequestObject) (api.UpsertConfigResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	claims := utils.ClaimsFromContext(ctx)
	if !utils.HasAnyRole(claims, "admin") {
		return nil, utils.HTTPError(http.StatusForbidden, "FORBIDDEN", "admin role required", cid)
	}
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	saved, err := h.svc.UpsertConfig(claims, entities.ConfigItem{
		Key:         req.Body.Key,
		Value:       req.Body.Value,
		Category:    req.Body.Category,
		Description: utils.Deref(req.Body.Description),
	}, cid)
	if err != nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", err.Error(), cid)
	}
	return api.UpsertConfig200JSONResponse{
		Key:         saved.Key,
		Value:       saved.Value,
		Category:    saved.Category,
		Description: utils.Ptr(saved.Description),
		UpdatedAt:   utils.Ptr(saved.UpdatedAt),
		UpdatedBy:   utils.Ptr(saved.UpdatedBy),
	}, nil
}

func (h *StrictHandler) ListNotifications(ctx context.Context, _ api.ListNotificationsRequestObject) (api.ListNotificationsResponseObject, error) {
	items := h.svc.ListNotifications()
	out := make(api.ListNotifications200JSONResponse, 0, len(items))
	for _, n := range items {
		out = append(out, api.NotificationRecord{
			Id:            n.ID,
			Severity:      n.Severity,
			Title:         n.Title,
			Message:       n.Message,
			ResourceId:    utils.Ptr(n.ResourceID),
			CorrelationId: utils.Ptr(n.CorrelationID),
			CreatedAt:     n.CreatedAt,
		})
	}
	return out, nil
}

func (h *StrictHandler) CreateNotification(ctx context.Context, req api.CreateNotificationRequestObject) (api.CreateNotificationResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	n, err := h.svc.CreateNotification(req.Body.Severity, req.Body.Title, req.Body.Message, utils.Deref(req.Body.ResourceId), cid)
	if err != nil {
		return nil, utils.HTTPError(http.StatusInternalServerError, "INTERNAL", err.Error(), cid)
	}
	return api.CreateNotification201JSONResponse{
		Id:            n.ID,
		Severity:      n.Severity,
		Title:         n.Title,
		Message:       n.Message,
		ResourceId:    utils.Ptr(n.ResourceID),
		CorrelationId: utils.Ptr(n.CorrelationID),
		CreatedAt:     n.CreatedAt,
	}, nil
}

func (h *StrictHandler) ListAudit(ctx context.Context, req api.ListAuditRequestObject) (api.ListAuditResponseObject, error) {
	items := h.svc.ListAudit(utils.Deref(req.Params.CorrelationId), utils.Deref(req.Params.Limit))
	out := make(api.ListAudit200JSONResponse, 0, len(items))
	for _, a := range items {
		out = append(out, toAuditAPI(a))
	}
	return out, nil
}

func (h *StrictHandler) RecordAudit(ctx context.Context, req api.RecordAuditRequestObject) (api.RecordAuditResponseObject, error) {
	cid := utils.CorrelationIDFromContext(ctx)
	if req.Body == nil {
		return nil, utils.HTTPError(http.StatusBadRequest, "BAD_REQUEST", "request body required", cid)
	}
	if err := h.svc.RecordAudit(
		req.Body.Actor,
		utils.Deref(req.Body.Roles),
		req.Body.Action,
		req.Body.ResourceType,
		req.Body.ResourceId,
		req.Body.Outcome,
		utils.Deref(req.Body.Details),
		cid,
		utils.Deref(req.Body.SourceService),
		utils.Deref(req.Body.DataOrigin),
	); err != nil {
		return nil, utils.HTTPError(http.StatusInternalServerError, "INTERNAL", err.Error(), cid)
	}
	return api.RecordAudit201JSONResponse{
		Id:            uuid.NewString(),
		Actor:         req.Body.Actor,
		Roles:         req.Body.Roles,
		Action:        req.Body.Action,
		ResourceType:  req.Body.ResourceType,
		ResourceId:    req.Body.ResourceId,
		Outcome:       req.Body.Outcome,
		Details:       req.Body.Details,
		CorrelationId: cid,
		SourceService: req.Body.SourceService,
		DataOrigin:    utils.Deref(req.Body.DataOrigin),
		Timestamp:     utils.NowRFC3339(),
	}, nil
}
