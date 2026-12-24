package store

// Store reserves the persistence boundary for the stateless API Gateway.
type Store interface {
	Ping() bool
}

type NoopStore struct{}

func NewNoopStore() *NoopStore { return &NoopStore{} }
func (s *NoopStore) Ping() bool { return true }
