package entities

// DownstreamStatus tracks live probe status for each backend module.
type DownstreamStatus struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Status string `json:"status"`
}
