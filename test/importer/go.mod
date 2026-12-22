module example.com/importer

go 1.26.0

require (
	github.com/gamethis/gleipnet v0.0.0
	github.com/gamethis/gleipnet/plugins/defaults v0.0.0-00010101000000-000000000000
)

require github.com/gamethis/gleipnet/plugins/cisco v0.0.0-00010101000000-000000000000 // indirect

require github.com/gamethis/gleipnet/plugins/frr v0.0.0-00010101000000-000000000000 // indirect

require gopkg.in/yaml.v3 v3.0.1 // indirect

// In-repo modules build from the code beside them (ADR-0056 section 3).
// The plugin versions are placeholders until a release tags them (#96).
replace (
	github.com/gamethis/gleipnet => ../..
	github.com/gamethis/gleipnet/plugins/cisco => ../../plugins/cisco
	github.com/gamethis/gleipnet/plugins/defaults => ../../plugins/defaults
	github.com/gamethis/gleipnet/plugins/frr => ../../plugins/frr
)
