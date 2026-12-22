# 0003. Public entry through the home connection, headscale in-cluster

Status: accepted
Date: 2026-12-22

## Context

Repository workloads should be testable from the internet, while personal services must
never be public. Headscale (the self-hosted Tailscale control server) needs a public,
always-on endpoint. The budget is zero. online-pong uses UDP but is not ready for release.

## Decision

- The Bell Giga Hub forwards TCP 443 to a **public** gateway address for the demo routes.
- Headscale gets its own LoadBalancer address and its own forwarded TCP port, and
  terminates its own TLS. Cilium does not serve a TLS passthrough listener and HTTPS
  listeners on one port: it marks them conflicted and drops them (cilium/cilium#48269,
  #47590; still reported on Cilium 1.20.5 in December 2026).
- Personal services sit behind a separate **internal** gateway on its own address, never
  forwarded, reachable from the LAN and the tailnet only.
- Headscale runs in the cluster. Tailnet devices use Tailscale's public DERP relays.
- No UDP port is forwarded until online-pong is ready for release.
- The home IP is tracked by dynamic DNS (ADR 0004).

## Alternatives

- **Oracle Cloud Always Free VM as edge**: free, carries UDP, hides the home IP, and keeps
  headscale outside the cluster. Kept as the fallback: it needs a card, idle instances get
  reclaimed unless the account is upgraded, and running headscale at home is part of the
  learning.
- **Cloudflare Tunnel**: free, but Cloudflare terminates TLS and reads all traffic, needs
  the DNS zone, and carries no public UDP.
- **Tailscale SaaS**: no public endpoint needed, but the coordination server learns the
  device list and identities.
- **Paid VPS**: rejected on cost.

## Consequences

- The home IP becomes public; only TCP 443 and the headscale port answer.
- Separate gateway addresses mean a router mistake cannot expose personal services.
- A broken cluster takes headscale down; recovery happens from the LAN (break-glass
  runbook).
