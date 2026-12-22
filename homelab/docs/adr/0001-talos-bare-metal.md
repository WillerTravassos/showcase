# 0001. Talos Linux on bare metal, one node

Status: accepted
Date: 2026-12-22

## Context

The homelab starts on one laptop (4 cores, 16 GB RAM) and should move to three mini PCs
later. Goals: leave most of the machine to workloads, keep the attack surface small,
manage everything as code, and learn Kubernetes administration. A hypervisor host would
add virtual nodes for practice and a place for services outside the cluster, at the cost
of a second operating system to patch and less memory for workloads.

## Decision

Talos Linux runs directly on the laptop as a single node that is both control plane and
worker. There is no hypervisor and no host operating system. The node is managed only
through the Talos API (`talosctl`) and OpenTofu (`siderolabs/talos` provider). Multi-node
administration is practised on throwaway QEMU clusters on the workstation
(`talosctl cluster create`).

## Alternatives

- **Debian + Incus + Talos VM**: about 1.5 GB less for workloads, a mutable host to patch,
  preseed and Ansible on top of OpenTofu. Lost on overhead and surface.
- **NixOS + Incus + Talos VM**: declarative host with atomic rollback and first-class ZFS;
  the runner-up. Lost because it still runs two operating systems and differs from the
  bare-metal end state.
- **Arch + Incus**: a rolling release on an unattended server breaks too often.
- **Proxmox**: heavier host and a web UI on the LAN; nothing it offers is needed with IaC.
- **IncusOS**: immutable and API-only, but young, needs SecureBoot and TPM, and probably
  cannot set the battery charge limit.
- **Ubuntu + k3s**: SSH, package patching, and a mutable OS work against the security goal.
- **Three control-plane VMs on the laptop**: three times the control-plane memory and
  three etcd members competing for one SSD, with no real high availability since one
  laptop failure stops them all.

## Consequences

- About 14 GB is left for pods instead of about 12.5 GB with a hypervisor.
- The GTX 1070 is usable without PCI passthrough.
- Migration to mini PCs means joining control planes; etcd grows from one member to three.
- Upgrades reboot the only node, so everything is down for a few minutes.
- Manifests must schedule on one node (no hard multi-node spread rules).
- Headscale, ntfy, and the public entry run in-cluster, so a broken cluster means no remote
  access until on the LAN (see ADR 0003).
