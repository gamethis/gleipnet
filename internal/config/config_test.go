package config

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReadFile(t *testing.T) {
	f, err := ReadFile("")
	if err != nil || f.Validator.Server.Listen != ":8443" || f.Validator.Server.ShutdownTimeout != 30*time.Second {
		t.Fatalf("defaults: %+v %v", f, err)
	}
	dir := t.TempDir()
	good := filepath.Join(dir, "good.yaml")
	if err := os.WriteFile(good, []byte("validator:\n  region: us-east4\n  server: {listen: \":9000\", shutdown_timeout: 5s}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err = ReadFile(good)
	if err != nil || f.Validator.Region != "us-east4" || f.Validator.Server.Listen != ":9000" ||
		f.Validator.Server.ShutdownTimeout != 5*time.Second || f.Validator.Server.MaxBodyBytes != 32<<20 {
		t.Fatalf("file values over defaults: %+v %v", f, err)
	}
	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("validator: {regoin: x}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(bad); err == nil || !strings.Contains(err.Error(), "regoin") {
		t.Fatalf("unknown key: %v", err)
	}
	if _, err := ReadFile(filepath.Join(dir, "missing.yaml")); err == nil {
		t.Fatal("missing file")
	}
}

func TestApplyPrecedence(t *testing.T) {
	var region, listen string
	var strict bool
	var timeout time.Duration
	var size int64
	region, listen = "from-file", "from-file"
	fs := flag.NewFlagSet("x", flag.ContinueOnError)
	fs.String("region", "", "")
	fs.String("listen", "", "")
	if err := fs.Parse([]string{"--region", "from-flag"}); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"CISCOCTL_REGION": "from-env", "CISCOCTL_LISTEN": "from-env",
		"CISCOCTL_STRICT": "true", "CISCOCTL_TIMEOUT": "3s", "CISCOCTL_SIZE": "7",
	}
	err := Apply(fs, func(k string) string { return env[k] }, []Binding{
		{Flag: "region", Env: "REGION", Set: String(&region)},
		{Flag: "listen", Env: "LISTEN", Set: String(&listen)},
		{Env: "STRICT", Set: Bool(&strict)},
		{Env: "TIMEOUT", Set: Duration(&timeout)},
		{Env: "SIZE", Set: Int64(&size)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if region != "from-flag" || listen != "from-env" || !strict || timeout != 3*time.Second || size != 7 {
		t.Fatalf("region=%s listen=%s strict=%v timeout=%s size=%d", region, listen, strict, timeout, size)
	}
}

func TestApplyErrors(t *testing.T) {
	var b bool
	var d time.Duration
	var n int64
	fs := flag.NewFlagSet("x", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.String("strict", "", "")
	for name, tc := range map[string]struct {
		env  string
		bind Binding
	}{
		"bool":     {"maybe", Binding{Env: "V", Set: Bool(&b)}},
		"duration": {"soon", Binding{Env: "V", Set: Duration(&d)}},
		"int":      {"many", Binding{Env: "V", Set: Int64(&n)}},
	} {
		err := Apply(fs, func(string) string { return tc.env }, []Binding{tc.bind})
		if err == nil || !strings.Contains(err.Error(), "CISCOCTL_V") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := fs.Parse([]string{"--strict", "maybe"}); err != nil {
		t.Fatal(err)
	}
	err := Apply(fs, func(string) string { return "" }, []Binding{{Flag: "strict", Set: Bool(&b)}})
	if err == nil || !strings.Contains(err.Error(), "--strict") {
		t.Fatalf("flag error: %v", err)
	}
}
