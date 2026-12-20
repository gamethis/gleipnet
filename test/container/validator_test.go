//go:build container

package container

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gleipnet.local/gleipnet/internal/config"
	"gleipnet.local/gleipnet/internal/validatorsvc"
)

// validConfigs lists every config ADR-0055 section 2 gives a topology.
func validConfigs(t *testing.T) []string {
	t.Helper()
	root := repoRoot()
	var files []string
	for _, pat := range []string{
		filepath.Join(root, "testdata", "configs", "*.yaml"),
		filepath.Join(root, "test", "acceptance", "testdata", "all-fields", "*.yaml"),
		filepath.Join(root, "demo", "*.yaml"),
	} {
		m, err := filepath.Glob(pat)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	if len(files) == 0 {
		t.Fatal("no configs found")
	}
	return files
}

func rel(t *testing.T, f string) string {
	r, err := filepath.Rel(repoRoot(), f)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(r)
}

// post sends a config to the validator container over verified TLS.
func post(t *testing.T, body []byte) (int, []byte) {
	t.Helper()
	resp, err := env.client.Post(env.baseURL+"/v1/validate", "application/yaml", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, b
}

// inProcess runs the same validator service in this process, with the same
// defaults as the container (no model catalog, no region, not strict).
func inProcess(t *testing.T, body []byte) (int, []byte) {
	t.Helper()
	svc := validatorsvc.New(config.DefaultValidator(), nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/validate", bytes.NewReader(body))
	svc.Handler().ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func TestACCCTR001(t *testing.T) {
	for _, f := range validConfigs(t) {
		t.Run(rel(t, f), func(t *testing.T) {
			body, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			gotCode, got := post(t, body)
			wantCode, want := inProcess(t, body)
			if gotCode != wantCode || !bytes.Equal(got, want) {
				t.Fatalf("container %d, in-process %d\n--- container\n%s\n--- in-process\n%s", gotCode, wantCode, got, want)
			}
		})
	}
}

// expectHeader reads "# expect: CODE @ path" from a fixture's first line.
func expectHeader(f string) (code, path string, err error) {
	fh, err := os.Open(f)
	if err != nil {
		return "", "", err
	}
	defer fh.Close()
	line, _ := bufio.NewReader(fh).ReadString('\n')
	rest, ok := strings.CutPrefix(strings.TrimSpace(line), "# expect:")
	if !ok {
		return "", "", errNoExpect
	}
	code, path, _ = strings.Cut(rest, "@")
	return strings.TrimSpace(code), strings.TrimSpace(path), nil
}

func TestACCCTR002(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(repoRoot(), "testdata", "configs", "invalid", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no invalid fixtures: %v", err)
	}
	for _, f := range files {
		t.Run(rel(t, f), func(t *testing.T) {
			code, path, err := expectHeader(f)
			if err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			body, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			status, b := post(t, body)
			var rep struct {
				Valid  bool `json:"valid"`
				Issues []struct {
					Code string `json:"code"`
					Path string `json:"path"`
				} `json:"issues"`
			}
			if err := json.Unmarshal(b, &rep); err != nil {
				t.Fatalf("report is not JSON (%d): %v\n%s", status, err, b)
			}
			if status != http.StatusUnprocessableEntity || rep.Valid {
				t.Fatalf("status %d valid %v, want 422 false", status, rep.Valid)
			}
			for _, i := range rep.Issues {
				if i.Code == code && (path == "" || i.Path == path) {
					return
				}
			}
			t.Fatalf("no %s @ %s in %s", code, path, b)
		})
	}
}

func TestACCCTR003(t *testing.T) {
	resp, err := (&http.Client{Timeout: env.client.Timeout}).Get(env.plainURL + "/healthz")
	if err != nil {
		return // refused or reset: no plain HTTP service
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("plain HTTP to the TLS port got 200")
	}
	// Go's TLS server answers a plain request with 400 and closes.
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("plain HTTP got %d, want a refusal or 400", resp.StatusCode)
	}
}

// TestACCCTR004 runs last in this file, after the other cases have made the
// server log. It scans docker logs for the run's registered secrets and only
// then writes the logs to GLEIP_CONTAINER_OUT for upload (ADR-0055
// Amendment 1, Evidence).
func TestACCCTR004(t *testing.T) {
	logs, err := docker(context.Background(), "logs", env.validator)
	if err != nil {
		t.Fatal(err)
	}
	if logs == "" {
		t.Fatal("validator wrote no logs; the scan would prove nothing")
	}
	for i, s := range env.secrets {
		if len(s) == 0 {
			t.Fatalf("registered secret %d is empty", i)
		}
		if strings.Contains(logs, string(s)) {
			t.Fatalf("registered secret %d found in container logs; logs not written", i)
		}
	}
	if strings.Contains(logs, "PRIVATE KEY") {
		t.Fatal("container logs hold a PEM private key; logs not written")
	}
	if out := os.Getenv("GLEIP_CONTAINER_OUT"); out != "" {
		if err := os.MkdirAll(out, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, env.validator+".log"), []byte(logs), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEngineProbe(t *testing.T) {
	stub := "The command 'docker' could not be found in this WSL 2 distro.\n"
	if engineRunning(stub) {
		t.Fatal("WSL stub output taken for a running engine")
	}
	if !engineRunning("Client:\n Version: 27.0\nServer:\n Server Version: 27.0.3\n") {
		t.Fatal("real docker info not recognised")
	}
}
