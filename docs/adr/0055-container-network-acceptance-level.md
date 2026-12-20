# 0055. Every config and every server is also proven on a container network

- Status: Accepted (owner, 2026-12-19)
- Date: 2026-12-19
- Phase: 1 (decision); each part's cases run from that part's phase
- Goals served (ADR-0012): safety (a config is proven on running network
  software, not only on in-process fakes), repeatability (one topology per
  config, rebuilt from scratch on every run). Goal it costs: simplicity (a
  Docker host for this level, a third test level).

## Context

The owner asked that acceptance tests also define Docker containers and a
network for each config, start them, configure the network with Gleipnet, and
check that each item passes, for every config and every server type. This is
in addition to the tests that exist: unit tests, Go tests and the acceptance
catalog stay as they are.

Today:

- ADR-0016 has two levels. `fake` runs in `task ci` against in-process fake
  devices. `lab` runs the same IDs against containerlab devices before a
  release.
- Only the validator is built. The publisher, executor and poller come in
  phases 2 to 10, so only the validator server can run in a container now,
  and nothing can yet configure a device.
- FRR has a free container image. Cisco images (Cat8000v, XRd, Nexus 9000v)
  and Cisco IOL are licensed and must be supplied by the owner.
- Docker Desktop runs on the Windows host. Go runs only in WSL Debian
  (ADR-0008), where the `docker` command is not available until Docker
  Desktop's WSL integration is turned on for that distro.
- GN-6 adds `TestYAMLIsBlockStyle`, which checks every YAML file in the repo.
  Topologies are written only to a run's temporary folder, so the generator's
  own tests check that its output is block style.

## Decision

**1. A third level, `container`.** Acceptance cases gain `level: container`.
The tests are ordinary Go tests in `test/container/`, behind
`//go:build container`, run by `task test:container`. They are not part of
`task ci` or the pre-commit hook, because they need a Docker host and take
minutes. They run before each phase gate and each release, and the phase
report lists them as tested or not tested.

**2. A topology per config.** Every valid config under `testdata/configs/`,
`test/acceptance/testdata/all-fields/` and `demo/` has a topology. Invalid
configs, wherever they live, are run as in section 5 and get no topology.
A topology holds:

- one container per device in the config;
- one Docker network per link or segment the config implies, and a
  management network shared with the Gleipnet servers;
- one container per Gleipnet server: validator, publisher, executor and
  poller, one executor and one poller per region in the config;
- one storage container (a local folder volume now; a bucket emulator when
  one is approved) shared by the publisher, executors and pollers.

Topologies are generated from the config by a Go helper, not written by hand,
so a new config gets one without anyone writing it. `TestTopologyCoverage`
fails when a valid config has no `ACC-CTR-*` case, or the generator cannot
build its topology (for example a device type it cannot place), in the same
way as `TestVersionMatrixCoverage` (GN-3).

**3. Which device runs in each container.**

| Platform | Container now | Container later |
| --- | --- | --- |
| FRR | an image built locally from the real FRR image, pinned by digest, adding only sshd for the `vtysh` transport (ADR-0046) | same |
| IOS XE, NX-OS, IOS XR, classic IOS | the repo's fake device, built from this module into a container and labelled `fake` in results | Cat8000v, Nexus 9000v, XRd and IOL when the owner supplies images; those runs are `lab` |

A run that uses a fake container never reports that platform as tested on
real software.

**4. What each run proves.** For each config:

1. The topology starts from nothing and every container is healthy.
2. The validator server in its container validates the config with the same
   report as `gleip validate` (validator part, now).
3. The publisher publishes it, each executor applies only its region's
   devices, and each device ends in the intended state, read back from the
   device (executor phases).
4. A second apply changes nothing (idempotency).
5. The poller captures every device and the capture round-trips to the
   config with an empty plan (poller phases).
6. Traffic checks implied by the config pass, such as BGP sessions
   established and routes present, on devices that run real routing software
   (FRR now).

**5. Intentionally bad configs.** Every invalid fixture
(`testdata/configs/invalid/*`, with its `# expect:` header) also runs on the
container network:

- The validator server rejects it with the expected code, and the publisher
  never publishes it. No device container receives a write.
- Configs that are valid but harmful when applied run too, from a separate
  `testdata/configs/harmful/` set: a change that removes the executor's own
  management access under `scope: full`, a route that blackholes the
  management network, a BGP change that drops every session. Each must be
  stopped by a validator warning, the drift guard, or post-check and
  rollback, and the network must end as it was before the run.

**6. Chaos tests.** A chaos suite injects faults into a running topology
while Gleipnet works, with Docker and Linux tools only:

| Fault | How | Expected |
| --- | --- | --- |
| Device stops mid-apply | `docker kill` or `docker pause` | timeout, rollback when it returns, status failed, no half-applied config |
| Link down or flapping | `docker network disconnect` and reconnect | post-check fails, rollback, retry later succeeds |
| Latency, loss | `tc netem` in the device container | applies within timeouts, or fail cleanly and roll back |
| Out-of-band change during apply | a second writer on the device | drift guard or post-check catches it, `blocked_drift` |
| Server killed mid-job | `docker kill` of an executor, publisher or poller | no device left mid-apply; restart resumes or reports; per-device lock released |
| Storage unavailable | stop the bucket or folder container | static stability: devices keep last state, servers report degraded, catch up after |
| Two executors, one region | start both | each device applied once |
| Clock skew | `faketime` on libc programs such as FRR; an open question for the static `gleip` binary, which `faketime` does not affect | locks and bundle ordering still correct |

Each chaos case asserts the final state from the devices themselves and runs
the registered-secret scan over every container's logs. Chaos cases need the
executor, so they run from the executor phases; their seeds are logged so a
failure can be replayed.

**7. Safety on the shared Docker host.**

- Every run uses unique names (`gleip-acc-<run id>-...`) and a label, and
  removes its containers, networks and volumes when it ends, pass or fail.
  It never touches another container, network, image or volume.
- Images are pinned by digest. Pulling a new image is a download and needs
  the owner's approval first.
- Containers talk TLS with a CA generated for the run and thrown away after
  it. SSH transports (FRR `vtysh`) verify a host key generated for the run.
  No key, password or token is committed; secrets come from `env://` and
  `file://` refs written into the run's temporary folder. No server runs with
  `--insecure-http`.
- The registered-secret scan runs over every container's logs.

**8. No new Go dependency.** Tests drive Docker through the `docker` command
line (`docker network create`, `docker run`; `docker compose` is not used),
not a Docker SDK or testcontainers library.

**9. Lab hosts.** The `lab` level (ADR-0016) is allowed on the owner's own
Linux hosts, in this order of preference:

1. Linux containers: containerlab itself runs in a container
   (`ghcr.io/srl-labs/clab`, pinned by digest) with the host's Docker socket,
   so nothing is installed on a host. It runs privileged with host network
   and PID namespaces and writes the host's `/etc/hosts`, so it runs only on a
   lab host, never on a shared Docker host the section 7 rules protect.
2. WSL Debian, with Docker Desktop's WSL integration or its own Docker
   engine.
3. A Hyper-V Linux VM, reached over SSH with a key the owner provides by
   `file://` ref; the address is a setting, never committed.

`task test:lab HOST=<container|wsl|ssh://...>` picks the host. Licensed Cisco
images are supplied by the owner and never committed or pushed. Lab runs keep
the same naming, cleanup, TLS and secret rules as container runs, and the
phase report names the host each lab case ran on.

## Consequences

- The owner must turn on Docker Desktop's WSL integration for the Debian
  distro, or the container level reports "could not test". This is a settings
  change on the owner's machine, not something the tests do.
- Every image is a download and needs approval with its name, source and
  size before its first pull: the FRR image, the base image for the fake
  device and sshd layers, the clab image, and any bucket emulator.
- A Docker probe must check `docker info` output, not the exit code: the
  Docker Desktop stub in WSL prints an error and exits 0.
- `catalog_test.go` accepts `level: container` and reads test functions from
  `test/container/` too. ADR-0016 rule 5 becomes three levels (amended there).
- New cases `ACC-CTR-*` (configs) and `ACC-CHAOS-*` (faults): one per config
  for the validator now, and per config and part as each phase lands. The
  fake-level cases do not change.
- Unit tests, Go tests and fake-level acceptance tests stay the gate.
  Container runs add evidence; they never replace a fake-level case.
- Generated topologies are written in block style, so `TestYAMLIsBlockStyle`
  keeps passing.

## Open questions

- How to skew the clock of the static `gleip` binary for the clock-skew chaos
  case: a clock setting for tests only, or a different fault. Decided with the
  executor phase.
- Whether the clab container runs on Docker Desktop. Checked on the first
  lab run. (`tc netem` works under Docker Desktop's WSL2 kernel: checked
  2026-12-20 with `iproute2` and `NET_ADMIN` in a container; the module loads
  on demand. Images that use it must install `iproute2`.)

## Rejected

- **containerlab for every run.** Container runs must work on any Docker host
  with no setup; containerlab stays for the `lab` level (section 9).
- **testcontainers-go.** It is a large new dependency for what a few `docker`
  commands do.
- **Hand-written compose file per config.** It drifts from the config; a
  generated topology cannot.
- **Running container tests in `task ci`.** It would make the gate depend on
  Docker and on downloads, and slow every commit.

## Amendment 1 (owner, 2026-12-20): container tests in GitHub Actions and locally

The owner decided that container tests run in GitHub Actions and also run
locally on any machine that is set up for them.

- **GitHub Actions.** A `container` job in `.github/workflows/ci.yml` runs
  `task test:container` on `ubuntu-latest`, which has Docker. It runs for
  every pull request to `main` and every push to it, as a separate job from
  the `task ci` job, and it is a required check before a pull request merges.
  Section 1's "before each phase gate and each release" is replaced by this.
- **Locally, when set up.** `task test:container` runs the same tests on any
  host where `docker info` reports a running engine: Linux, WSL Debian with
  Docker Desktop's WSL integration or its own engine, or a lab host from
  section 9. With no engine it exits non-zero and prints what to set up; it
  never passes without running. The tests are not run by `task ci` or the
  pre-commit hook, so a machine without Docker can still commit.
- **One definition.** The job runs the tests only through
  `task test:container`, so the job and a local run use the same code,
  images and digests. Nothing in that task may depend on GitHub, WSL or
  Windows; the Taskfile rule in CONTRIBUTING holds.
- **Images.** CI pulls only the digest-pinned public base images this level
  uses: the FRR image, the base image for the fake device and sshd layers,
  and a bucket emulator once one is approved. It builds the fake device and
  FRR images from the repo in the job. The clab image is never pulled in CI;
  it runs only on lab hosts (section 9). Licensed Cisco images never run in
  CI; Cat8000v, Nexus 9000v, XRd and IOL stay at the `lab` level on the
  owner's hosts. The first pull on the owner's own machine still needs
  approval, as the Consequences say.
- **Evidence.** The job uploads each run's results, chaos seeds and container
  logs as workflow artifacts, after the registered-secret scan has passed on
  them. A failed scan fails the job and uploads nothing.
- **Isolation.** Runners are fresh per job, but section 7 still applies:
  unique names, labels, a per-run CA and cleanup, so a local run never
  touches containers it did not create.
- **Time.** The job has a timeout. Chaos cases may run in a separate job, so
  one slow fault does not hide a config failure.

The rejected option "Running container tests in `task ci`" stands: the
container job sits beside `task ci`, not inside it, so a commit never needs
Docker. A pull request now does. The Consequences bullet that makes unit, Go
and fake-level acceptance tests the gate still holds for `task ci` and every
commit. On a pull request the container job is required beside it. Container
runs still never replace a fake-level case.

The open question about clab on Docker Desktop is about local runs only. Whether the GitHub runner's kernel has `netem` is a new open
question, checked on the first CI chaos run.
