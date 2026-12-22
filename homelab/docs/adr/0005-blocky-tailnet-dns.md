# 0005. Blocky served through tailnet DNS

Status: accepted
Date: 2026-12-22

## Context

Ad and tracker blocking should cover household devices at home and away. Bell Giga Hub
users report that it does not reliably hand out a custom DNS server, and that a Pi-hole
set as its DNS loses contact with the hub
(https://forum.bell.ca/t5/internet/giga-hub-dns-relay-filtering/m-p/43465).

## Decision

Run Blocky (stateless, configured from YAML in git) with two replicas. Headscale DNS
points every tailnet device at it. The Giga Hub is left alone.

## Alternatives

- **Pi-hole or AdGuard Home**: UI state to back up; Blocky's config lives in git.
- **Turn off Giga Hub DHCP and serve DHCP from the cluster**: a cluster outage would stop
  new leases for the whole house.
- **A router of our own behind the Giga Hub**: the long-term answer for LAN-wide blocking;
  deferred on cost.

## Consequences

- Devices without a Tailscale client (TV, consoles) stay unfiltered for now.
- Blocking follows phones and laptops outside the house.
- Blocky keeps no state of its own, but it logs every query to stdout unless
  `queryLog.type` says otherwise (the type's zero value is `console`). It runs with
  `queryLog.type: none` and keeps only aggregate metrics, so no per-device browsing log
  exists.
