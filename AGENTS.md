# AGENTS.md

Standing rules for any agent working in this repository. Each project folder has its own
`AGENTS.md` that adds project rules and names the agent's role there (learning or build
mode). Read it before touching that project.

## Repository map

| Project            | Language | Mode     | Standards                                                  |
|--------------------|----------|----------|------------------------------------------------------------|
| `online-pong/`     | Rust     | learning | `docs/standards/rust.md`, `rust-package-structure.md`      |
| `clinic-scheduler/`| Go       | build    | `docs/standards/go.md`, `go-package-structure.md`          |
| `homelab/`         | OpenTofu, YAML | build | `docs/standards/kubernetes.md`, `security.md`, `observability.md` |

Shared local infrastructure (Tilt shell, otel-lgtm, namespaces, the local certificate
authority) lives in `tilt/`. Cluster platform components that every environment needs
(Gateway API CRDs, Cilium, cert-manager, trust-manager) live in
`deployments/<component>/`; components only the homelab cluster needs live in
`homelab/deployments/<component>/`. Overlays are named for the environment: `local` (Tilt)
and `prod` (the homelab). Their Helm charts render through kustomize `helmCharts`; each
overlay pins the chart and holds its values, since chart values do not merge from a base
into an overlay.
`make help` lists every command. CI runs the same make targets, so a green local run is a
green CI run.

## Ask, never assume

When a requirement, file placement, name, or behaviour is unclear, ask the user before
writing code. Offer a recommended answer with the question.

## Standards to load

Load the matching standard before writing or reviewing code in that language:

- **Go**: `docs/standards/go.md` and `docs/standards/go-package-structure.md`.
- **Rust**: `docs/standards/rust.md` and `docs/standards/rust-package-structure.md`.
- **TypeScript**: `docs/standards/typescript.md`.
- **k6 tests**: `docs/standards/k6.md`.
- **Logs, traces, metrics**: `docs/standards/observability.md`.
- **Services and their manifests** (shutdown, probes): `docs/standards/kubernetes.md`.
- **Security**: `docs/standards/security.md` applies to all code. Run the threat model in
  `docs/workflow/threat-model.md` whenever a change touches a trust boundary.

## Workflow

- **Active workflow**: `docs/workflow/atdd.md` (acceptance test-driven development). Read
  it before starting any ticket.
- **Writing tickets**: `docs/workflow/tickets.md`.
- **Recording a decision** (costly to reverse, or chosen between real alternatives):
  `docs/workflow/adr.md`.
- One ticket per branch, named `<project>/<issue-number>-<slug>`, and one pull request per
  ticket. The user pushes every branch and opens every pull request; agents provide the
  title and description. Ask before creating a GitHub issue.

## Testing

Tests are executable specifications of behaviour. Each behaviour has a test for the happy
path and one for each failure path it handles. Coverage is a by-product, never a target.

- **Tiers by directory**, never by build tags:
  - **unit**: next to the code, no infrastructure. For self-contained packages or crates
    that can be black-boxed.
  - **integration**: talks to infrastructure that Tilt runs (database, broker).
  - **acceptance**: drives the deployed system end to end through its public protocol.
- Integration and acceptance tests carry most of the weight.
- Fakes come from a library (mockery for Go, mockall for Rust), only at system boundaries
  (ports to external systems, time, randomness). Code you own is exercised for real.
- Test code follows the same standards and linters as production code.
- An approved acceptance test is a contract. If one looks wrong, stop and ask; editing,
  skipping, or deleting it needs the user's approval.

## Code layout

Applies to code in every language. Each language standard says which rules its formatter
and linter enforce and which are left to the reviewer.

- Statements of the same kind that belong together form a group with no blank line
  inside it: consecutive declarations, consecutive assignments, consecutive calls.
- A blank line separates one group from the next, and sets apart any statement that is
  not part of a group (a block such as `if`, `for`, or `switch`; a `return`).
- A call or signature that does not fit in 120 columns puts every argument on its own
  line, the first one included, with a trailing comma where the language allows it and
  the closing bracket on its own line.
- A call or signature that fits in 120 columns stays on one line; never wrap it by hand.

## Comments

Comments describe what the code does, how to use it, or the constraint it obeys (a
protocol, a specification, a business rule). Write them for a reader who has only the code.

- The development story stays out of comments: no "I chose", "previously", "now we",
  "fixed", or "as discussed". Rationale goes in the commit message or an ADR.
- Allowed: a short note naming what a construct replaces (for example, "replaces the
  manual index loop").
- Technical terms get a plain-language gloss in parentheses the first time they appear in
  a comment, for example "idempotent (safe to repeat)".
- Comment only what the code cannot say itself. Language standards add doc comment rules.

## Prose

Applies to comments, docs, commit messages, tickets, and pull requests:

- Canadian spelling (behaviour, colour, licence as a noun, initialize). Identifiers use
  the ecosystem's US spelling (`Color`, `Initialize`).
- Use commas, colons, parentheses, or separate sentences where an em dash might go. The em
  dash character never appears.

## Commit messages

The user makes every commit. Agents never run `git commit` or stage files: show the
proposed title, body, and files for each commit, then leave the changes in the working
tree.

Three parts, in order:

1. **Subject**: `type(scope): summary`, for example `feat(clinic-scheduler): book an
   appointment`. Scope is the project or crate.
2. **Goal paragraph**: what the change does and why it exists. Motivation, not a file list.
3. **Change list**: bullets of the actual changes, each at most 180 characters. Ask before
   going longer.

End with a `Refs: #<issue>` footer when a ticket exists.

```
fix(multiplayer-server): close idle sessions after the timeout

Idle sessions held their UDP sockets forever, so a busy node ran out of ports after a
few hours of matchmaking churn.

- Close sessions with no input for SESSION_IDLE_TIMEOUT (default 60s) and release their sockets
- Emit a session.closed span event with the close reason

Refs: #42
```
