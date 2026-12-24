package entities

type ModelRecord struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Domain      string `json:"domain"`
	Status      string `json:"status"`
	DriftStatus string `json:"drift_status"`
	Notes       string `json:"notes"`
	DataOrigin  string `json:"data_origin"`
}

type PolicyRule struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Effect          string  `json:"effect"`
	Domain          string  `json:"domain"`
	MaxPRBDeltaPct  float64 `json:"max_prb_delta_pct"`
	RequireApproval bool    `json:"require_approval"`
	Enabled         bool    `json:"enabled"`
	Description     string  `json:"description"`
}

type IntentRecord struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	TargetElementID string  `json:"target_element_id"`
	Objective       string  `json:"objective"`
	ThresholdMetric string  `json:"threshold_metric"`
	ThresholdValue  float64 `json:"threshold_value"`
	Status          string  `json:"status"`
	CreatedAt       string  `json:"created_at"`
}

type RCACause struct {
	Rank                  int      `json:"rank"`
	Cause                 string   `json:"cause"`
	Classification        string   `json:"classification"`
	Confidence            float64  `json:"confidence"`
	SupportingEvidence    []string `json:"supporting_evidence"`
	ContradictoryEvidence []string `json:"contradictory_evidence"`
}

type RCAReport struct {
	ID                 string     `json:"id"`
	ElementID          string     `json:"element_id"`
	Status             string     `json:"status"`
	ProbableCauses     []RCACause `json:"probable_causes"`
	MissingInformation []string   `json:"missing_information"`
	AffectedServices   []string   `json:"affected_services"`
	ModelVersion       string     `json:"model_version"`
	DataOrigin         string     `json:"data_origin"`
	EvaluatedAt        string     `json:"evaluated_at"`
}

type HACRCandidate struct {
	Rank            int     `json:"rank"`
	ActionType      string  `json:"action_type"`
	ControllerID    string  `json:"controller_id"`
	Score           float64 `json:"score"`
	RiskLevel       string  `json:"risk_level"`
	ExpectedBenefit string  `json:"expected_benefit"`
	HorizonMinutes  int     `json:"horizon_minutes"`
	PRBDeltaPct     float64 `json:"prb_delta_pct"`
	Feasible        bool    `json:"feasible"`
	Explanation     string  `json:"explanation"`
}
