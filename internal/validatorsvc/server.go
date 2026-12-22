// Package validatorsvc is the validator's HTTP server mode.
package validatorsvc

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/gamethis/gleipnet/internal/config"
	"github.com/gamethis/gleipnet/internal/output"
	"github.com/gamethis/gleipnet/spec"
	"github.com/gamethis/gleipnet/validate"
)

// Service serves validation over HTTP.
type Service struct {
	cfg     config.Validator
	catalog fs.FS
	log     *slog.Logger

	requests atomic.Int64
	valid    atomic.Int64
	invalid  atomic.Int64
	tooLarge atomic.Int64
	ready    atomic.Bool
}

// New returns a Service. catalog may be nil to use the registered plugins' model profiles.
func New(cfg config.Validator, catalog fs.FS, log *slog.Logger) *Service {
	s := &Service{cfg: cfg, catalog: catalog, log: log}
	s.ready.Store(true)
	return s
}

// Handler returns the HTTP routes.
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/validate", s.validate)
	mux.HandleFunc("GET /v1/schema", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/schema+json")
		_, _ = w.Write(spec.JSONSchema())
	})
	mux.HandleFunc("GET /v1/rules", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, validate.Rules())
	})
	mux.HandleFunc("GET /v1/models", s.models)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !s.ready.Load() {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "shutting down"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"validator_version": validate.Version, "schema_version": spec.SchemaVersion})
	})
	mux.HandleFunc("GET /metrics", s.metrics)
	return s.withRequestID(mux)
}

func (s *Service) withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			var b [8]byte
			_, _ = rand.Read(b[:])
			id = hex.EncodeToString(b[:])
		}
		w.Header().Set("X-Request-ID", id)
		start := time.Now()
		next.ServeHTTP(w, r)
		s.log.Info("request", "request_id", id, "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(start).Milliseconds())
	})
}

var contentTypes = map[string]string{
	"json":  "application/json",
	"sarif": "application/json",
	"yaml":  "application/yaml",
	"table": "text/plain; charset=utf-8",
}

func (s *Service) validate(w http.ResponseWriter, r *http.Request) {
	s.requests.Add(1)
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, s.cfg.Server.MaxBodyBytes))
	if err != nil {
		s.tooLarge.Add(1)
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": err.Error()})
		return
	}
	q := r.URL.Query()
	format := q.Get("format")
	if format == "" {
		format = "json"
	}
	if _, ok := contentTypes[format]; !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format must be json, yaml, table or sarif"})
		return
	}
	region := s.cfg.Region
	if v := q.Get("region"); v != "" {
		region = v
	}
	strict := s.cfg.Strict
	if v := q.Get("strict"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "strict must be true or false"})
			return
		}
		strict = b
	}
	rep := validate.ValidateBytes(r.Context(), body, s.options(region, strict)...)
	s.count(rep)
	status := http.StatusOK
	if !rep.Valid {
		status = http.StatusUnprocessableEntity
	}
	w.Header().Set("Content-Type", contentTypes[format])
	w.WriteHeader(status)
	_ = output.Render(w, rep, format)
}

// options builds the validation options shared by HTTP and gRPC.
func (s *Service) options(region string, strict bool) []validate.Option {
	opts := []validate.Option{}
	if region != "" {
		opts = append(opts, validate.WithRegion(region))
	}
	if strict {
		opts = append(opts, validate.WithStrict())
	}
	if s.catalog != nil {
		opts = append(opts, validate.WithModelCatalog(s.catalog))
	}
	return opts
}

func (s *Service) count(rep *validate.Report) {
	if rep.Valid {
		s.valid.Add(1)
	} else {
		s.invalid.Add(1)
	}
}

func (s *Service) models(w http.ResponseWriter, _ *http.Request) {
	cat, err := validate.LoadCatalog(s.catalog)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, cat.Profiles())
}

func (s *Service) metrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# TYPE gleipnet_validator_requests_total counter\ngleipnet_validator_requests_total %d\n", s.requests.Load())
	fmt.Fprintf(w, "# TYPE gleipnet_validator_results_total counter\n")
	fmt.Fprintf(w, "gleipnet_validator_results_total{valid=\"true\"} %d\n", s.valid.Load())
	fmt.Fprintf(w, "gleipnet_validator_results_total{valid=\"false\"} %d\n", s.invalid.Load())
	fmt.Fprintf(w, "# TYPE gleipnet_validator_rejected_total counter\ngleipnet_validator_rejected_total{reason=\"too_large\"} %d\n", s.tooLarge.Load())
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = output.JSON(w, v)
}

// TLSConfig builds the server TLS config from cert, key and optional client CA (mTLS).
func TLSConfig(srv config.Server) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(srv.TLSCert, srv.TLSKey)
	if err != nil {
		return nil, fmt.Errorf("load TLS certificate: %w", err)
	}
	tc := &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}}
	if srv.ClientCA != "" {
		pem, err := os.ReadFile(srv.ClientCA)
		if err != nil {
			return nil, fmt.Errorf("read client CA: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, errors.New("client CA file holds no PEM certificates")
		}
		tc.ClientCAs = pool
		tc.ClientAuth = tls.RequireAndVerifyClientCert
	}
	return tc, nil
}

// Serve runs the server on ln until ctx is cancelled, then shuts down
// gracefully within cfg.Server.ShutdownTimeout.
func (s *Service) Serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		ErrorLog:          slog.NewLogLogger(s.log.Handler(), slog.LevelWarn),
	}
	if !s.cfg.Server.InsecureHTTP {
		tc, err := TLSConfig(s.cfg.Server)
		if err != nil {
			return err
		}
		ln = tls.NewListener(ln, tc)
	} else {
		s.log.Warn("serving plain HTTP: insecure_http is set; use only on localhost or behind a TLS proxy")
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	s.log.Info("validator listening", "addr", ln.Addr().String(), "tls", !s.cfg.Server.InsecureHTTP)
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	s.ready.Store(false)
	sctx, cancel := context.WithTimeout(context.Background(), s.cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	s.log.Info("validator stopped")
	return nil
}
