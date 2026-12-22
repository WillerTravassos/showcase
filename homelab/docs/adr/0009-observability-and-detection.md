# 0009. Self-hosted observability, detection, and alerting

Status: accepted
Date: 2026-12-22

## Context

The homelab must report its own health and flag behaviour that does not fit home use.
Logs from personal services contain IP addresses, emails, and file names, so sending them
to a third party conflicts with the privacy goal.

## Decision

- Metrics and logs: VictoriaMetrics, vmalert, Alertmanager, VictoriaLogs, and Grafana,
  about 1 GB of memory, 30-day retention.
- Detection: Falco (0.44 or later, `modern_ebpf` driver) with default rules, Hubble flow
  metrics for unexpected egress, alerts on new headscale nodes and public gateway spikes.
- Delivery: ntfy in-cluster to the owner's Android phone over the tailnet; an Alertmanager
  heartbeat to Healthchecks.io, which emails when the heartbeat stops.

## Alternatives

- **Grafana Cloud free tier**: saves memory, but personal metadata would leave the house.
- **otel-lgtm**: a single-container development image, used by Tilt only.
- **Tetragon**: Cilium-native, but needs hand-written policies; the fallback if Falco
  fails on the Talos kernel.
- **CrowdSec**: bans scanners but shares signals with CrowdSec Inc.

## Consequences

- Healthchecks.io learns only that pings arrive.
- If the node dies, ntfy dies too; the dead-man's switch covers that case.
