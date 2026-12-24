package services

import (
	"context"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/orbital-nexus/gateway/dto"
)

// GatewayService manages downstream reverse proxies and aggregate health probes.
type GatewayService struct {
	cfg     dto.GatewayConfig
	proxies map[string]*httputil.ReverseProxy
	client  *http.Client
}

// NewGatewayService constructs downstream reverse proxies.
func NewGatewayService(cfg dto.GatewayConfig) (*GatewayService, error) {
	targets := map[string]string{
		"platform-core":  cfg.PlatformCoreURL,
		"network-domain": cfg.NetworkDomainURL,
		"intelligence":   cfg.IntelligenceURL,
		"operations":     cfg.OperationsURL,
	}
	proxies := map[string]*httputil.ReverseProxy{}
	for name, raw := range targets {
		u, err := url.Parse(raw)
		if err != nil {
			return nil, err
		}
		rp := httputil.NewSingleHostReverseProxy(u)
		rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":{"code":"BAD_GATEWAY","message":"downstream service unavailable"}}`))
		}
		proxies[name] = rp
	}
	return &GatewayService{
		cfg:     cfg,
		proxies: proxies,
		client:  &http.Client{Timeout: 2 * time.Second},
	}, nil
}

// ProxyForPath resolves the target reverse proxy for a /api/v1/* path.
func (s *GatewayService) ProxyForPath(path string) *httputil.ReverseProxy {
	switch {
	case strings.HasPrefix(path, "/api/v1/auth"),
		strings.HasPrefix(path, "/api/v1/users"),
		strings.HasPrefix(path, "/api/v1/connections"),
		strings.HasPrefix(path, "/api/v1/config"),
		strings.HasPrefix(path, "/api/v1/notifications"),
		strings.HasPrefix(path, "/api/v1/audit"):
		return s.proxies["platform-core"]
	case strings.HasPrefix(path, "/api/v1/inventory"),
		strings.HasPrefix(path, "/api/v1/topology"),
		strings.HasPrefix(path, "/api/v1/telemetry"),
		strings.HasPrefix(path, "/api/v1/kpis"),
		strings.HasPrefix(path, "/api/v1/alarms"),
		strings.HasPrefix(path, "/api/v1/incidents"),
		strings.HasPrefix(path, "/api/v1/health-sla"):
		return s.proxies["network-domain"]
	case strings.HasPrefix(path, "/api/v1/features"),
		strings.HasPrefix(path, "/api/v1/anomalies"),
		strings.HasPrefix(path, "/api/v1/predictions"),
		strings.HasPrefix(path, "/api/v1/models"),
		strings.HasPrefix(path, "/api/v1/rca"),
		strings.HasPrefix(path, "/api/v1/knowledge-graph"),
		strings.HasPrefix(path, "/api/v1/digital-twin"),
		strings.HasPrefix(path, "/api/v1/hacr"),
		strings.HasPrefix(path, "/api/v1/policies"),
		strings.HasPrefix(path, "/api/v1/intents"):
		return s.proxies["intelligence"]
	case strings.HasPrefix(path, "/api/v1/approvals"),
		strings.HasPrefix(path, "/api/v1/actions"),
		strings.HasPrefix(path, "/api/v1/verifications"),
		strings.HasPrefix(path, "/api/v1/copilot"),
		strings.HasPrefix(path, "/api/v1/reports"),
		strings.HasPrefix(path, "/api/v1/controllers"):
		return s.proxies["operations"]
	default:
		return nil
	}
}

// AggregateHealth probes each downstream module's /healthz endpoint.
func (s *GatewayService) AggregateHealth(ctx context.Context) (overall string, results map[string]string) {
	targets := map[string]string{
		"platform-core":  s.cfg.PlatformCoreURL + "/healthz",
		"network-domain": s.cfg.NetworkDomainURL + "/healthz",
		"intelligence":   s.cfg.IntelligenceURL + "/healthz",
		"operations":     s.cfg.OperationsURL + "/healthz",
	}
	results = make(map[string]string, len(targets))
	overall = "ok"
	for name, endpoint := range targets {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			results[name] = "down"
			overall = "degraded"
			continue
		}
		resp, err := s.client.Do(req)
		if err != nil {
			results[name] = "down"
			overall = "degraded"
			continue
		}
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			results[name] = "ok"
		} else {
			results[name] = "degraded"
			overall = "degraded"
		}
	}
	return overall, results
}
