# 0020. The web package localizes

Status: accepted
Date: 2026-12-30

## Context

[ADR 0002](0002-mvc-with-view-models.md) has the `ingress` handler build view models that are already localized. The
first page with dates showed the cost: Go code in `ingress` picked the words of each day
and fixed their order, while the words themselves lived in `web/locales`. A change to one
sentence touched two places, and a language could not order a date its own way.

## Decision

Everything a patient reads is localized in a portal's `web/` folder:

- `web/locales/*.toml` holds every word, and the order of the parts of a date.
- A templ component takes an `*i18n.Localizer` as its first argument and prints messages
  by ID with `components.Message`.
- A view model holds plain values (a `time.Time`, a status, a name), never localized text.
- `ingress` only picks the language of a request (cookie, then `Accept-Language`) and
  passes the localizer on. It renders a page in full before answering, so a missing
  message answers 500 and never half a page.

The rest of ADR 0002 stands.

## Alternatives

- **Localize in `ingress`** (ADR 0002): templates only print strings, but localization is
  split between two layers.
- **Localizer in the request context**: shorter component signatures, but a component's
  need for it is hidden until it renders.

## Consequences

- Rendering can fail on a missing message. A test compares the keys of the English and
  French files, and another renders every weekday and month in both.
- Message IDs built from a value (`Weekday` plus the weekday's name) are not found by a
  text search for the whole ID.
