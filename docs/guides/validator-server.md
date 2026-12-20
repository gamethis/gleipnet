---
title: Run the validator server
---

# Run the validator server

`gleip validator serve` runs the validator as a long-lived server. It
serves an HTTP API and, if you ask, a gRPC API. Both call the same code as
the CLI, so they return the same report
([ADR-0002](../adr/0002-four-parts-one-binary.md)).

## Start it with TLS

TLS is on by default. Give a certificate and key:

```sh
gleip validator serve --tls-cert server.pem --tls-key server-key.pem
```

Without them, the server refuses to start and exits with code 3:

```text
error: TLS is on by default: give --tls-cert and --tls-key, or --insecure-http for local development
```

### Mutual TLS

Add `--client-ca` to require client certificates signed by that CA:

```sh
gleip validator serve --tls-cert server.pem --tls-key server-key.pem --client-ca clients-ca.pem
```

The same TLS settings apply to HTTP and gRPC.

### Plain HTTP for local work

`--insecure-http` turns TLS off for both APIs. The server logs a warning for
each. Use it only on localhost or behind a TLS proxy.

```sh
gleip validator serve --insecure-http --listen 127.0.0.1:18080
```

## Flags

| Flag | Default | What it does |
| --- | --- | --- |
| `--listen ADDR` | `:8443` | HTTP listen address. |
| `--grpc-listen ADDR` | empty (off) | gRPC listen address. Empty means no gRPC API. |
| `--tls-cert FILE` | none | TLS certificate. |
| `--tls-key FILE` | none | TLS private key. |
| `--client-ca FILE` | none | Client CA. Turns on mutual TLS. |
| `--insecure-http` | off | Serve without TLS. Local development only. |
| `--region R` | all regions | Default region filter for requests. |
| `--strict` | off | Default strict mode for requests. |
| `--model-catalog DIR` | built-in | Model profiles to use. |
| `--config FILE` | none | Settings file. |

## Settings

Precedence is the same as for the CLI: flags, then `GLEIP_*`
environment variables, then the `--config` file, then defaults.

| Flag | Environment variable | Config file key |
| --- | --- | --- |
| `--listen` | `GLEIP_VALIDATOR_LISTEN` | `validator.server.listen` |
| `--grpc-listen` | `GLEIP_VALIDATOR_GRPC_LISTEN` | `validator.server.grpc_listen` |
| `--tls-cert` | `GLEIP_VALIDATOR_TLS_CERT` | `validator.server.tls_cert` |
| `--tls-key` | `GLEIP_VALIDATOR_TLS_KEY` | `validator.server.tls_key` |
| `--client-ca` | `GLEIP_VALIDATOR_CLIENT_CA` | `validator.server.client_ca` |
| `--insecure-http` | `GLEIP_VALIDATOR_INSECURE_HTTP` | `validator.server.insecure_http` |
| `--region` | `GLEIP_VALIDATOR_REGION` | `validator.region` |
| `--strict` | `GLEIP_VALIDATOR_STRICT` | `validator.strict` |
| `--model-catalog` | `GLEIP_VALIDATOR_MODEL_CATALOG` | `validator.model_catalog` |
| none | `GLEIP_VALIDATOR_SHUTDOWN_TIMEOUT` | `validator.server.shutdown_timeout` |
| none | `GLEIP_VALIDATOR_MAX_BODY_BYTES` | `validator.server.max_body_bytes` |

Boolean variables take Go boolean text: `true`, `false`, `1`, `0`. The
shutdown timeout is a Go duration such as `30s`.

### Config file

Every key, with the built-in defaults where there is one:

```yaml
validator:
  region: ""
  strict: false
  model_catalog: ""
  server:
    listen: ":8443"
    grpc_listen: ""
    tls_cert: /etc/gleipnet/server.pem
    tls_key: /etc/gleipnet/server-key.pem
    client_ca: ""
    insecure_http: false
    shutdown_timeout: 30s
    max_body_bytes: 33554432   # 32 MiB
```

Unknown keys are errors, so a typo fails at start instead of being ignored.

## HTTP API

| Endpoint | Purpose |
| --- | --- |
| `POST /v1/validate` | Validate the request body (YAML or JSON). |
| `GET /v1/schema` | JSON Schema of a ConfigSet. |
| `GET /v1/rules` | Every check code. |
| `GET /v1/models` | The model profiles in use. |
| `GET /healthz` | Liveness. |
| `GET /readyz` | Readiness. |
| `GET /version` | Validator and schema versions. |
| `GET /metrics` | Prometheus text metrics. |

`POST /v1/validate` takes these query parameters:

| Parameter | Values | Default |
| --- | --- | --- |
| `format` | `json`, `yaml`, `table`, `sarif` | `json` |
| `region` | a region name | the server's `--region` |
| `strict` | `true` or `false` | the server's `--strict` |

It returns `200` for a valid file and `422` for an invalid one. A body over
`max_body_bytes` gets `413`. A bad `format` or `strict` value gets `400`.

Each response carries an `X-Request-ID` header. Send your own to correlate
logs; otherwise the server makes one.

```sh
curl --cacert ca.pem --data-binary @demo/04-invalid-vlan.yaml \
  'https://validator.example.net:8443/v1/validate?format=table'
```

[Demo 07](../demos/07-validator-server.md) shows real requests and
responses.

## gRPC API

Set `--grpc-listen` to serve `gleipnet.validator.v1.ValidatorService` on a
second port. It has `Validate` and `ListRules`. The request and response
messages are in `proto/gleipnet/validator/v1/validator.proto`; see
[Schema source](../concepts/schema.md#the-validator-grpc-api).

```sh
gleip validator serve --tls-cert server.pem --tls-key server-key.pem \
  --listen :8443 --grpc-listen :9443
```

Server reflection is not turned on, so a client needs the `.proto` file.

## Stopping

On SIGINT or SIGTERM the server stops taking new requests and finishes the
ones in flight, up to `shutdown_timeout`. If one API stops, the other stops
too.
