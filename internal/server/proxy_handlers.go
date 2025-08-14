package server

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"reverseProxy/internal/logger"
	"reverseProxy/internal/metrics"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

func NewProxy(target *url.URL) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(target)
	return proxy
}
func ProxyRequestHandler(proxy *httputil.ReverseProxy, url *url.URL, endpoint string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wr := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		logger.L.Infow("request received",
			"path", r.URL.Path,
			"upstream", url.Host,
			"ts", time.Now().UTC(),
		)
		// Update the headers to allow for SSL redirection
		r.URL.Host = url.Host
		r.URL.Scheme = url.Scheme
		r.Header.Set("X-Forwarded-Host", r.Header.Get("Host"))
		r.Host = url.Host
		//trim reverseProxyRoutePrefix
		path := r.URL.Path
		r.URL.Path = strings.TrimPrefix(path, endpoint)
		logger.L.Infof("[ TinyRP ] forward to %s at %s", r.URL, time.Now().UTC())
		start := time.Now()
		proxy.ServeHTTP(wr, r)
		duration := time.Since(start).Seconds()
		logger.L.Infow("request completed",
			"path", r.URL.Path,
			"upstream", url.Host,
			"status", wr.Status(),
			"duration_ms", duration*1000,
		)
		upstream := url.Host
		code := strconv.Itoa(wr.Status())
		metrics.LatencyHist.WithLabelValues(upstream).Observe(duration)
		metrics.ReqCounter.WithLabelValues(upstream, code).Inc()
	}
}
