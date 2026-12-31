# 0021. Clinic selection is the first step of every booking flow

Status: accepted
Date: 2026-12-30

## Context

[ADR 0010](0010-booking-flow-dag.md) lets each clinic arrange its own booking flow, and a
booking session keeps the flow version it started with. It does not say how a patient
chooses the clinic. Choosing it is part of booking, yet until it is chosen there is no
clinic whose flow version the session could use.

## Decision

- **First step**: clinic selection is the single start of every flow version. Every other
  step depends on it, directly or through another step. An admin can neither move nor
  remove it.
- **Pinning**: a booking session records its flow version when the patient chooses the
  clinic, not when the session starts.
- **Another clinic**: a patient who goes back and chooses another clinic continues on the
  current flow version of that clinic.

The rest of ADR 0010 stands.

## Alternatives

- **Choose the clinic before the flow starts**: every session would have a version from its
  first moment, but the first screen of booking would sit outside the graph that orders
  the booking screens.
- **One flow for all clinics**: no version to look up, but a clinic could not arrange its
  own steps.

## Consequences

- `internal/dag` needs no special case: it already requires one start and every declared
  dependency satisfied.
- A session exists before its clinic, its flow version, and its hold are known, so its time
  to live cannot come from the hold alone. Story 4.2 sets it.
- When a hold expires, the start of booking is clinic selection.
