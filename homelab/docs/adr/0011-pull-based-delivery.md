# 0011. Pull-based delivery from GHCR

Status: accepted
Date: 2026-12-22

## Context

Repository workloads should deploy to the homelab on merge. The cluster is reachable only
from the LAN and the tailnet, and should not trust GitHub with credentials.

## Decision

Each project has a GitHub Actions workflow triggered by path filters. It builds images to
GHCR as public packages with OCI labels and a build provenance attestation, then opens an
auto-merging PR that sets the new tag in the project's `prod` overlay. Argo CD pulls the
change. GHCR is free for public packages, and GitHub promises a month's notice before
charging for container storage
(https://docs.github.com/en/billing/concepts/product-billing/github-packages, as of
2026-12).

## Alternatives

- **Kargo**: promotion pipelines with Warehouses and Stages. Its chart (v1.12) runs eight
  workloads including NATS and PostgreSQL, ships no resource defaults, and needs a GitHub
  write token in the cluster. Deferred until a second stage exists.
- **Argo CD Image Updater**: lighter, but also needs git write access from the cluster.
- **CI pushing to the cluster**: needs cluster credentials in GitHub.

## Consequences

- The cluster holds no GitHub credentials.
- Every deployment is a reviewed commit in git.
