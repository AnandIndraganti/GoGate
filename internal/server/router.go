package server

import (
	"fmt"
	"net/url"
	"reverseProxy/internal/configs"
	"reverseProxy/internal/metrics"
	"reverseProxy/internal/middlewares"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func BuildRouter(config *configs.Configuration) (*chi.Mux, error) {
	r := chi.NewRouter()
	r.Use(middlewares.RateLimiterMiddleware)
	r.Get("/metrics",
		promhttp.HandlerFor(metrics.Registry, promhttp.HandlerOpts{}).ServeHTTP)
	r.Get("/ping", ping)
	for _, resource := range config.Resources {
		url, err := url.Parse(resource.Destination_URL)
		if err != nil {
			return nil, fmt.Errorf("invalid destination url %s: %v", resource.Destination_URL, err)
		}
		proxy := NewProxy(url)
		r.Mount(resource.Endpoint, ProxyRequestHandler(proxy, url, resource.Endpoint))
	}
	return r, nil
}
