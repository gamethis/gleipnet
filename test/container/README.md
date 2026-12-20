# Container acceptance tests (ADR-0055)

Go tests behind `//go:build container`, run by `task test:container`
locally and by the `container` job in `.github/workflows/ci.yml`.

- Needs a Docker engine: `docker info` must show `Server Version`.
  With none the run fails and says what to set up. `GLEIP_CONTAINER=skip`
  still runs the tests that need no engine, then fails: the container level
  never passes without running (ADR-0055 Amendment 1).
- Every container, network and image is named `gleip-acc-<run id>-*` and
  labelled `gleipnet.acceptance.run=<run id>`; cleanup removes only those.
- `GLEIP_CONTAINER_OUT=<dir>` writes container logs there, only after the
  registered-secret scan (ACC-CTR-004) passed on them.
