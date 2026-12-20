---
title: Secrets and TLS
---

# Secrets and TLS

Goal 1 is safety: never leak a credential
([ADR-0012](../adr/0012-project-goals.md)). Two defaults carry that goal:
secrets are references, and TLS is verified.

## Secrets are references

A config file never holds a password, key or community string. It holds a
**reference** to where the secret lives. Four schemes are accepted:

| Scheme | Example |
| --- | --- |
| `env://` | `env://NETADMIN_SECRET` |
| `file://` | `file:///run/secrets/snmp-auth` |
| `vault://` | `vault://kv/network/snmp#auth` |
| `gsm://` | `gsm://projects/net-prod/secrets/netadmin-hash` |

A literal value in a secret field is an error (CV2004):

```text
error     CV2004  sw-lab-02  devices[0].intent.routing.bgp.neighbors[0].password  secret must be a reference (env://, file://, vault://, gsm://), never a literal value
```

The validator checks only the form of the reference. It does not fetch the
secret. Resolving references is the job of the planned executor.

The planned poller captures device config back into YAML. A captured secret
comes back as a placeholder. Until you replace it with a reference, the
validator reports CV2005.

The design rule is that secrets never appear in logs, errors, diffs,
previews, results, bundles or captures.

## TLS is on by default

The validator server serves HTTPS and gRPC over TLS. It will not start
without a certificate and key:

```text
error: TLS is on by default: give --tls-cert and --tls-key, or --insecure-http for local development
```

- `--client-ca FILE` turns on mutual TLS. Clients must then present a
  certificate signed by that CA.
- The minimum TLS version is 1.2.
- `--insecure-http` serves plain HTTP and plain gRPC. The server logs a
  warning at start. Use it only on localhost or behind a TLS proxy.

For devices, `target.tls_insecure: true` skips certificate checks on one
device. It is for labs only. The planned executor logs a warning on every
connection that uses it. The default is `false`, so certificates are
checked.

See [Run the validator server](../guides/validator-server.md).
