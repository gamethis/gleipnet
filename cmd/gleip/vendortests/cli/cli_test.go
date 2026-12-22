package clitest

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gamethis/gleipnet/internal/cli"
	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/validate"
)

type result struct {
	code           int
	stdout, stderr string
}

func run(t *testing.T, env map[string]string, stdin string, args ...string) result {
	t.Helper()
	var out, errb bytes.Buffer
	e := cli.Env{
		Getenv: func(k string) string { return env[k] },
		Stdin:  strings.NewReader(stdin),
		Stdout: &out, Stderr: &errb,
		Listen: net.Listen,
	}
	code := cli.Run(context.Background(), args, e)
	return result{code, out.String(), errb.String()}
}

func fixturePath(t *testing.T, parts ...string) string {
	return filepath.Join(append([]string{testutil.RepoRoot(t), "testdata", "configs"}, parts...)...)
}

func TestValidateExitCodes(t *testing.T) {
	estate := fixturePath(t, "mock-estate.yaml")
	cases := []struct {
		name string
		args []string
		env  map[string]string
		code int
		want string
	}{
		{"valid", []string{"validate", "-f", estate}, nil, cli.ExitOK, "VALID: 5 device(s), 0 error(s), 1 warning(s)"},
		{"strict flag", []string{"validate", "-f", estate, "--strict"}, nil, cli.ExitPartial, "INVALID"},
		{"strict env", []string{"validate", "-f", estate}, map[string]string{"GLEIP_VALIDATOR_STRICT": "true"}, cli.ExitPartial, "INVALID"},
		{"flag beats env", []string{"validate", "-f", estate, "--strict=false"}, map[string]string{"GLEIP_VALIDATOR_STRICT": "true"}, cli.ExitOK, "VALID"},
		{"region", []string{"validate", "-f", estate, "--region", "us-east4", "--strict"}, nil, cli.ExitOK, "(other region)"},
		{"invalid", []string{"validate", "-f", fixturePath(t, "invalid", "vlan-4095.yaml")}, nil, cli.ExitPartial, "CV2002"},
		{"json", []string{"validate", "-f", estate, "--output", "json"}, nil, cli.ExitOK, `"valid": true`},
		{"missing -f", []string{"validate"}, nil, cli.ExitUsage, ""},
		{"no file", []string{"validate", "-f", "nope.yaml"}, nil, cli.ExitUsage, ""},
		{"bad flag", []string{"validate", "--bogus"}, nil, cli.ExitUsage, ""},
		{"help", []string{"validate", "-h"}, nil, cli.ExitUsage, ""},
		{"bad output", []string{"validate", "-f", estate, "--output", "xml"}, nil, cli.ExitUsage, ""},
		{"bad config", []string{"validate", "-f", estate, "--config", "nope.yaml"}, nil, cli.ExitUsage, ""},
		{"bad env", []string{"validate", "-f", estate}, map[string]string{"GLEIP_VALIDATOR_STRICT": "maybe"}, cli.ExitUsage, ""},
		{"bad catalog", []string{"validate", "-f", estate, "--model-catalog", t.TempDir() + "/nope"}, nil, cli.ExitUsage, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := run(t, tc.env, "", tc.args...)
			if r.code != tc.code || !strings.Contains(r.stdout, tc.want) {
				t.Fatalf("exit %d (want %d)\nstdout:\n%s\nstderr:\n%s", r.code, tc.code, r.stdout, r.stderr)
			}
		})
	}
}

func TestValidateStdinAndSyntax(t *testing.T) {
	r := run(t, nil, "kind: [\n", "validate", "-f", "-")
	if r.code != cli.ExitUsage || !strings.Contains(r.stdout, "CV1001") {
		t.Fatalf("%+v", r)
	}
	r = run(t, nil, string(testutil.Fixture(t, "configs", "mock-estate.yaml")), "validate", "-f", "-")
	if r.code != cli.ExitOK {
		t.Fatalf("%+v", r)
	}
}

func TestValidateResultsFileAndCatalog(t *testing.T) {
	dir := t.TempDir()
	results := filepath.Join(dir, "results.json")
	catalog := filepath.Join(dir, "models")
	if err := os.MkdirAll(catalog, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(catalog, "x.yaml"), []byte("kind: ModelProfile\nname: x\nmodels: [OTHER]\nplatform: ios\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgFile := filepath.Join(dir, "cfg.yaml")
	if err := os.WriteFile(cfgFile, []byte("validator: {model_catalog: "+filepath.ToSlash(catalog)+"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := run(t, nil, "", "validate", "-f", fixturePath(t, "mock-estate.yaml"), "--config", cfgFile, "--results-file", results, "--output", "yaml")
	if r.code != cli.ExitOK || !strings.Contains(r.stdout, "CV5107") {
		t.Fatalf("custom catalog not used: %+v", r)
	}
	var rep validate.Report
	b, _ := os.ReadFile(results)
	if err := json.Unmarshal(b, &rep); err != nil || len(rep.Devices) != 5 {
		t.Fatalf("results file: %v", err)
	}
	r = run(t, nil, "", "validate", "-f", fixturePath(t, "mock-estate.yaml"), "--results-file", filepath.Join(dir, "no", "such", "dir.json"))
	if r.code != cli.ExitUsage {
		t.Fatalf("unwritable results: %+v", r)
	}
}
