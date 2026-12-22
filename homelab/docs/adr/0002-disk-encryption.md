# 0002. Disk encryption sealed to the TPM

Status: accepted
Date: 2026-12-22

## Context

The laptop holds photos, files, and the household password vault. A burglary or a
discarded drive should not expose them. The node must still reboot unattended after a
power cut or an upgrade.

## Decision

Talos encrypts its system volumes with a key sealed to the TPM, using a SecureBoot image
from Talos Image Factory with keys enrolled in the BIOS. Data pools use ZFS native
encryption (details in ADR 0008).

Fallbacks, in order, each recorded as accepted risk:

1. If the BIOS cannot enrol custom SecureBoot keys: a non-SecureBoot image with the TPM
   key. Talos describes the TPM key as "strong, when used with SecureBoot", so this is
   weaker but still ties the key to the machine.
2. If the TPM is unusable too: a `nodeID` key ("derived from the node UUID").

## Alternatives

- **Static passphrase entered at boot**: secure, but every reboot needs someone at the
  laptop.
- **Network key server (KMS)**: needs another always-on machine.
- **No encryption**: rejected for personal data.

## Consequences

- Drives pulled from the laptop are unreadable.
- A stolen laptop that boots on its own still unlocks; the attacker then faces the Talos
  API (mutual TLS) and the network services, not a shell.
- The `nodeID` fallback only protects a drive moved to another machine and is weak.
- Source: https://docs.siderolabs.com/talos/v1.14/configure-your-talos-cluster/storage-and-disk-management/disk-encryption
