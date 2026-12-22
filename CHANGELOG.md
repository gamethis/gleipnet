# Changelog

## 1.0.0 (2026-12-22)


### ⚠ BREAKING CHANGES

* one Go module per vendor, plugins/defaults and cmd/gleip ([#109](https://github.com/gamethis/gleipnet/issues/109))
* **validate:** platform registry; Cisco and FRR data move to plugins ([#106](https://github.com/gamethis/gleipnet/issues/106))
* the Go import path and the JSON Schema $id change.

### Features

* **build:** gleip.Main and vendor selection by build tags ([#107](https://github.com/gamethis/gleipnet/issues/107)) ([606c28b](https://github.com/gamethis/gleipnet/commit/606c28bad4d02b9babc42abbd97da36f30d1e6f4))
* phase 1 validator, ADRs, repo agents and skills ([2d2ba23](https://github.com/gamethis/gleipnet/commit/2d2ba238c8470062cf779ad6e6f1e8cd274b4e11))
* proto schema source and validator gRPC API ([380fae9](https://github.com/gamethis/gleipnet/commit/380fae9e86ea44d7e0674aa4056c61b6a88c59f6))
* **validate:** FRR platform for routing config (ADR-0046) ([f2e5ed5](https://github.com/gamethis/gleipnet/commit/f2e5ed5f770756164ae9c8d3da585fab77d2c196))
* **validate:** Nexus static-route and port-channel limits ([#103](https://github.com/gamethis/gleipnet/issues/103)) ([3fe3ad7](https://github.com/gamethis/gleipnet/commit/3fe3ad7339b82a1fec834b84d4e6ed4437b4a5a8))
* **validate:** software_version optional, checked across supported trains ([1453099](https://github.com/gamethis/gleipnet/commit/1453099b1fed2e035fb6cb8231efe5b697dc2cf4)), closes [#21](https://github.com/gamethis/gleipnet/issues/21)
* **validate:** source the Cisco model profiles and their release trains ([#90](https://github.com/gamethis/gleipnet/issues/90)) ([7a4518a](https://github.com/gamethis/gleipnet/commit/7a4518a4283a6ee70e5f036c0a290d4f0cbd83b8))
* **validate:** SRv6 locators and static SIDs (ADR-0027) ([8ebc25f](https://github.com/gamethis/gleipnet/commit/8ebc25f5a8638e0b5b31729cdf88d4a1d6520de1))
* **validate:** verify the FRR 10 model profile ([d11b7ff](https://github.com/gamethis/gleipnet/commit/d11b7ffa3e74004f61d2560382e6ae6b5f096890))


### Bug fixes

* **build:** apidiff compares against the last tag; release tags vX.Y.Z ([#101](https://github.com/gamethis/gleipnet/issues/101)) ([6fbac05](https://github.com/gamethis/gleipnet/commit/6fbac05b12a0f1ed771529da944fc0b39f9ffd33)), closes [#100](https://github.com/gamethis/gleipnet/issues/100)
* **build:** fixtures:update also regenerates the oracle golden ([#102](https://github.com/gamethis/gleipnet/issues/102)) ([f80bfb9](https://github.com/gamethis/gleipnet/commit/f80bfb910aa4db7e9797c679a0d5520462df8877))
* **test:** goldens and demo output do not depend on the validator version ([#104](https://github.com/gamethis/gleipnet/issues/104)) ([bf6d3bf](https://github.com/gamethis/gleipnet/commit/bf6d3bff45978965ad0852ca6d6d840aa81a5dbd))
* **test:** keep test/issues git commands out of the hook's repository ([74de09e](https://github.com/gamethis/gleipnet/commit/74de09e8bbacdaf45cb9e1f34c260e83159f5398))
* **validate:** match classic IOS rebuilds to their release train ([d7ee549](https://github.com/gamethis/gleipnet/commit/d7ee5497d769ccb92a6a0a9a4155f7c01d8ce854))
* **validate:** Nexus 93180YC-FX3 port-channel limit is 511 ([#105](https://github.com/gamethis/gleipnet/issues/105)) ([f95cd9d](https://github.com/gamethis/gleipnet/commit/f95cd9d112a6c449fa26b1acb2bfc736d1f18ab1))


### Refactoring

* module path github.com/gamethis/gleipnet ([#99](https://github.com/gamethis/gleipnet/issues/99)) ([eccd5a9](https://github.com/gamethis/gleipnet/commit/eccd5a97d307b8b09fb38f129fd34a61970c9ec3)), closes [#92](https://github.com/gamethis/gleipnet/issues/92)
* rename ciscoctl to Gleipnet, CLI gleip (ADR-0017) ([23b043b](https://github.com/gamethis/gleipnet/commit/23b043b3005f5f62685c7f1e936123a8b62c1039))
* **test:** vendor-coupled tests move to cmd/gleip/vendortests ([#108](https://github.com/gamethis/gleipnet/issues/108)) ([e372f23](https://github.com/gamethis/gleipnet/commit/e372f2369bd11e19e68dff505f8851ed6e5124e8))
* **validate:** platform registry; Cisco and FRR data move to plugins ([#106](https://github.com/gamethis/gleipnet/issues/106)) ([f1d5035](https://github.com/gamethis/gleipnet/commit/f1d50350a85c5a338096735106e74bd590f466e5))


### Documentation

* add the build plan as docs/plan.md ([3d40ec4](https://github.com/gamethis/gleipnet/commit/3d40ec487ed293f677d0fe9e07e47b892d2e27ca)), closes [#86](https://github.com/gamethis/gleipnet/issues/86)
* **adr:** accept ADR-0035 scope decision ([b7a0012](https://github.com/gamethis/gleipnet/commit/b7a00120f6805ac62d13197283e70eda2f1ef24f))
* **adr:** accept ADR-0056 ([#91](https://github.com/gamethis/gleipnet/issues/91)) ([8ac6616](https://github.com/gamethis/gleipnet/commit/8ac66169c7210dd6c273b7df72db48a15c35a1ab))
* **adr:** accept ADRs 0020-0045 ([ccd6e67](https://github.com/gamethis/gleipnet/commit/ccd6e67aa898d86e82f6b36ed599b5968ff0e12b))
* **adr:** ADR-0054 amendment 2, OIDC allow-lists for workload identity federation ([3604d9d](https://github.com/gamethis/gleipnet/commit/3604d9d3ecd8b4d0b3a0b0b4da1dd9c5c68e7dab)), closes [#14](https://github.com/gamethis/gleipnet/issues/14)
* **adr:** ADR-0054 amendment for config-API auth, region and status codes ([eddd6c7](https://github.com/gamethis/gleipnet/commit/eddd6c75a720a7ab78ffd5a580d727ee8baecd79)), closes [#2](https://github.com/gamethis/gleipnet/issues/2)
* **adr:** ADR-0055 amendment, container tests in GitHub Actions and locally ([6bf10f7](https://github.com/gamethis/gleipnet/commit/6bf10f7fb0c590a35aebc0a42846500089c73364))
* **adr:** ADR-0055 container network acceptance level ([5560ab4](https://github.com/gamethis/gleipnet/commit/5560ab401817f5ba131b470668ea70862a7628b6))
* **adr:** ADR-0056 vendor plugins and standalone schema sections ([#89](https://github.com/gamethis/gleipnet/issues/89)) ([8495047](https://github.com/gamethis/gleipnet/commit/849504719ba0e1344b8f7140aa058526620ca499))
* **adr:** ADR-0057 docs generated from source and versioned per release ([#98](https://github.com/gamethis/gleipnet/issues/98)) ([6922b83](https://github.com/gamethis/gleipnet/commit/6922b83506d3b4ad26108d45bb67af819c16c36f)), closes [#85](https://github.com/gamethis/gleipnet/issues/85)
* **adr:** fast drift check before backup in executor workflow ([b13f7a7](https://github.com/gamethis/gleipnet/commit/b13f7a74f4c8ffd388ad8afa74c42f1d2cfd95d0))
* **adr:** index rows for ADRs 0020-0045 ([432afed](https://github.com/gamethis/gleipnet/commit/432afedccf384baa7ae7f25b2899f590506183d0))
* **adr:** log reasons for empty bearer, missing exp and early nbf ([0ca9cfd](https://github.com/gamethis/gleipnet/commit/0ca9cfdbd1017447fb84f654419b47645cc2f09f)), closes [#2](https://github.com/gamethis/gleipnet/issues/2)
* **adr:** multi-vendor platform roadmap (ADR-0019) ([5b9811d](https://github.com/gamethis/gleipnet/commit/5b9811d066fb56f5ea20a7128897325a444b3a2b))
* **adr:** parity, Cisco guide and hardening ADRs 0020-0045 ([4cf7cd9](https://github.com/gamethis/gleipnet/commit/4cf7cd9b0cc36c85ed6fb63931215dd1429c0b32))
* **adr:** platform ADRs for EOS, Junos, SONiC, SR Linux, AOS-CX ([bf97df7](https://github.com/gamethis/gleipnet/commit/bf97df78d015fb5526d58739715be6ec09cc54dd))
* **adr:** record code check of platform ADRs 0047-0051 ([29d5bed](https://github.com/gamethis/gleipnet/commit/29d5bedf4165b703dcb1ad62e83bf37460666ad6))
* **adr:** settings, storage, metrics and logging for every server (ADR-0054) ([77f8f89](https://github.com/gamethis/gleipnet/commit/77f8f89e18de8aaf1ba6673373259c32c9e300b1))
* **adr:** software version detected, not declared (ADR-0053) ([9420547](https://github.com/gamethis/gleipnet/commit/942054765f536ce124c207864462f698aa316d7b))
* agent guide and wsl-go skill match the module split ([#111](https://github.com/gamethis/gleipnet/issues/111)) ([46c8659](https://github.com/gamethis/gleipnet/commit/46c865987d0e76e4e0c1aa4f90db0b6dfa53b862))
* **brand:** name, domain check and logo concept ([bfd8be4](https://github.com/gamethis/gleipnet/commit/bfd8be4d40a3938a7dd4bead3d7b3479dd419b82))
* **contributing:** contribution workflow, issues in git and the commit-msg gate ([fa43caf](https://github.com/gamethis/gleipnet/commit/fa43caf017392a3bd8bf636bab2997dfb0cab6f7))
* **demos:** FRR router demo (ADR-0046) ([8e81dfe](https://github.com/gamethis/gleipnet/commit/8e81dfe201458e132099cec7d1f8905a43e091ee))
* docs site with tested demos and guides (ADR-0014) ([70dcee5](https://github.com/gamethis/gleipnet/commit/70dcee567fe064e4b81276eb3396d3ec2e238f89))
* **readme:** logo and status badges ([440a37d](https://github.com/gamethis/gleipnet/commit/440a37d73d2b6a43c6884864488295911c971a7d)), closes [#35](https://github.com/gamethis/gleipnet/issues/35)


### Build

* one Go module per vendor, plugins/defaults and cmd/gleip ([#109](https://github.com/gamethis/gleipnet/issues/109)) ([e622441](https://github.com/gamethis/gleipnet/commit/e622441cb204b5610553a9e578b1e1124463839f))
