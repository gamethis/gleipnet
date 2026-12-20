// Package config resolves settings with one precedence for every ciscoctl
// mode: command-line flags, then CISCOCTL_* environment variables, then the
// --config file, then built-in defaults.
package config

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// EnvPrefix is the prefix of every environment variable ciscoctl reads.
const EnvPrefix = "CISCOCTL_"

// Server holds settings shared by every server mode.
type Server struct {
	Listen          string        `yaml:"listen"`
	GRPCListen      string        `yaml:"grpc_listen"`
	TLSCert         string        `yaml:"tls_cert"`
	TLSKey          string        `yaml:"tls_key"`
	ClientCA        string        `yaml:"client_ca"`
	InsecureHTTP    bool          `yaml:"insecure_http"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
	MaxBodyBytes    int64         `yaml:"max_body_bytes"`
}

// Validator holds validator settings.
type Validator struct {
	Server       Server `yaml:"server"`
	Region       string `yaml:"region"`
	Strict       bool   `yaml:"strict"`
	ModelCatalog string `yaml:"model_catalog"`
}

// File is the layout of a --config file.
type File struct {
	Validator Validator `yaml:"validator"`
}

// DefaultValidator returns the built-in defaults.
func DefaultValidator() Validator {
	return Validator{Server: Server{
		Listen:          ":8443",
		ShutdownTimeout: 30 * time.Second,
		MaxBodyBytes:    32 << 20,
	}}
}

// ReadFile parses a config file strictly (unknown keys are errors).
func ReadFile(path string) (File, error) {
	f := File{Validator: DefaultValidator()}
	if path == "" {
		return f, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return f, fmt.Errorf("config file: %w", err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return f, fmt.Errorf("config file %s: %w", path, err)
	}
	return f, nil
}

// Binding ties a flag name to a setting.
type Binding struct {
	Flag string // flag name, e.g. "listen"
	Env  string // env name without prefix, e.g. "VALIDATOR_LISTEN"
	Set  func(string) error
}

// Apply sets each binding from the environment, then from flags that were
// explicitly given on the command line (so flags win over env, and env wins
// over the file values already in place).
func Apply(fs *flag.FlagSet, getenv func(string) string, bindings []Binding) error {
	for _, b := range bindings {
		if v := getenv(EnvPrefix + b.Env); v != "" {
			if err := b.Set(v); err != nil {
				return fmt.Errorf("%s%s: %w", EnvPrefix, b.Env, err)
			}
		}
	}
	set := map[string]string{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = f.Value.String() })
	for _, b := range bindings {
		if v, ok := set[b.Flag]; ok {
			if err := b.Set(v); err != nil {
				return fmt.Errorf("--%s: %w", b.Flag, err)
			}
		}
	}
	return nil
}

// String returns a setter for a string.
func String(p *string) func(string) error {
	return func(v string) error { *p = v; return nil }
}

// Bool returns a setter for a bool.
func Bool(p *bool) func(string) error {
	return func(v string) error {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return fmt.Errorf("not a boolean: %q", v)
		}
		*p = b
		return nil
	}
}

// Duration returns a setter for a duration.
func Duration(p *time.Duration) func(string) error {
	return func(v string) error {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("not a duration: %q", v)
		}
		*p = d
		return nil
	}
}

// Int64 returns a setter for an int64.
func Int64(p *int64) func(string) error {
	return func(v string) error {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fmt.Errorf("not an integer: %q", v)
		}
		*p = n
		return nil
	}
}
