package entities

type ControllerInfo struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	InterfaceType  string   `json:"interface_type"`
	Version        string   `json:"version"`
	SupportedModes []string `json:"supported_modes"`
	DataOrigin     string   `json:"data_origin"`
}

type ApprovalRecord struct {
	ID              string  `json:"id"`
	ElementID       string  `json:"element_id"`
	IncidentID      string  `json:"incident_id"`
	ActionType      string  `json:"action_type"`
	ControllerID    string  `json:"controller_id"`
	PRBDeltaPct     float64 `json:"prb_delta_pct"`
	Rationale       string  `json:"rationale"`
	Status          string  `json:"status"`
	RequestedBy     string  `json:"requested_by"`
	DecidedBy       string  `json:"decided_by"`
	DecisionComment string  `json:"decision_comment"`
	PolicyAllowed   bool    `json:"policy_allowed"`
	PolicyReason    string  `json:"policy_reason"`
	ActionID        string  `json:"action_id"`
	ExpiresAt       string  `json:"expires_at"`
	DataOrigin      string  `json:"data_origin"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type ActionRecord struct {
	ID                  string `json:"id"`
	ApprovalID          string `json:"approval_id"`
	IncidentID          string `json:"incident_id"`
	ElementID           string `json:"element_id"`
	ActionType          string `json:"action_type"`
	ControllerID        string `json:"controller_id"`
	Status              string `json:"status"`
	DryRun              bool   `json:"dry_run"`
	IdempotencyKey      string `json:"idempotency_key"`
	ControllerResponse  string `json:"controller_response"`
	VerificationOutcome string `json:"verification_outcome"`
	DataOrigin          string `json:"data_origin"`
	CreatedAt           string `json:"created_at"`
	UpdatedAt           string `json:"updated_at"`
}

type VerificationRecord struct {
	ID         string             `json:"id"`
	ActionID   string             `json:"action_id"`
	ElementID  string             `json:"element_id"`
	Outcome    string             `json:"outcome"`
	PostKPIs   map[string]float64 `json:"post_kpis"`
	Notes      string             `json:"notes"`
	DataOrigin string             `json:"data_origin"`
	VerifiedAt string             `json:"verified_at"`
}
