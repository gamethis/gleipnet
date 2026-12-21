package validatorsvc

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gamethis/gleipnet/internal/config"
	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/validate"
)

func newSvc(t *testing.T, mut func(*config.Validator)) (*Service, *bytes.Buffer) {
	cfg := config.DefaultValidator()
	if mut != nil {
		mut(&cfg)
	}
	var logs bytes.Buffer
	return New(cfg, nil, slog.New(slog.NewJSONHandler(&logs, nil))), &logs
}

func do(t *testing.T, h http.Handler, method, target string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestValidateEndpoint(t *testing.T) {
	s, logs := newSvc(t, nil)
	h := s.Handler()
	estate := testutil.Fixture(t, "configs", "mock-estate.yaml")

	rec := do(t, h, "POST", "/v1/validate", estate)
	var rep validate.Report
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &rep) != nil || !rep.Valid || rep.Warnings != 1 {
		t.Fatalf("valid: %d %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("X-Request-ID") == "" || !strings.Contains(logs.String(), `"path":"/v1/validate"`) {
		t.Fatal("request id / log missing")
	}

	if rec = do(t, h, "POST", "/v1/validate?strict=true", estate); rec.Code != 422 {
		t.Fatalf("strict: %d", rec.Code)
	}
	if rec = do(t, h, "POST", "/v1/validate?region=us-central1&strict=1", estate); rec.Code != 200 {
		t.Fatalf("region-scoped strict: %d %s", rec.Code, rec.Body)
	}
	if rec = do(t, h, "POST", "/v1/validate?strict=perhaps", estate); rec.Code != 400 {
		t.Fatalf("bad strict: %d", rec.Code)
	}
	if rec = do(t, h, "POST", "/v1/validate?format=xml", estate); rec.Code != 400 {
		t.Fatalf("bad format: %d", rec.Code)
	}
	for f, ct := range map[string]string{"yaml": "application/yaml", "table": "text/plain; charset=utf-8", "sarif": "application/json"} {
		if rec = do(t, h, "POST", "/v1/validate?format="+f, estate); rec.Code != 200 || rec.Header().Get("Content-Type") != ct {
			t.Errorf("%s: %d %s", f, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
	if rec = do(t, h, "POST", "/v1/validate", []byte("kind: [")); rec.Code != 422 {
		t.Fatalf("syntax: %d", rec.Code)
	}

	req := httptest.NewRequest("GET", "/metrics", nil)
	req.Header.Set("X-Request-ID", "given-id")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	m := rec.Body.String()
	if rec.Header().Get("X-Request-ID") != "given-id" ||
		!strings.Contains(m, "gleipnet_validator_requests_total 9") ||
		!strings.Contains(m, `{valid="true"} 5`) || !strings.Contains(m, `{valid="false"} 2`) {
		t.Fatalf("metrics:\n%s", m)
	}
}

func TestBodyLimitAndRegionDefault(t *testing.T) {
	s, _ := newSvc(t, func(c *config.Validator) { c.Server.MaxBodyBytes = 10; c.Region = "x" })
	rec := do(t, s.Handler(), "POST", "/v1/validate", testutil.Fixture(t, "configs", "mock-estate.yaml"))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("%d", rec.Code)
	}
	s, _ = newSvc(t, func(c *config.Validator) { c.Region = "us-east4"; c.Strict = true })
	rec = do(t, s.Handler(), "POST", "/v1/validate", testutil.Fixture(t, "configs", "mock-estate.yaml"))
	var rep validate.Report
	_ = json.Unmarshal(rec.Body.Bytes(), &rep)
	if rec.Code != 200 || rep.Region != "us-east4" || !rep.Strict {
		t.Fatalf("config defaults not applied: %d %+v", rec.Code, rep)
	}
}

func TestInfoEndpoints(t *testing.T) {
	s, _ := newSvc(t, nil)
	h := s.Handler()
	for path, want := range map[string]string{
		"/v1/schema": `"$defs"`, "/v1/rules": `"CV5107"`, "/v1/models": `"catalyst-9300-48p"`,
		"/healthz": `"ok"`, "/readyz": `"ready"`, "/version": `"schema_version": "v1"`,
	} {
		rec := do(t, h, "GET", path, nil)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	s.ready.Store(false)
	if rec := do(t, h, "GET", "/readyz", nil); rec.Code != 503 {
		t.Fatal("not ready")
	}
	if rec := do(t, h, "GET", "/v1/validate", nil); rec.Code != 405 {
		t.Fatalf("method: %d", rec.Code)
	}
	bad := New(config.DefaultValidator(), fstest.MapFS{"x.yaml": {Data: []byte("kind: [")}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if rec := do(t, bad.Handler(), "GET", "/v1/models", nil); rec.Code != 500 {
		t.Fatalf("bad catalog: %d", rec.Code)
	}
	if rec := do(t, bad.Handler(), "POST", "/v1/validate", testutil.Fixture(t, "configs", "mock-estate.yaml")); rec.Code != 422 {
		t.Fatalf("bad catalog validate: %d", rec.Code)
	}
}

func TestTLSConfig(t *testing.T) {
	c := testutil.NewCerts(t)
	tc, err := TLSConfig(config.Server{TLSCert: c.ServerCert, TLSKey: c.ServerKey, ClientCA: c.CA})
	if err != nil || tc.ClientAuth != tls.RequireAndVerifyClientCert || tc.MinVersion != tls.VersionTLS12 {
		t.Fatalf("%v %+v", err, tc)
	}
	if _, err := TLSConfig(config.Server{TLSCert: "nope", TLSKey: "nope"}); err == nil {
		t.Fatal("missing cert")
	}
	if _, err := TLSConfig(config.Server{TLSCert: c.ServerCert, TLSKey: c.ServerKey, ClientCA: "nope"}); err == nil {
		t.Fatal("missing CA")
	}
	junk := filepath.Join(t.TempDir(), "junk.pem")
	_ = os.WriteFile(junk, []byte("not pem"), 0o600)
	if _, err := TLSConfig(config.Server{TLSCert: c.ServerCert, TLSKey: c.ServerKey, ClientCA: junk}); err == nil {
		t.Fatal("junk CA")
	}
}

func serve(t *testing.T, cfg config.Validator) (string, context.CancelFunc, chan error, *bytes.Buffer) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	s := New(cfg, nil, slog.New(slog.NewJSONHandler(&logs, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()
	return ln.Addr().String(), cancel, done, &logs
}

func TestServeMutualTLS(t *testing.T) {
	c := testutil.NewCerts(t)
	cfg := config.DefaultValidator()
	cfg.Server.TLSCert, cfg.Server.TLSKey, cfg.Server.ClientCA = c.ServerCert, c.ServerKey, c.CA
	addr, cancel, done, _ := serve(t, cfg)

	client, err := tls.LoadX509KeyPair(c.ClientCert, c.ClientKey)
	if err != nil {
		t.Fatal(err)
	}
	withCert := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: c.Pool, Certificates: []tls.Certificate{client}}}}
	resp, err := withCert.Get("https://" + addr + "/healthz")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("mTLS client: %v", err)
	}
	resp.Body.Close()

	noCert := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: c.Pool}}}
	if resp, err := noCert.Get("https://" + addr + "/healthz"); err == nil {
		resp.Body.Close()
		t.Fatal("client without certificate must be refused")
	}
	untrusting := &http.Client{Timeout: 5 * time.Second}
	if resp, err := untrusting.Get("https://" + addr + "/healthz"); err == nil {
		resp.Body.Close()
		t.Fatal("client must verify the server certificate by default")
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestServeInsecureWarnsAndShutsDown(t *testing.T) {
	cfg := config.DefaultValidator()
	cfg.Server.InsecureHTTP = true
	addr, cancel, done, logs := serve(t, cfg)
	resp, err := http.Get("http://" + addr + "/readyz")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("%v", err)
	}
	resp.Body.Close()
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	out := logs.String()
	if !strings.Contains(out, `"level":"WARN"`) || !strings.Contains(out, "insecure_http") || !strings.Contains(out, "validator stopped") {
		t.Fatal(out)
	}
}

func TestServeErrors(t *testing.T) {
	cfg := config.DefaultValidator()
	cfg.Server.TLSCert = "missing"
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	s := New(cfg, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := s.Serve(context.Background(), ln); err == nil {
		t.Fatal("bad cert must fail")
	}
	ln.Close()
	cfg.Server.InsecureHTTP = true
	ln, _ = net.Listen("tcp", "127.0.0.1:0")
	ln.Close()
	if err := New(cfg, nil, slog.New(slog.NewTextHandler(io.Discard, nil))).Serve(context.Background(), ln); err == nil {
		t.Fatal("closed listener must fail")
	}
}

func TestShutdownTimeout(t *testing.T) {
	cfg := config.DefaultValidator()
	cfg.Server.InsecureHTTP = true
	cfg.Server.ShutdownTimeout = time.Nanosecond
	addr, cancel, done, _ := serve(t, cfg)
	// Hold a connection open mid-request so shutdown cannot finish in time.
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, _ = conn.Write([]byte("POST /v1/validate HTTP/1.1\r\nHost: x\r\nContent-Length: 100\r\n\r\nabc"))
	time.Sleep(100 * time.Millisecond)
	cancel()
	if err := <-done; err == nil || !strings.Contains(err.Error(), "shutdown") {
		t.Fatalf("want shutdown timeout, got %v", err)
	}
}
