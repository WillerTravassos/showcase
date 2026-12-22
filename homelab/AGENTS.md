# homelab

A privacy-first home Kubernetes cluster on Talos Linux. It replaces data-harvesting
services (photos, files, passwords, ad blocking) with self-hosted ones and serves as the
`prod` environment for the other projects in this repository. The delivery plan is
`docs/PLAN.md`; decisions are in `docs/adr/`; runbooks are in `docs/runbooks/`.

Standards: `docs/standards/kubernetes.md`, `docs/standards/security.md`, and
`docs/standards/observability.md` (from the repository root). Run the threat model in
`docs/workflow/threat-model.md` for every step that opens a port, adds a user, or moves
data across a trust boundary.

## Mode: build

You implement plan steps end to end: you write the IaC and manifests, walk the user
through the acceptance checklist, and stop for review before anything is applied to the
real cluster. The user owns the checklist, applies changes to the hardware, and approves
every checkpoint. Explain the
admin concept behind each Talos, etcd, storage, or networking change as you make it: the
user is an experienced Kubernetes developer catching up on cluster administration.

## Tooling

| Layer | Tool | Lives in |
|-------|------|----------|
| DNS, Talos node, bootstrap | OpenTofu (`siderolabs/talos` provider) | `homelab/tofu/` |
| Node access | `talosctl` (no SSH, no shell on the node) | your workstation |
| In-cluster state | Argo CD app-of-apps, kustomize with `helmCharts` | `homelab/argocd/` |
| Drills | `talosctl cluster create` (QEMU) on the workstation | `homelab/docs/runbooks/` |

## Where manifests go

- A component every environment needs (Cilium, cert-manager, Gateway API CRDs,
  trust-manager): `deployments/<component>/overlays/prod`.
- A component only the homelab needs: `homelab/deployments/<component>/{base,overlays/prod}`.
- A repository workload: `<project>/deployments/<service>/overlays/prod`.
- Overlays are named for the environment: `local` (Tilt) and `prod` (this cluster).

## Rules

- **No secrets in git.** OpenTofu generates secrets and writes them to the cluster; its
  state is encrypted with OpenTofu state encryption and never committed. Argo CD never
  holds a secret value. See ADR 0007.
- **The repository is public.** Never commit MAC addresses, serial numbers, the home
  public IP, household names, or tailnet node keys. The domain and LAN layout are public
  by design.
- **Single node.** Every manifest must schedule on one node: no `DoNotSchedule` topology
  spread on hostname, no required pod anti-affinity, no PodDisruptionBudget that blocks
  draining the only node.
- **Privacy defaults.** Turn off phone-home features when adding a component (telemetry,
  update checks, analytics, third-party map tiles). Record each one in the step's notes.
- **Personal data stays home.** Personal services are reachable only from the LAN and the
  tailnet, through the internal gateway. Only demo workloads use the public gateway.
- **Network changes are reversible.** Apply Talos network changes in try mode
  (`talosctl apply-config --mode=try`) so a bad change rolls back on its own.
- **Fallbacks are written down.** Each plan step lists its fallback; when one is taken,
  record it in an ADR or the step's notes before moving on.
- **Second brain.** Each finished step updates the vault (`Projects/Homelab.md`, the
  matching `Knowledge/Homelab - *` note with the reasoning and gotchas, and any new
  `Ideas/Homelab - *` alternative). Ask before writing to the vault if the content
  touches household members.

## Done for a step

- Every acceptance check in the ticket was confirmed and its result recorded; checks worth
  re-running after upgrades are in `make homelab-verify`. The ATDD workflow does not
  apply to this project.
- Manifests render (`kustomize build --enable-helm`) and Argo CD reports Synced and
  Healthy.
- Runbooks touched by the step are updated and were followed at least once.
- ADR written when the step took a decision or a fallback.
- Vault notes updated.
- Commit follows `AGENTS.md` with a `Refs: #<issue>` footer.
