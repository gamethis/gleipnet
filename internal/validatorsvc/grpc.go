package validatorsvc

import (
	"context"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"

	"github.com/gamethis/gleipnet/internal/gen/validatorv1"
	"github.com/gamethis/gleipnet/validate"
)

// grpcAPI implements validatorv1.ValidatorServiceServer on top of Service, so
// gRPC, HTTP and the CLI share one validation path (ADR-0002, ADR-0013).
type grpcAPI struct {
	validatorv1.UnimplementedValidatorServiceServer
	s *Service
}

func (g grpcAPI) Validate(ctx context.Context, req *validatorv1.ValidateRequest) (*validatorv1.ValidateResponse, error) {
	g.s.requests.Add(1)
	if int64(len(req.GetDocument())) > g.s.cfg.Server.MaxBodyBytes {
		g.s.tooLarge.Add(1)
		return nil, status.Errorf(codes.ResourceExhausted, "document larger than %d bytes", g.s.cfg.Server.MaxBodyBytes)
	}
	region := req.GetRegion()
	if region == "" {
		region = g.s.cfg.Region
	}
	rep := validate.ValidateBytes(ctx, req.GetDocument(), g.s.options(region, req.GetStrict() || g.s.cfg.Strict)...)
	g.s.count(rep)
	return &validatorv1.ValidateResponse{Report: ReportToProto(rep)}, nil
}

func (g grpcAPI) ListRules(context.Context, *validatorv1.ListRulesRequest) (*validatorv1.ListRulesResponse, error) {
	rules := validate.Rules()
	out := make([]*validatorv1.Rule, len(rules))
	for i, r := range rules {
		out[i] = &validatorv1.Rule{Code: r.Code, Layer: int32(r.Layer), Severity: string(r.Severity), Summary: r.Summary} //nolint:gosec // layer is 1-5
	}
	return &validatorv1.ListRulesResponse{Rules: out}, nil
}

// ServeGRPC runs the gRPC API on ln until ctx is cancelled, then stops
// gracefully within cfg.Server.ShutdownTimeout. TLS settings match Serve.
func (s *Service) ServeGRPC(ctx context.Context, ln net.Listener) error {
	var opts []grpc.ServerOption
	if !s.cfg.Server.InsecureHTTP {
		tc, err := TLSConfig(s.cfg.Server)
		if err != nil {
			return err
		}
		opts = append(opts, grpc.Creds(credentials.NewTLS(tc)))
	} else {
		s.log.Warn("serving gRPC without TLS: insecure_http is set; use only on localhost")
	}
	opts = append(opts, grpc.MaxRecvMsgSize(int(s.cfg.Server.MaxBodyBytes)+4096)) //nolint:gosec // bounded config value
	srv := grpc.NewServer(opts...)
	validatorv1.RegisterValidatorServiceServer(srv, grpcAPI{s: s})
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	s.log.Info("validator gRPC listening", "addr", ln.Addr().String(), "tls", !s.cfg.Server.InsecureHTTP)
	select {
	case err := <-errc:
		return fmt.Errorf("grpc: %w", err)
	case <-ctx.Done():
	}
	stopped := make(chan struct{})
	go func() { srv.GracefulStop(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(s.cfg.Server.ShutdownTimeout):
		srv.Stop()
		<-stopped
	}
	s.log.Info("validator gRPC stopped")
	return nil
}

// ReportToProto converts a validation report to its gRPC form.
func ReportToProto(r *validate.Report) *validatorv1.Report {
	out := &validatorv1.Report{
		Valid: r.Valid, Strict: r.Strict, Region: r.Region,
		SchemaVersion: r.SchemaVersion, ValidatorVersion: r.ValidatorVersion,
		Errors: int32(r.Errors), Warnings: int32(r.Warnings), //nolint:gosec // counts are small
	}
	for _, d := range r.Devices {
		out.Devices = append(out.Devices, &validatorv1.DeviceResult{
			Device: d.Device, Region: d.Region, Platform: d.Platform, Model: d.Model,
			SoftwareVersion: d.SoftwareVersion, ModelProfile: d.ModelProfile,
			ProfileVerified: d.ProfileVerified, InScope: d.InScope, ResolvedSha256: d.ResolvedSHA256,
			Errors: int32(d.Errors), Warnings: int32(d.Warnings), //nolint:gosec // counts are small
		})
	}
	for _, i := range r.Issues {
		out.Issues = append(out.Issues, &validatorv1.Issue{
			Code: i.Code, Severity: string(i.Severity), Device: i.Device, Path: i.Path,
			Line: int32(i.Line), Column: int32(i.Column), Message: i.Message, //nolint:gosec // line numbers fit
		})
	}
	return out
}

// ReportFromProto converts a gRPC report back, for clients and parity tests.
func ReportFromProto(p *validatorv1.Report) *validate.Report {
	r := &validate.Report{
		Valid: p.GetValid(), Strict: p.GetStrict(), Region: p.GetRegion(),
		SchemaVersion: p.GetSchemaVersion(), ValidatorVersion: p.GetValidatorVersion(),
		Errors: int(p.GetErrors()), Warnings: int(p.GetWarnings()),
		Devices: []validate.DeviceResult{}, Issues: []validate.Issue{},
	}
	for _, d := range p.GetDevices() {
		r.Devices = append(r.Devices, validate.DeviceResult{
			Device: d.GetDevice(), Region: d.GetRegion(), Platform: d.GetPlatform(), Model: d.GetModel(),
			SoftwareVersion: d.GetSoftwareVersion(), ModelProfile: d.GetModelProfile(),
			ProfileVerified: d.GetProfileVerified(), InScope: d.GetInScope(), ResolvedSHA256: d.GetResolvedSha256(),
			Errors: int(d.GetErrors()), Warnings: int(d.GetWarnings()),
		})
	}
	for _, i := range p.GetIssues() {
		r.Issues = append(r.Issues, validate.Issue{
			Code: i.GetCode(), Severity: validate.Severity(i.GetSeverity()), Device: i.GetDevice(), Path: i.GetPath(),
			Line: int(i.GetLine()), Column: int(i.GetColumn()), Message: i.GetMessage(),
		})
	}
	return r
}
