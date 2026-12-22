module github.com/gamethis/gleipnet/plugins/cisco

go 1.26.0

require github.com/gamethis/gleipnet v0.0.0-20261222051300-e372f2369bd1

require gopkg.in/yaml.v3 v3.0.1 // indirect

// The core builds from the code beside it (ADR-0056 section 3).
replace github.com/gamethis/gleipnet => ../..
