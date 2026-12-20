// Package cli implements the ciscoctl command line: one-shot commands and
// server modes, sharing the same service code.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"strings"

	"ciscoctl.local/ciscoctl/internal/config"
	"ciscoctl.local/ciscoctl/internal/output"
	"ciscoctl.local/ciscoctl/internal/validatorsvc"
	"ciscoctl.local/ciscoctl/spec"
	"ciscoctl.local/ciscoctl/validate"
)

// Exit codes shared by every command.
const (
	ExitOK           = 0 // success, valid, or no change
	ExitPartial      = 1 // some devices failed / config invalid
	ExitTotal        = 2 // every device failed
	ExitUsage        = 3 // bad flags, unreadable or unparseable input
	ExitPrecondition = 4 // precondition failed (drift, missing baseline, unreachable source)
	ExitInternal     = 5 // internal error
)

// Env is everything Run needs from the process, so tests can replace it.
type Env struct {
	Getenv func(string) string
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	// Listen opens the server socket (net.Listen in production).
	Listen func(network, addr string) (net.Listener, error)
}

// OSEnv returns the real process environment.
func OSEnv() Env {
	return Env{Getenv: os.Getenv, Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr, Listen: net.Listen}
}

const usage = `ciscoctl - Cisco configuration layer

Usage:
  ciscoctl validate -f FILE [--region R] [--strict] [--output table|json|yaml|sarif]
  ciscoctl validator serve [--listen ADDR] [--tls-cert F --tls-key F] [--client-ca F]
  ciscoctl schema
  ciscoctl rules [--output table|json]
  ciscoctl version

Common flags: --config FILE (settings file), env CISCOCTL_* overrides the file,
flags override env.

Exit codes: 0 ok, 1 invalid/partial, 2 total failure, 3 usage or parse error,
4 precondition failed, 5 internal error.
`

// Run executes one command and returns its exit code.
func Run(ctx context.Context, args []string, env Env) int {
	if len(args) == 0 {
		fmt.Fprint(env.Stderr, usage)
		return ExitUsage
	}
	switch args[0] {
	case "validate":
		return runValidate(ctx, args[1:], env)
	case "validator":
		if len(args) < 2 || args[1] != "serve" {
			fmt.Fprintln(env.Stderr, "usage: ciscoctl validator serve [flags]")
			return ExitUsage
		}
		return runValidatorServe(ctx, args[2:], env)
	case "schema":
		_, _ = env.Stdout.Write(spec.JSONSchema())
		fmt.Fprintln(env.Stdout)
		return ExitOK
	case "rules":
		return runRules(args[1:], env)
	case "version":
		fmt.Fprintf(env.Stdout, "ciscoctl validator %s schema %s\n", validate.Version, spec.SchemaVersion)
		return ExitOK
	case "help", "-h", "--help":
		fmt.Fprint(env.Stdout, usage)
		return ExitOK
	default:
		fmt.Fprintf(env.Stderr, "unknown command %q\n\n%s", args[0], usage)
		return ExitUsage
	}
}

func newFlagSet(name string, env Env) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	return fs
}

// validatorSettings parses the flags shared by validate and validator serve
// and resolves them against env and the config file.
type validatorFlags struct {
	fs         *flag.FlagSet
	configPath *string
	bindings   []config.Binding
	cfg        config.Validator
	// flag holders (flag values are copied into cfg by config.Apply)
	region, catalog, listen, grpcListen, cert, key, ca string
	strict, insecure                                   bool
}

func newValidatorFlags(name string, env Env, server bool) *validatorFlags {
	v := &validatorFlags{fs: newFlagSet(name, env)}
	v.configPath = v.fs.String("config", "", "settings file (YAML)")
	v.fs.StringVar(&v.region, "region", "", "only apply per-device rules to devices in this region")
	v.fs.BoolVar(&v.strict, "strict", false, "treat warnings as failures")
	v.fs.StringVar(&v.catalog, "model-catalog", "", "directory of model profile YAML files (default: built-in)")
	if server {
		v.fs.StringVar(&v.listen, "listen", "", "listen address (default :8443)")
		v.fs.StringVar(&v.grpcListen, "grpc-listen", "", "gRPC listen address; empty disables the gRPC API")
		v.fs.StringVar(&v.cert, "tls-cert", "", "TLS certificate file")
		v.fs.StringVar(&v.key, "tls-key", "", "TLS key file")
		v.fs.StringVar(&v.ca, "client-ca", "", "client CA file; enables mutual TLS")
		v.fs.BoolVar(&v.insecure, "insecure-http", false, "serve plain HTTP (local development only)")
	}
	return v
}

func (v *validatorFlags) resolve(args []string, env Env) error {
	if err := v.fs.Parse(args); err != nil {
		return err
	}
	file, err := config.ReadFile(*v.configPath)
	if err != nil {
		return err
	}
	v.cfg = file.Validator
	c := &v.cfg
	v.bindings = []config.Binding{
		{Flag: "region", Env: "VALIDATOR_REGION", Set: config.String(&c.Region)},
		{Flag: "strict", Env: "VALIDATOR_STRICT", Set: config.Bool(&c.Strict)},
		{Flag: "model-catalog", Env: "VALIDATOR_MODEL_CATALOG", Set: config.String(&c.ModelCatalog)},
		{Flag: "listen", Env: "VALIDATOR_LISTEN", Set: config.String(&c.Server.Listen)},
		{Flag: "grpc-listen", Env: "VALIDATOR_GRPC_LISTEN", Set: config.String(&c.Server.GRPCListen)},
		{Flag: "tls-cert", Env: "VALIDATOR_TLS_CERT", Set: config.String(&c.Server.TLSCert)},
		{Flag: "tls-key", Env: "VALIDATOR_TLS_KEY", Set: config.String(&c.Server.TLSKey)},
		{Flag: "client-ca", Env: "VALIDATOR_CLIENT_CA", Set: config.String(&c.Server.ClientCA)},
		{Flag: "insecure-http", Env: "VALIDATOR_INSECURE_HTTP", Set: config.Bool(&c.Server.InsecureHTTP)},
		{Env: "VALIDATOR_SHUTDOWN_TIMEOUT", Set: config.Duration(&c.Server.ShutdownTimeout)},
		{Env: "VALIDATOR_MAX_BODY_BYTES", Set: config.Int64(&c.Server.MaxBodyBytes)},
	}
	return config.Apply(v.fs, env.Getenv, v.bindings)
}

func (v *validatorFlags) catalogFS() (fs.FS, error) {
	if v.cfg.ModelCatalog == "" {
		return nil, nil
	}
	fsys := os.DirFS(v.cfg.ModelCatalog)
	if _, err := validate.LoadCatalog(fsys); err != nil {
		return nil, fmt.Errorf("model catalog: %w", err)
	}
	return fsys, nil
}

func (v *validatorFlags) options(catalog fs.FS) []validate.Option {
	var opts []validate.Option
	if v.cfg.Region != "" {
		opts = append(opts, validate.WithRegion(v.cfg.Region))
	}
	if v.cfg.Strict {
		opts = append(opts, validate.WithStrict())
	}
	if catalog != nil {
		opts = append(opts, validate.WithModelCatalog(catalog))
	}
	return opts
}

func runValidate(ctx context.Context, args []string, env Env) int {
	v := newValidatorFlags("validate", env, false)
	file := v.fs.String("f", "", "config file to validate (- for stdin)")
	format := v.fs.String("output", "table", "output format: table, json, yaml, sarif")
	resultsFile := v.fs.String("results-file", "", "also write the JSON report to this file")
	if err := v.resolve(args, env); err != nil {
		return usageErr(env, err)
	}
	if *file == "" {
		return usageErr(env, errors.New("-f FILE is required"))
	}
	catalog, err := v.catalogFS()
	if err != nil {
		return usageErr(env, err)
	}
	var b []byte
	if *file == "-" {
		b, err = io.ReadAll(io.LimitReader(env.Stdin, spec.MaxDocumentBytes+1))
	} else {
		b, err = os.ReadFile(*file)
	}
	if err != nil {
		return usageErr(env, err)
	}
	rep := validate.ValidateBytes(ctx, b, v.options(catalog)...)
	if err := output.Render(env.Stdout, rep, *format); err != nil {
		return usageErr(env, err)
	}
	if *resultsFile != "" {
		f, err := os.Create(*resultsFile)
		if err != nil {
			return usageErr(env, err)
		}
		werr := output.JSON(f, rep)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			fmt.Fprintln(env.Stderr, "write results:", werr)
			return ExitInternal
		}
	}
	switch {
	case rep.Valid:
		return ExitOK
	case rep.HasCode(spec.CodeSyntax):
		return ExitUsage
	default:
		return ExitPartial
	}
}

func runValidatorServe(ctx context.Context, args []string, env Env) int {
	v := newValidatorFlags("validator serve", env, true)
	if err := v.resolve(args, env); err != nil {
		return usageErr(env, err)
	}
	catalog, err := v.catalogFS()
	if err != nil {
		return usageErr(env, err)
	}
	srv := v.cfg.Server
	if !srv.InsecureHTTP && (srv.TLSCert == "" || srv.TLSKey == "") {
		return usageErr(env, errors.New("TLS is on by default: give --tls-cert and --tls-key, or --insecure-http for local development"))
	}
	log := slog.New(slog.NewJSONHandler(env.Stderr, nil))
	ln, err := env.Listen("tcp", srv.Listen)
	if err != nil {
		fmt.Fprintln(env.Stderr, "listen:", err)
		return ExitPrecondition
	}
	svc := validatorsvc.New(v.cfg, catalog, log)
	var gln net.Listener
	if srv.GRPCListen != "" {
		if gln, err = env.Listen("tcp", srv.GRPCListen); err != nil {
			_ = ln.Close()
			fmt.Fprintln(env.Stderr, "listen grpc:", err)
			return ExitPrecondition
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errc := make(chan error, 2)
	n := 1
	go func() { errc <- svc.Serve(ctx, ln) }()
	if gln != nil {
		n++
		go func() { errc <- svc.ServeGRPC(ctx, gln) }()
	}
	code := ExitOK
	for range n {
		if err := <-errc; err != nil {
			fmt.Fprintln(env.Stderr, "server:", err)
			code = ExitInternal
		}
		cancel() // one server stopping stops the other
	}
	return code
}

func runRules(args []string, env Env) int {
	fs := newFlagSet("rules", env)
	format := fs.String("output", "table", "output format: table or json")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	rules := validate.Rules()
	switch *format {
	case "json":
		_ = output.JSON(env.Stdout, rules)
	case "table":
		for _, r := range rules {
			fmt.Fprintf(env.Stdout, "%s  L%d  %-7s  %s\n", r.Code, r.Layer, r.Severity, r.Summary)
		}
	default:
		return usageErr(env, fmt.Errorf("unknown output format %q", *format))
	}
	return ExitOK
}

func usageErr(env Env, err error) int {
	if !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(env.Stderr, "error:", strings.TrimSpace(err.Error()))
	}
	return ExitUsage
}
