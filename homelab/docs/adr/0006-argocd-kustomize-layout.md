# 0006. Argo CD over kustomize, overlays named local and prod

Status: accepted
Date: 2026-12-22

## Context

The repository already renders Helm charts through kustomize `helmCharts`, with `local`
overlays used by Tilt. The homelab needs a reconciler and a place for its manifests that
keeps the existing layout.

## Decision

Argo CD runs an app-of-apps from `homelab/argocd/`, building kustomize with Helm enabled.

- A component every environment needs: `deployments/<component>/overlays/prod`.
- A component only the homelab needs: `homelab/deployments/<component>/{base,overlays/prod}`.
- A repository workload: `<project>/deployments/<service>/overlays/prod`.

Overlays are named for the environment: `local` (Tilt) and `prod` (the homelab).

## Alternatives

- **Flux**: lighter, but its kustomize-controller does not run the `helmCharts` generator,
  so every chart would become a HelmRelease.
- **Moving every manifest under `homelab/`**: considered and dropped; it would split each
  project's manifests from its code.
- **Overlay named `homelab`**: reads as `homelab/deployments/.../overlays/homelab`.

## Consequences

- Argo CD costs about 0.5 to 1 GB of memory.
- The UI is served on the internal gateway only.
