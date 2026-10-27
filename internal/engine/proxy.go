// Package engine provides the restricted local HTTP proxy used by a run.
package engine

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	mathrand "math/rand"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

const maxConcurrentRequests = 32

func (r *Run) newProxyServer(targetURL *url.URL, addresses []net.IPAddr) *http.Server {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(targetURL)
			// Treat the registered URL as one explicit endpoint; incoming paths
			// do not expand the forwarding scope.
			request.Out.URL.Path = targetURL.Path
			request.Out.URL.RawPath = targetURL.RawPath
			request.Out.URL.RawQuery = targetURL.RawQuery
			request.Out.URL.ForceQuery = targetURL.ForceQuery
			request.Out.Host = targetURL.Host
		},
		Transport: &http.Transport{
			DialContext:           pinnedLoopbackDialer(targetURL.Hostname(), addresses),
			MaxConnsPerHost:       maxConcurrentRequests,
			MaxIdleConnsPerHost:   maxConcurrentRequests,
			ResponseHeaderTimeout: 10 * time.Second,
			TLSHandshakeTimeout:   5 * time.Second,
		},
		ErrorHandler: func(writer http.ResponseWriter, request *http.Request, err error) {
			if r.upstreamErrors.Add(1) <= 3 {
				r.logger.Error("forward request failed", "error", err)
			}
			http.Error(writer, "Chaos Lab could not reach the registered local target", http.StatusBadGateway)
		},
		ModifyResponse: func(response *http.Response) error {
			if r.experiment.Fault.Type == "latency" {
				response.Header.Set("X-ChaosLab-Injected", "latency")
			}
			return nil
		},
	}
	return &http.Server{
		Handler:           r.faultHandler(proxy),
		BaseContext:       func(net.Listener) context.Context { return r.requestsCtx },
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    1 << 20,
		ErrorLog:          slog.NewLogLogger(r.logger.Handler(), slog.LevelError),
	}
}

func (r *Run) faultHandler(proxy *httputil.ReverseProxy) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		proxyPath := "/" + r.state.ProxyToken
		if request.URL.Path != proxyPath && !strings.HasPrefix(request.URL.Path, proxyPath+"/") {
			http.NotFound(writer, request)
			return
		}
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			r.rejected.Add(1)
			writer.Header().Set("X-ChaosLab-Rejected", "method")
			http.Error(writer, "the initial Chaos Lab proxy only forwards GET and HEAD requests", http.StatusMethodNotAllowed)
			return
		}
		if request.ContentLength != 0 || len(request.TransferEncoding) != 0 {
			r.rejected.Add(1)
			writer.Header().Set("X-ChaosLab-Rejected", "request-body")
			http.Error(writer, "the initial Chaos Lab proxy does not forward request bodies", http.StatusBadRequest)
			return
		}
		r.requests.Add(1)
		select {
		case r.requestSlots <- struct{}{}:
			defer func() { <-r.requestSlots }()
		default:
			r.rejected.Add(1)
			writer.Header().Set("X-ChaosLab-Rejected", "concurrency-limit")
			http.Error(writer, "Chaos Lab proxy is at its 32-request safety limit", http.StatusServiceUnavailable)
			return
		}
		if r.experiment.Fault.Type == "error-rate" && mathrand.Float64() < r.experiment.Fault.Probability {
			r.logInjectedFault()
			writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
			writer.Header().Set("X-ChaosLab-Injected", "true")
			http.Error(writer, "injected error by Chaos Lab", http.StatusServiceUnavailable)
			return
		}
		if r.experiment.Fault.Type == "latency" {
			delay, _ := time.ParseDuration(r.experiment.Fault.Delay)
			r.logInjectedFault()
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-timer.C:
			case <-request.Context().Done():
				return
			}
		}
		proxy.ServeHTTP(writer, request)
	})
}

// logInjectedFault records a bounded sample of injected requests; the final
// event always contains the complete count, even during high-volume runs.
func (r *Run) logInjectedFault() {
	count := r.injectedFaults.Add(1)
	if count <= 5 {
		r.logger.Warn("fault injected", "experiment", r.experiment.Name, "fault", r.experiment.Fault.Type, "injection", count)
	}
}

func (r *Run) newControlServer() *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /stop", func(writer http.ResponseWriter, request *http.Request) {
		remoteHost, _, err := net.SplitHostPort(request.RemoteAddr)
		remoteIP := net.ParseIP(remoteHost)
		if err != nil || remoteIP == nil || !remoteIP.IsLoopback() {
			http.Error(writer, "local control requests only", http.StatusForbidden)
			return
		}
		provided := strings.TrimPrefix(request.Header.Get("Authorization"), "Bearer ")
		if subtle.ConstantTimeCompare([]byte(provided), []byte(r.state.Token)) != 1 {
			http.Error(writer, "invalid run-control token", http.StatusUnauthorized)
			return
		}
		writer.WriteHeader(http.StatusAccepted)
		if _, err := writer.Write([]byte("stop requested\n")); err != nil {
			return
		}
		if flusher, ok := writer.(http.Flusher); ok {
			flusher.Flush()
		}
		select {
		case r.stopRequests <- "stopped by chaos experiment stop":
		default:
		}
	})
	return &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 3 * time.Second,
		IdleTimeout:       5 * time.Second,
		ErrorLog:          slog.NewLogLogger(r.logger.Handler(), slog.LevelError),
	}
}

func (r *Run) serve(name string, server *http.Server, listener net.Listener) {
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			r.logger.Error("listener stopped unexpectedly", "listener", name, "error", err)
			select {
			case r.serveErrors <- err:
			default:
			}
		}
	}()
}

func resolveLoopback(ctx context.Context, host string) ([]net.IPAddr, error) {
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("resolve local target %q: %w", host, err)
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("local target %q resolved to no addresses", host)
	}
	for _, address := range addresses {
		if address.IP == nil || !address.IP.IsLoopback() {
			return nil, fmt.Errorf("target host %q resolved outside loopback; Chaos Lab will not forward requests to it", host)
		}
	}
	return addresses, nil
}

func pinnedLoopbackDialer(host string, addresses []net.IPAddr) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		requestedHost, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, fmt.Errorf("parse upstream address: %w", err)
		}
		if !strings.EqualFold(strings.TrimSuffix(requestedHost, "."), strings.TrimSuffix(host, ".")) {
			return nil, fmt.Errorf("refusing unexpected upstream host %q", requestedHost)
		}
		dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
		var lastErr error
		for _, resolved := range addresses {
			if !resolved.IP.IsLoopback() {
				continue
			}
			connection, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(resolved.IP.String(), port))
			if dialErr == nil {
				return connection, nil
			}
			lastErr = dialErr
		}
		if lastErr == nil {
			lastErr = fmt.Errorf("no loopback address is available for %q", host)
		}
		return nil, lastErr
	}
}

func isLoopbackHost(host string) bool {
	if host == "localhost" || strings.HasSuffix(strings.ToLower(host), ".localhost") {
		return true
	}
	ip := net.ParseIP(strings.TrimSuffix(host, "."))
	return ip != nil && ip.IsLoopback()
}
