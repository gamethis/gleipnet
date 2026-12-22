module github.com/gamethis/gleipnet/test/container

go 1.26.0

require github.com/gamethis/gleipnet/plugins/cisco v0.0.0-00010101000000-000000000000 // indirect

require github.com/gamethis/gleipnet/plugins/frr v0.0.0-00010101000000-000000000000 // indirect

require (
	github.com/gamethis/gleipnet v0.0.0-20261222051300-e372f2369bd1
	github.com/gamethis/gleipnet/plugins/defaults v0.0.0-00010101000000-000000000000
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260921155816-b14227669459 // indirect
	google.golang.org/grpc v1.86.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

// In-repo modules build from the code beside them (ADR-0056 section 3).
// The plugin versions are placeholders until a release tags them (#96).
replace (
	github.com/gamethis/gleipnet => ../..
	github.com/gamethis/gleipnet/plugins/cisco => ../../plugins/cisco
	github.com/gamethis/gleipnet/plugins/defaults => ../../plugins/defaults
	github.com/gamethis/gleipnet/plugins/frr => ../../plugins/frr
)
