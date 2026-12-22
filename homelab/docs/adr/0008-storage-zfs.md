# 0008. ZFS mirror through the Talos extension

Status: proposed
Date: 2026-12-22

## Context

Photos and files need protection against a failed drive and silent corruption. The spare
drives are of unknown sizes and connect over USB. Talos has no shell and no software
RAID of its own. Plan step 7 settles the details once the drives are known.

## Decision

Proposed: a ZFS mirror on the spare drives through the Talos `zfs` extension, created once
by a privileged job, with OpenEBS ZFS-LocalPV providing volumes, ZFS native encryption,
and the ZFS ARC capped through module parameters. The internal 1 TB HDD becomes the
on-site backup target.

## Alternatives

- **Btrfs on a hypervisor host**: VM disk images on btrfs are stored with copy-on-write
  off, which also turns off btrfs checksums, so a mirror could not detect corruption in
  them (https://linuxcontainers.org/incus/docs/main/reference/storage_btrfs). Moot once
  the hypervisor was dropped (ADR 0001).
- **Longhorn with two replicas on separate disks**: the fallback; heavier and without
  ZFS-grade checksums.
- **Local-path volumes with backups only**: no protection between backups.

## Consequences

- A ZFS mirror is limited to the smallest drive.
- The ARC costs 0.5 to 1 GB of memory.
- Pool creation and repair happen through privileged jobs, not a shell.
