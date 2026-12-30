# 0019. Calm layout for the patient portal

Status: accepted
Date: 2026-11-27

## Context

ADR 0013 sets the portal's colours but not its layout, type, spacing, or controls, so
each page would otherwise invent its own. Most patients will book from a phone. Three
directions were mocked up on the same "pick a time" screen, in both themes, using only
the ADR 0013 tokens: [preview canvas](https://claude.ai/artifact/7x1bdGzpyBgFzjCRYrxjWn).

## Decision

The patient portal uses direction A, "Calm": one quiet, centred column.

- **Page frame**: header, main, and footer share one centred column, at most 760px wide,
  with 24px side padding. The header holds the portal name on the left and the language
  and theme switches on the right; it wraps on narrow screens. A 1px `surface` line
  separates the header and footer from the main column.
- **Screen sizes**: one fluid layout, designed for the small screen first; a breakpoint is
  added only where the content needs one, never per device. In both themes and in both
  languages (French labels are longer), every page is tested at four widths, where it must
  not scroll sideways and must show all its content and controls:

  | Width | Stands for |
  |---|---|
  | 320px | The narrowest screen WCAG 2.1 AA covers ([Reflow](https://www.w3.org/WAI/WCAG21/Understanding/reflow.html)) |
  | 440px | The widest phone Chromium's device toolbar lists by default (iPhone 16 Pro Max) |
  | 768px | A tablet held upright (iPad Mini) |
  | 1280px | A desktop, the width of the preview |

- **Type**: the system font stack. Page heading 32px, weight 600; section heading 18px,
  weight 600; body 16px; secondary text 13 to 15px in `muted`.
- **Spacing**: steps of 8, 12, 16, 24, 32, and 48px. Sections in the main column sit
  32px apart.
- **Cards**: a group of related content sits on `surface` with 16px corners and 24px
  padding, without a border.
- **Controls**: every control is at least 44px tall and wide, with 12px corners. The main
  action is 48px tall, `primary` with `on-primary` text; a secondary action is
  transparent with a 1px `border` outline.
- **Choices** (days, times, theme): the picked choice is filled `primary`; an open choice
  is `available` with `primary` text; an unavailable choice has a dashed `border`
  outline, `muted` text, and a word that says why (for example "Closed").
- **Theme switch**: the three options sit together on `surface`; the picked one is filled
  `primary` like every other choice. The preview shows it on `bg`, which is too close to
  `surface` to see (WCAG 2.1 AA asks for 3:1 between control states).
- **Status messages** (for example a held time): `accent-soft` background, an icon, and
  text; never colour alone (ADR 0013).

## Alternatives

- **B, Warm**: a rose welcome band, large headings, and pill-shaped controls. The
  friendliest, but the band pushes the booking controls below the fold on a phone.
- **C, Structured**: an indigo top bar, booking steps, and a day list beside the times.
  Denser and closer to an app; a better fit for the admin portal than for patients.

## Consequences

- Shared templ components in `web/components/` carry these rules, so a page never sets
  its own colours, spacing, or corners.
- New components follow the preview's direction A artboard.
- The admin portal (epic 2) may choose differently in its own ADR.
