# 0012. Vaultwarden, Immich with GPU, OpenCloud

Status: accepted
Date: 2026-12-22

## Context

The services to replace are a password manager, Google Photos, and Google Drive. PHP
services are excluded for their security track record. CPU is the scarcest resource.

## Decision

- **Vaultwarden** for passwords, with household members on the tailnet and shared items in
  an Organization.
- **Immich** for photos, with machine learning on the GTX 1070 from day one, on these
  facts (checked 2026-12-22):
  - NVIDIA's 580 driver branch is the last for Pascal. Talos 1.14 ships it as
    `nonfree-kmod-nvidia-lts` (580.178.04); Talos 1.15 moves its LTS driver to 620.x, so
    the GPU keeps the node on Talos 1.14.
  - CUDA 13 removed Pascal support. Immich's CUDA image uses CUDA 12.2.2 with cuDNN pinned
    to 9.10.2, the last cuDNN with Pascal support.
  - Community reports of cuDNN failures on Pascal cards are unresolved, so the GPU path is
    tested first and CPU is the fallback.
  - The GPU is kept while it works; when Talos 1.14 stops receiving updates, machine
    learning moves to CPU and Talos upgrades resume.
- **OpenCloud** for files (Go, no database, built-in identity provider).

## Alternatives

- **Official Bitwarden server**: heavier; Vaultwarden works with the same clients.
- **Nextcloud**: PHP.
- **Seafile**: needs MariaDB and stores files as chunks readable only by Seafile; the
  fallback for OpenCloud.
- **Immich on CPU or with machine learning off**: the fallback if the GPU path fails.
- **Collabora for documents**: deferred for memory.

## Consequences

- The GPU path pins Talos to 1.14 and ends when 1.14 stops receiving updates; moving
  machine learning to CPU lifts the pin.
- Immich's map tiles and version check are turned off.
