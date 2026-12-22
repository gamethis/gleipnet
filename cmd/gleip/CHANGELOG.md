# Changelog

## 1.0.0 (2026-12-22)


### ⚠ BREAKING CHANGES

* one Go module per vendor, plugins/defaults and cmd/gleip ([#109](https://github.com/gamethis/gleipnet/issues/109))
* **validate:** platform registry; Cisco and FRR data move to plugins ([#106](https://github.com/gamethis/gleipnet/issues/106))
* the Go import path and the JSON Schema $id change.

### Features

* **build:** gleip.Main and vendor selection by build tags ([#107](https://github.com/gamethis/gleipnet/issues/107)) ([606c28b](https://github.com/gamethis/gleipnet/commit/606c28bad4d02b9babc42abbd97da36f30d1e6f4))


### Refactoring

* module path github.com/gamethis/gleipnet ([#99](https://github.com/gamethis/gleipnet/issues/99)) ([eccd5a9](https://github.com/gamethis/gleipnet/commit/eccd5a97d307b8b09fb38f129fd34a61970c9ec3)), closes [#92](https://github.com/gamethis/gleipnet/issues/92)
* rename ciscoctl to Gleipnet, CLI gleip (ADR-0017) ([23b043b](https://github.com/gamethis/gleipnet/commit/23b043b3005f5f62685c7f1e936123a8b62c1039))
* **test:** vendor-coupled tests move to cmd/gleip/vendortests ([#108](https://github.com/gamethis/gleipnet/issues/108)) ([e372f23](https://github.com/gamethis/gleipnet/commit/e372f2369bd11e19e68dff505f8851ed6e5124e8))
* **validate:** platform registry; Cisco and FRR data move to plugins ([#106](https://github.com/gamethis/gleipnet/issues/106)) ([f1d5035](https://github.com/gamethis/gleipnet/commit/f1d50350a85c5a338096735106e74bd590f466e5))


### Build

* one Go module per vendor, plugins/defaults and cmd/gleip ([#109](https://github.com/gamethis/gleipnet/issues/109)) ([e622441](https://github.com/gamethis/gleipnet/commit/e622441cb204b5610553a9e578b1e1124463839f))
