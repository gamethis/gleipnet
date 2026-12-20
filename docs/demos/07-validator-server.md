---
title: "Demo 07: Validator server"
---

# Demo 07: Validator server

The same checks as `gleip validate`, served over HTTP and, optionally, gRPC.
Use it when another system (a portal, a pipeline, the publisher) needs to
validate a file without shelling out.

## TLS is on by default

Starting the server without a certificate is refused:

```sh
gleip validator serve
```

<!-- demo-run: validator serve | exit 3 -->
```text
error: TLS is on by default: give --tls-cert and --tls-key, or --insecure-http for local development
```

Exit code: `3` (usage error). Give `--tls-cert` and `--tls-key`, add
`--client-ca` for mutual TLS, or use `--insecure-http` on your own machine
only. See [Run the validator server](../guides/validator-server.md).

## Start it for local work

```sh
gleip validator serve --insecure-http --listen 127.0.0.1:18080 --grpc-listen 127.0.0.1:18081
```

The server logs JSON lines to standard error. It warns that it is serving
without TLS, once for HTTP and once for gRPC.

## Validate a file

```sh
curl -s --data-binary @demo/01-single-switch.yaml \
  'http://127.0.0.1:18080/v1/validate?format=table'
```

The body is the same report `gleip validate` prints for
[Demo 01](01-single-switch.md). The HTTP status carries the verdict:

| Report | HTTP status |
| --- | --- |
| Valid | `200` |
| Invalid (try `demo/04-invalid-vlan.yaml`) | `422` |
| Request problem (bad `format`, body too large) | `400` or `413` |

Query parameters `region` and `strict` work like the CLI flags `--region` and
`--strict`.

## Other endpoints

```sh
curl -s http://127.0.0.1:18080/version
curl -s http://127.0.0.1:18080/v1/rules
curl -s http://127.0.0.1:18080/healthz
```

`/version` gives the validator and schema versions, `/v1/rules` the
[rule catalog](../reference/rules.md), and `/healthz` liveness.

## gRPC

With `--grpc-listen` set, `gleipnet.validator.v1.ValidatorService` answers
`Validate` and `ListRules` on that address, with the same TLS settings as
HTTP. A test in the repo checks that the gRPC report and the CLI report are
byte-identical for the same input.

## What is checked here

The `validator serve` refusal above is re-run by the docs test. The HTTP and
gRPC behaviour on this page is covered by the server's own tests and the
acceptance tests, not by this page.

Next: [Demo 08: FRR router](08-frr-router.md).
