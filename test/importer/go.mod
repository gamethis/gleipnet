module example.com/importer

go 1.26.0

require ciscoctl.local/ciscoctl v0.0.0

require gopkg.in/yaml.v3 v3.0.1 // indirect

replace ciscoctl.local/ciscoctl => ../..
