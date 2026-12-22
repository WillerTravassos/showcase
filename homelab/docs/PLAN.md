# Homelab plan

> Steps convert to tickets (`docs/workflow/tickets.md`) when work on them starts. Where
> this plan and `homelab/AGENTS.md` disagree, `AGENTS.md` wins.

## Goals

1. **Privacy**: replace services that monetize personal data (Google Photos, Drive,
   password managers, ad networks) with self-hosted ones, and make the homelab hard to
   break into or profile.
2. **A higher environment**: a real Kubernetes cluster where the projects in this
   repository (clinic-scheduler, online-pong, later ones) run as `prod` and can be tested
   from the internet.
3. **Most of the machine for workloads**: the platform stays lean so repository workloads
   get the bulk of the CPU and memory.
4. **Everything as code**: OpenTofu, Talos machine config, and Argo CD; manual steps are
   limited to booting a USB stick, BIOS settings, router settings, and account sign-ups.

## Hardware

| Item | Detail |
|------|--------|
| Node | ASUS ROG Strix GL502VS: Intel Core i7-6700HQ (4 cores, 8 threads), 16 GB RAM, 256 GB SSD, 1 TB HDD, NVIDIA GTX 1070 8 GB |
| Extra storage | Spare hard drives in a USB enclosure (count and sizes to be recorded in step 1) |
| Network | Wired gigabit Ethernet to a Bell Giga Hub on 3 Gbps fibre |
| Power | The laptop battery acts as a small UPS; no charge limit on Talos 1.14 (see step 3) |
| Workstation | Arch Linux laptop (62 GB RAM, KVM) for `talosctl`, OpenTofu, and drills |

## Decisions

| Area | Decision | ADR |
|------|----------|-----|
| Base layer | Talos Linux on bare metal, one node (control plane and worker); no hypervisor | 0001 |
| Multi-node practice | Throwaway QEMU clusters on the workstation (`talosctl cluster create`) | 0001 |
| Disk encryption | Talos system volumes sealed to the TPM with SecureBoot; fallback `nodeID` key | 0002 |
| Public entry | Bell port-forwards TCP 443 to a public gateway and one more TCP port to headscale; separate internal gateway; headscale in-cluster; Oracle Cloud free VM as fallback edge | 0003 |
| Domain and TLS | Free deSEC `dedyn.io` name, dynamic DNS, cert-manager DNS-01 wildcard certificates | 0004 |
| Ad blocking | Blocky served to tailnet devices through headscale DNS; Giga Hub left alone | 0005 |
| In-cluster delivery | Argo CD app-of-apps over kustomize `helmCharts`; overlays `local` and `prod` | 0006 |
| Secrets | None in git; OpenTofu generates them; state encrypted and kept off git | 0007 |
| Storage | ZFS mirror through the Talos extension, OpenEBS ZFS-LocalPV (finalized in step 7) | 0008 |
| Observability | Self-hosted Victoria stack, Falco, Hubble, ntfy, Healthchecks.io dead-man's switch | 0009 |
| Isolation | One cluster; personal and demo namespaces separated by policy | 0010 |
| Repository workloads | CI builds to GHCR, opens a bump PR on the `prod` overlay, Argo CD syncs | 0011 |
| Personal apps | Vaultwarden, Immich with GPU machine learning (CPU fallback), OpenCloud; no PHP services | 0012 |
| Talos version | 1.14.x while the GTX 1070 is in use: the last release with a Pascal-capable NVIDIA driver | 0012 |

## Layout

```
homelab/
├── AGENTS.md
├── docs/
│   ├── PLAN.md               # this file
│   ├── hardware.md           # step 1 findings (no serials, no MAC addresses)
│   ├── adr/
│   └── runbooks/             # break-glass, upgrades, etcd restore, backups
├── tofu/
│   ├── dns/                  # deSEC records
│   └── talos/                # Image Factory schematic, machine config, bootstrap
├── argocd/                   # root app-of-apps
└── deployments/<component>/{base,overlays/prod}

deployments/<component>/overlays/prod          # shared platform components
<project>/deployments/<service>/overlays/prod  # repository workloads
```

## Hostnames

- `*.int.<domain>`: personal services and admin UIs, internal gateway, LAN and tailnet
  only.
- `*.demo.<domain>`: repository workloads, public gateway.
- `hs.<domain>`: headscale, on its own LoadBalancer address and its own forwarded TCP port.

Wildcard certificates keep individual service names out of certificate transparency logs.

## Memory budget (16 GB)

| Consumer | Estimate |
|----------|----------|
| Talos, etcd, Kubernetes control plane | ~1.5 GB |
| Platform (Cilium, cert-manager, Argo CD, Blocky, headscale) | ~1.5 GB |
| Observability and detection | ~1 GB |
| ZFS ARC (capped) | 0.5 to 1 GB |
| Personal apps (Immich, OpenCloud, Vaultwarden) | ~3 GB |
| **Left for repository workloads** | **~8 GB** |

Estimates; step 8 replaces them with measured numbers.

## Steps

Each step lists its goal, scope, acceptance checks, fallbacks, and the vault notes it
feeds. Acceptance checks are a checklist confirmed by hand and recorded in the ticket;
the ones worth re-running after upgrades also go into `make homelab-verify`. The ATDD
workflow does not apply to this project. No personal data enters the cluster before
backups (step 7) and alerts (step 8) work.

### 1. Hardware check

**Goal**: know what the laptop and router support before writing any configuration.

**Scope**
- Boot an Arch live USB on the GL502VS and record: network interface and driver, disks
  by ID, watchdog (`ls /dev/watchdog*`, `wdctl`, `dmesg | grep -i tco`), battery charge
  limit (`/sys/class/power_supply/BAT0/charge_control_end_threshold`), SecureBoot setup
  mode and custom key enrolment in the BIOS, TPM 2.0 (Intel PTT) under `/sys/class/tpm`.
- Record the extra drives: count, sizes, HDD or SSD, enclosure model and whether it uses
  UAS.
- On the Giga Hub: confirm a public IPv4 address (no carrier-grade NAT), port forwarding,
  and whether the DHCP pool can be shrunk to free a static range.
- Write `homelab/docs/hardware.md` without serial numbers or MAC addresses.

**Acceptance checks**
- `hardware.md` answers every item above.
- Each fallback in steps 3 and 5 is marked as needed or not needed.

**Fallbacks**: if the Giga Hub pool cannot be shrunk, use DHCP reservations for the node
and pick LoadBalancer addresses outside the pool.

**Vault**: `Knowledge/Homelab - Talos bare metal vs hypervisor` (hardware facts).

### 2. Domain and OpenTofu foundation

**Goal**: a domain under code control and an OpenTofu setup whose state is safe to lose
sight of.

**Scope**
- Create the deSEC account and API token (manual), then manage the `dedyn.io` name and
  its records in `homelab/tofu/dns/`.
- OpenTofu state encryption (`pbkdf2` key provider, `aes_gcm` method, passphrase of at least 16
  characters); the passphrase lives in the
  password manager and on an offline copy. State stays in a gitignored directory on the
  workstation, with an encrypted copy in the backups from step 7.
- Add gitignore entries for state, plans, and generated `talosconfig` and `kubeconfig`.
- Make targets for plan and apply.

**Verify in this ticket**
- The `timofurrer/desec` provider (active as of 2026-03) installs from the OpenTofu registry.
- One of the two community cert-manager webhooks for deSEC (`irreleph4nt/cert-manager-webhook-desec-http`,
  last release for cert-manager 1.13; `kmorning/cert-manager-webhook-desec`) issues a staging certificate on
  the current cert-manager. Neither is official.

**Acceptance checks**
- `tofu plan` reports no changes after apply.
- The state file on disk is unreadable without the passphrase.
- `dig` returns the managed records from deSEC's name servers.

**Fallbacks**: if no maintained deSEC solver exists, delegate `_acme-challenge` with a
CNAME to an acme-dns instance (cert-manager supports acme-dns natively).

**Vault**: `Knowledge/Homelab - Network and exposure`, `Knowledge/Homelab - Security model`.

### 3. Talos on bare metal

**Goal**: a single Talos node, installed and managed entirely from the workstation.

**Scope**
- Pin Talos to 1.14.x (see step 10 and ADR 0012).
- `homelab/tofu/talos/`: Image Factory schematic (`intel-ucode`, `i915`, `zfs`),
  `talos_machine_secrets`, machine configuration, apply, bootstrap, and client config
  written to the workstation (never the repository).
- Machine config: static LAN IP, install disk by ID, control plane schedulable,
  KubePrism, CNI `none` and kube-proxy disabled (Cilium replaces both), a
  `WatchdogTimerConfig` document (`/dev/watchdog0`), system volumes encrypted with a TPM
  key.
- Battery charge limit: not possible on Talos 1.14 or 1.15. Their kernels are built
  without `CONFIG_ASUS_WMI`/`CONFIG_ASUS_NB_WMI` (siderolabs/pkgs `kernel/build/config-amd64`
  at tags v1.14.0 and v1.15.0); only the development branch adds them. Once a Talos
  release carries them (and if step 1 shows the GL502VS supports the threshold), set it
  with a `SysfsConfig` document.
- Privacy: time servers changed from the Talos default (`time.cloudflare.com`) to
  `time.nrc.ca` or `pool.ntp.org`; the Sidero-hosted discovery service
  (`discovery.talos.dev`, enabled by default, data encrypted before upload) turned off by
  removing every `DiscoveryServiceConfig` document.
- Install Cilium from `deployments/cilium/overlays/prod` during bootstrap (Argo CD adopts
  it in step 4). Talos-specific values: KubePrism API endpoint, kube-proxy replacement,
  cgroup and capability settings from the Talos Cilium guide.
- Runbook `homelab/docs/runbooks/break-glass.md`.
- `make homelab-verify` with its first check (`talosctl health`); later steps add theirs.
- The battery stays in as a UPS at full charge; a monthly visual check for swelling is a
  recurring vault task.

**Acceptance checks**
- `talosctl health` passes and `kubectl get nodes` shows the node Ready, both from the
  workstation.
- A deliberately wrong network change applied in try mode rolls back without anyone
  touching the laptop.
- `talosctl reboot` brings the node back without anyone touching the laptop.
- The system volumes report encryption with a TPM key.
- `talosctl get watchdogtimerstatus` shows the watchdog armed (or step 1 marked it
  unavailable).

**Fallbacks**
- SecureBoot key enrolment fails: non-SecureBoot image with the TPM key (Talos documents
  TPM keys as strong only with SecureBoot, so this is weaker); if the TPM is missing too, a
  `nodeID` key. Record the outcome in an ADR as accepted risk.
- Watchdog locked by the BIOS: run without it.
- No charge limit: battery kept, checked monthly; remove it if it swells.

**Vault**: `Knowledge/Homelab - Break-glass access`, `Knowledge/Homelab - Talos bare metal vs hypervisor`.

### 4. Platform

**Goal**: everything after bootstrap is reconciled from git.

**Scope**
- Argo CD (`homelab/deployments/argocd`) with the root app in `homelab/argocd/`, adopting
  Cilium.
- Cilium LB-IPAM pool and L2 announcements for a small LAN range.
- Gateway API CRDs (`deployments/gateway-api/overlays/prod`) and the `internal` Gateway
  on its own address; the `public` Gateway arrives in step 12.
- cert-manager (`deployments/cert-manager/overlays/prod`) with Let's Encrypt staging then
  production, DNS-01 wildcard certificates for `*.int` and `*.demo`.
- A local-path storage class on an SSD user volume for small state until step 7.
- Namespace baseline component: Pod Security `restricted`, default-deny network policy.
- Renovate for chart versions, images, Talos and Kubernetes versions, and OpenTofu
  providers.
- trust-manager gets a `prod` overlay only if a prod need appears.

**Acceptance checks**
- Every Argo CD application reports Synced and Healthy.
- `https://argocd.int.<domain>` answers from the LAN with a valid Let's Encrypt
  certificate.
- Deleting an Argo CD managed resource brings it back on its own.
- Nothing in the cluster is reachable from the internet (no port forward yet).

**Fallbacks**: none planned.

**Vault**: `Knowledge/Homelab - Delivery pipeline`, `Knowledge/Homelab - Network and exposure`.

### 5. Headscale and the tailnet

**Goal**: reach the cluster and personal services from anywhere, without exposing them.

**Scope**
- Headscale in-cluster on its own LoadBalancer address, terminating its own TLS with a
  cert-manager certificate; Tailscale's public DERP relays (they carry only encrypted
  WireGuard traffic). It does not share port 443 with the public gateway: Cilium marks a
  TLS passthrough listener and HTTPS listeners on the same port as conflicted and drops
  them (cilium/cilium#48269 and #47590; still reported on Cilium 1.20.5 in December 2026).
- Dynamic DNS job that keeps the deSEC record on the current home IP.
- Giga Hub port forward: one TCP port (for example 8443) to the headscale address. TCP 443
  stays closed until step 12 has a demo to serve. **No UDP port for online-pong yet: pong
  is not ready for release.** Add it when pong ships.
- Talos `tailscale` extension in the Image Factory schematic, configured by an
  `ExtensionServiceConfig` with `TS_AUTHKEY`, `TS_EXTRA_ARGS=--login-server=https://hs.<domain>:<port>`
  and `TS_ROUTES` (the LoadBalancer range as a subnet route).
- Headscale ACL policy in git: the owner reaches everything; household members reach
  Vaultwarden and DNS only.
- Clients: Arch workstation and Android.

**Acceptance checks**
- From a phone hotspot, the workstation runs `talosctl version` and `kubectl get nodes`
  over the tailnet.
- An external port scan of the home IP shows only the headscale port.
- A household test user cannot reach the Talos API or the Kubernetes API.

**Verify in this ticket**: the Giga Hub can forward an external port to a different
internal port; Tailscale clients log in with a login server URL that carries a port.

**Fallbacks**: headscale at home proves unworkable: move it to an Oracle Cloud Always Free
VM.

**Vault**: `Knowledge/Homelab - Break-glass access`, `Knowledge/Homelab - Network and exposure`.

### 6. Blocky and tailnet DNS

**Goal**: ad and tracker blocking on every tailnet device, at home or away.

**Scope**
- Blocky with two replicas on an internal LoadBalancer address (UDP and TCP 53).
- Blocklists and allowlists in git; upstream resolution over DNS-over-HTTPS to a privacy
  resolver so the ISP cannot read queries.
- Split DNS: `*.int.<domain>` answers with the internal gateway address.
- Headscale DNS points tailnet devices at Blocky.

**Acceptance checks**
- From a tailnet device, a known ad domain is blocked.
- `vault.int.<domain>` resolves to the internal gateway address.
- With one Blocky replica deleted, queries still answer.

**Fallbacks**: devices without a Tailscale client stay unfiltered until a router of our
own sits behind the Giga Hub (see the vault idea).

**Note**: Blocky logs every query (client IP, domain, answer) to stdout unless
`queryLog.type` is set: the zero value of its query log type is `console` (Blocky source,
`config/config_enum.go`, checked 2026-12-22). Stdout would flow into VictoriaLogs.

**Decision**: `queryLog.type: none`; only aggregate metrics (query counts, block rate) are
kept. `log.privacy: true` masks domains in Blocky's own log lines.

**Vault**: `Knowledge/Homelab - Network and exposure`.

### 7. Storage and backups

**Goal**: mirrored, checksummed storage and backups that have been restored at least once.

**Starts with its own grilling session** once step 1 has recorded the drives.

**Proposed scope**
- ZFS mirror on the extra drives through the Talos `zfs` extension (`zfs` kernel module
  listed in the machine config). The extension README creates the pool once from
  `kubectl debug --profile sysadmin node/<node>` with `chroot /host zpool create`, mounted
  under `/var`, then reboots the node. ZFS ARC capped through kernel module parameters
  (not documented for Talos: verify in this step).
- OpenEBS ZFS-LocalPV storage classes; ZFS native encryption.
- The internal 1 TB HDD as the on-site backup target.
- Nightly backups of volumes and databases; etcd snapshots through Talos API access from
  Kubernetes (`KubeTalosAPIAccessConfig` document in Talos 1.14, `os:etcd:backup` role,
  which exists in the Talos source though the docs only show `os:reader`).
- Weekly offsite copy to one of two USB drives, swapped at the offsite location every
  week; the copy runs from the workstation.

**Acceptance checks**
- A deleted test volume is restored from backup.
- An etcd snapshot restores on a QEMU drill cluster.
- Pulling one mirror drive leaves data readable and the pool reports degraded.

**Fallbacks**: if the Talos ZFS extension workflow proves unworkable, use Longhorn with
two replicas on separate disks.

**Vault**: `Knowledge/Homelab - Storage and backups`.

### 8. Observability and alerts

**Goal**: know when the homelab is unhealthy or behaving strangely, before personal data
arrives.

**Scope**
- VictoriaMetrics, vmalert, Alertmanager, VictoriaLogs, Grafana; 30-day retention; Grafana
  analytics off.
- Exporters: node-exporter (power supply, ZFS), smartctl-exporter, kube-state-metrics,
  Hubble metrics.
- Falco 0.44 or later with the `modern_ebpf` driver and its default rules.
- ntfy on the internal gateway, delivered to the Android app over the tailnet (the app
  uses Firebase only for ntfy.sh, never for self-hosted servers).
- Alertmanager `Watchdog` heartbeat to Healthchecks.io every 5 minutes (free plan: 20
  checks; confirm email alerts at sign-up).
- Alerts: SMART failures, pool degraded, disk nearly full, AC power lost, battery low,
  backup older than 26 hours, offsite drive not swapped in 8 days, certificate expiry,
  etcd and node health, crash loops, Falco rule hits, unexpected egress from personal
  namespaces, new headscale node registrations, connection spikes on the public gateway.

**Acceptance checks**
- Unplugging AC power raises an ntfy alert within 5 minutes.
- Opening a shell in a pod raises a Falco alert.
- Powering the node off makes Healthchecks.io send an email within 10 minutes.

**Fallbacks**: if Falco fails on the Talos kernel, use Tetragon with hand-written policies.

**Vault**: `Knowledge/Homelab - Security model`.

### 9. Vaultwarden

**Goal**: a household password manager that keeps working when the homelab is down.

**Scope**
- Vaultwarden on mirrored storage; sign-ups off; invitations only; admin token stored as
  an argon2 hash; admin panel reachable only by the owner's tailnet user.
- Household members join the tailnet; shared passwords live in an Organization.
- Bitwarden Chromium extension and Android app pointed at `vault.int.<domain>`.
- Migration from the current password store happens only after a restore drill.

**Verify in this ticket**: invitations without SMTP. The wiki says invited users can register
while sign-ups are off, but invite emails need SMTP and an issue thread reports no way to
restrict sign-ups to invited users without it; a later fix ("Fix invited user registration
without SMTP", #5712) may cover it. Fallback: open sign-ups for the onboarding window only, or
configure SMTP.

**Acceptance checks**
- A household member signs in from the Chromium extension and sees a shared item.
- A device off the tailnet cannot reach the vault.
- Vaultwarden restored from backup into a scratch namespace accepts a sign-in.

**Fallbacks**: none planned; clients keep an offline copy of the vault.

**Vault**: `Knowledge/Homelab - Security model`.

### 10. Immich with GPU

**Goal**: a Google Photos replacement whose machine learning runs on the GTX 1070, not the
CPU.

**Scope**
- Image Factory schematic gains `nonfree-kmod-nvidia-lts` and
  `nvidia-container-toolkit-lts` (driver 580.178.04 on Talos 1.14); NVIDIA kernel modules
  loaded; `nvidia` RuntimeClass and the NVIDIA device plugin. The `production` variant is
  595.x from Talos 1.13 on and does not support Pascal.
- Driver facts (checked 2026-12-22): NVIDIA's 580 branch is the last for Maxwell, Pascal,
  and Volta. Talos 1.15 moves its LTS driver to 620.x, so **no Talos release after 1.14
  ships a driver for the GTX 1070**. Renovate rules block Talos past 1.14 while the GPU is
  in use.
- Immich facts (checked 2026-12-22): the CUDA image is built on CUDA 12.2.2 with cuDNN
  pinned to 9.10.2 because "Pascal support was dropped in 9.11"; Immich requires compute
  capability 5.2 or higher (GTX 1070 is 6.1) and driver 545 or newer. CUDA 13 removed
  Pascal support, so Renovate blocks Immich images built on it.
- Community reports of `CUDNN_STATUS_EXECUTION_FAILED` and crashes on Pascal cards
  (GTX 1080 Ti, Tesla P4, GTX 1070) are unresolved: the first task of this step is a
  smart-search test on the GTX 1070.
- Immich server, machine learning on the GPU, Postgres with the vector extension Immich
  requires, library on ZFS.
- Privacy: map tiles and the version check turned off; egress from the namespace allowed
  only for the model download.

**Acceptance checks**
- `nvidia-smi` in a test pod lists the GTX 1070.
- A smart-search job runs with GPU utilization and CPU stays low.
- Hubble shows no egress from the Immich namespace after models are cached.

**Fallbacks**: machine learning on CPU, or turned off entirely (see the vault note). Moving
to CPU also lifts the Talos 1.14 pin.

**Vault**: `Knowledge/Homelab - Immich machine learning on and off`.

### 11. OpenCloud

**Goal**: a Google Drive replacement.

**Scope**
- OpenCloud with its built-in identity provider; data on ZFS; desktop and Android
  clients over the tailnet.
- Document editing (Collabora) stays deferred.

**Acceptance checks**
- A file uploaded from Android appears on the workstation client.
- Hubble shows no unexpected egress from the OpenCloud namespace.

**Fallbacks**: Seafile, if OpenCloud's storage or clients fall short.

**Vault**: `Knowledge/Homelab - Security model`.

### 12. Delivery of repository workloads

**Goal**: a merge to `master` reaches the homelab without the cluster trusting GitHub.

**Scope**
- One GitHub Actions workflow per project, triggered by path filters
  (`clinic-scheduler/**`, `online-pong/**`), so only the changed project builds.
- Images on GHCR as public packages, with OCI labels
  (`org.opencontainers.image.source`, `revision`, `version`) and a build provenance
  attestation. Tag scheme: semantic version plus commit SHA (ties into the Epic 1
  follow-up on versions).
- The workflow opens an auto-merging PR that sets the new tag in
  `<project>/deployments/<service>/overlays/prod`; Argo CD syncs it.
- The public gateway on its own LoadBalancer address, and the Giga Hub forward of TCP 443
  to it (opened here, not in step 5, so 443 stays closed until there is something to
  serve). clinic-scheduler served at `*.demo.<domain>`; online-pong stays off the public
  gateway until it is ready for release.

**Acceptance checks**
- A change under `clinic-scheduler/` builds only clinic-scheduler, publishes an attested
  image, opens the bump PR, and the new version runs on the homelab after merge.
- A change under `online-pong/` does not build clinic-scheduler.
- The cluster holds no GitHub credentials.

**Fallbacks**: none planned.

**Vault**: `Knowledge/Homelab - Delivery pipeline`.

### 13. Multi-node drill

Can start as soon as step 3 is done; it needs only the Talos machine configuration.

**Goal**: practise the cluster administration a single node cannot exercise.

**Scope**
- `talosctl cluster create` with the QEMU provisioner on the workstation: three control
  planes and one worker, using the same machine config patches as the homelab.
- Practise: cordon and drain, a rolling Talos upgrade, a Kubernetes upgrade, etcd
  snapshot and restore, replacing a control-plane node.
- Runbooks `upgrades.md` and `etcd-restore.md`.

**Acceptance checks**
- Each runbook was followed end to end on the drill cluster.
- The first real homelab upgrade follows the same runbook.

**Vault**: `Knowledge/Homelab - Talos bare metal vs hypervisor` (drills section).

### 14. Migration plan to mini PCs

**Goal**: a written, rehearsed path from one laptop to a three-node cluster.

**Scope**
- `homelab/docs/migration.md` and an ADR: hardware criteria (x86, 32 GB or more, two
  drives, TPM 2.0, Intel NIC, optional out-of-band management), how etcd grows from one
  member to three as control planes join, storage evolution, the laptop's future role,
  and the GPU's future role.

**Acceptance checks**
- The join procedure was rehearsed on the drill cluster.

**Vault**: `Projects/Homelab` (roadmap section).

### 15. Later

Ideas kept in the vault (`Ideas/Homelab - *`), not scheduled:

- Kargo once a second stage exists (a `staging` namespace or the mini-PC cluster);
  Argo CD Image Updater as the lighter alternative.
- Collabora for document editing in OpenCloud.
- Single sign-on (Pocket ID or Kanidm).
- JetKVM or PiKVM for remote console and power.
- A router of our own behind the Giga Hub for LAN-wide ad blocking.
- online-pong public UDP port when pong is ready for release.

## Tickets

Steps are published as GitHub issues labelled `homelab` and `homelab-epic-1` to
`homelab-epic-5`; large steps are split into several issues. The issues carry the
blocking order.

## Open questions

- Drive count and sizes (step 1).
- Whether the BIOS or embedded controller keeps a charge limit set earlier from Windows
  (ASUS battery health charging); step 1 checks it.

## Hardware facts to confirm in step 1

No online source covers the GL502VS for these, so step 1 checks them on the machine:
watchdog not locked by the BIOS, battery charge limit support (needed once Talos ships the
ASUS driver), TPM 2.0 (Intel PTT), and SecureBoot custom key enrolment.
