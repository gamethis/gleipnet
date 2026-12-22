package validatorsvctest

import (
	"bytes"
	"encoding/json"
	"github.com/gamethis/gleipnet/internal/validatorsvc"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gamethis/gleipnet/internal/config"
	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/validate"
)

func newSvc(t *testing.T, mut func(*config.Validator)) (*validatorsvc.Service, *bytes.Buffer) {
	cfg := config.DefaultValidator()
	if mut != nil {
		mut(&cfg)
	}
	var logs bytes.Buffer
	return validatorsvc.New(cfg, nil, slog.New(slog.NewJSONHandler(&logs, nil))), &logs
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
	if rec := do(t, h, "GET", "/v1/validate", nil); rec.Code != 405 {
		t.Fatalf("method: %d", rec.Code)
	}
	bad := validatorsvc.New(config.DefaultValidator(), fstest.MapFS{"x.yaml": {Data: []byte("kind: [")}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if rec := do(t, bad.Handler(), "GET", "/v1/models", nil); rec.Code != 500 {
		t.Fatalf("bad catalog: %d", rec.Code)
	}
	if rec := do(t, bad.Handler(), "POST", "/v1/validate", testutil.Fixture(t, "configs", "mock-estate.yaml")); rec.Code != 422 {
		t.Fatalf("bad catalog validate: %d", rec.Code)
	}
}
