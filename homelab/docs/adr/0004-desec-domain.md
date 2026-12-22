# 0004. deSEC name with DNS-01 wildcard certificates

Status: accepted
Date: 2026-12-22

## Context

Real TLS needs a domain: Let's Encrypt and headscale both expect one. The home IP is
dynamic. The budget is zero and the provider should respect privacy and offer an API.

## Decision

Use a free `dedyn.io` name from deSEC, managed by OpenTofu. A dynamic DNS job keeps the
public record on the home IP. cert-manager issues wildcard certificates for `*.int` and
`*.demo` through DNS-01.

## Alternatives

- **Paid domain**: possible later; deSEC can host its DNS.
- **DuckDNS**: free but less reliable and without a privacy focus.
- **Cloudflare DNS**: ties the zone to Cloudflare.

## Consequences

- Wildcards keep service names out of certificate transparency logs.
- OpenTofu manages deSEC through the community `timofurrer/desec` provider.
- cert-manager has no official deSEC solver; two community webhooks exist
  (`irreleph4nt/cert-manager-webhook-desec-http`, `kmorning/cert-manager-webhook-desec`).
  If neither works on the current cert-manager, `_acme-challenge` is delegated to an
  acme-dns instance.
