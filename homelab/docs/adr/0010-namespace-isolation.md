# 0010. One cluster with namespace isolation

Status: accepted
Date: 2026-12-22

## Context

Public demo workloads and private personal services share one node. A second cluster or
VM would cost 2 to 3 GB of memory the laptop does not have.

## Decision

One cluster. Every namespace gets Pod Security `restricted` and a default-deny network
policy. Personal namespaces accept traffic only from the internal gateway. Demo namespaces
are the only ones the public gateway reaches, and their egress is restricted.

## Alternatives

- **Separate cluster or VM for demos**: real isolation, unaffordable on 16 GB.
- **Dedicated node pool for demos**: revisit when the mini PCs arrive.

## Consequences

- Accepted risk: a container escape from a demo pod reaches the node that holds personal
  data. Falco and egress alerts make such an escape visible.
