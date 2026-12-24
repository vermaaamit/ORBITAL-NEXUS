package entities

type NetworkElement struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ElementType string `json:"element_type"`
	Domain      string `json:"domain"`
	Vendor      string `json:"vendor"`
	Model       string `json:"model"`
	SWVersion   string `json:"sw_version"`
	SiteID      string `json:"site_id"`
	Status      string `json:"status"`
	SourceID    string `json:"source_id"`
	DataOrigin  string `json:"data_origin"`
	UpdatedAt   string `json:"updated_at"`
}

type TopologyEdge struct {
	ID           string  `json:"id"`
	SourceID     string  `json:"source_id"`
	TargetID     string  `json:"target_id"`
	Relationship string  `json:"relationship"`
	Provenance   string  `json:"provenance"`
	Confidence   float64 `json:"confidence"`
	ConflictFlag bool    `json:"conflict_flag"`
	Version      int     `json:"version"`
	DataOrigin   string  `json:"data_origin"`
	UpdatedAt    string  `json:"updated_at"`
}

type KPISample struct {
	ID         string  `json:"id"`
	ElementID  string  `json:"element_id"`
	MetricName string  `json:"metric_name"`
	Value      float64 `json:"value"`
	Unit       string  `json:"unit"`
	Quality    string  `json:"quality"`
	SourceID   string  `json:"source_id"`
	Timestamp  string  `json:"timestamp"`
	DataOrigin string  `json:"data_origin"`
}

type AlarmRecord struct {
	ID                   string `json:"id"`
	ElementID            string `json:"element_id"`
	Severity             string `json:"severity"`
	Code                 string `json:"code"`
	Summary              string `json:"summary"`
	Status               string `json:"status"`
	OccurrenceCount      int    `json:"occurrence_count"`
	CorrelatedIncidentID string `json:"correlated_incident_id"`
	DataOrigin           string `json:"data_origin"`
	FirstSeenAt          string `json:"first_seen_at"`
	LastSeenAt           string `json:"last_seen_at"`
}

type IncidentRecord struct {
	ID         string   `json:"id"`
	ElementID  string   `json:"element_id"`
	Severity   string   `json:"severity"`
	Status     string   `json:"status"`
	Summary    string   `json:"summary"`
	Evidence   []string `json:"evidence"`
	AlarmIDs   []string `json:"alarm_ids"`
	DataOrigin string   `json:"data_origin"`
	CreatedAt  string   `json:"created_at"`
	UpdatedAt  string   `json:"updated_at"`
}

type HealthSnapshot struct {
	ElementID     string             `json:"element_id"`
	HealthScore   float64            `json:"health_score"`
	SLAStatus     string             `json:"sla_status"`
	ActiveAlarms  int                `json:"active_alarms"`
	KeyIndicators map[string]float64 `json:"key_indicators"`
	DataOrigin    string             `json:"data_origin"`
	EvaluatedAt   string             `json:"evaluated_at"`
}
