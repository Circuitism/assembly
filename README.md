# Assembly

A strict, evidence-oriented lifecycle registry for tracking whether recommendations from citizens' assemblies, participatory budgeting, and other participatory processes are acknowledged, accepted, modified, budgeted, implemented, evaluated, rejected, or allowed to disappear.

The project exists because deliberation is not self-executing. Evidence on participatory processes shows that implementation depends on cost, challenge to incumbent policy, administrative capacity, political support, process quality, and whether authorities must publicly respond. This repository provides a small protocol core and reference implementation for making that follow-through visible.

## What it does

- stores proposals in a machine-readable public registry;
- records lifecycle events with accountable actors, dates, rationale, evidence links, deadlines, and cost estimates;
- enforces explicit lifecycle transitions;
- derives current status and overdue state;
- links events through deterministic SHA-256 payload hashes, including correction annotations;
- rejects structurally invalid or incomplete registries;
- produces implementation-rate and overdue summaries, with implementation rate measured among actionable proposals rather than rejected or merely acknowledged items;

## What it does not do

- It does not prove that a proposal was meaningfully implemented merely because final policy text resembles it.
- It does not decide whether an authority should accept a recommendation.
- It does not replace human judgment, participant follow-up, qualitative evaluation, or independent audit.
- It does not publish participant personal data; public actors should be institutions or roles whenever possible.

## Lifecycle

```text
proposed
  → acknowledged
    → accepted / modified / rejected / withdrawn
      → budgeted / implementation_started / stalled
        → implemented
          → evaluated
```

Terminal states are `evaluated`, `rejected`, and `withdrawn`. `implemented` remains active until outcome evaluation is recorded. Active commitments become overdue when their latest implementation deadline passes before implementation.

## Quick start

Go is now the canonical implementation. The TypeScript implementation remains in the repository as an early prototype/reference.

```bash
go test ./...
go run ./cmd/tracker validate data/sample-registry.json
```

Create a new sample registry at a path that does not already exist. `init` refuses to overwrite existing registries:

```bash
go run ./cmd/tracker init data/new-registry.json
```

Validate it:

```bash
go run ./cmd/tracker validate data/new-registry.json
```

Append a lifecycle event:

```bash
cp data/sample-registry.json data/local-registry.json
go run ./cmd/tracker append data/local-registry.json data/example-event.json
```

Import a chronological JSON array of lifecycle events atomically through the operations interface or CLI:

```bash
go run ./cmd/tracker import data/local-registry.json events.json
```

Render the public dashboard:

```bash
go run ./cmd/tracker render data/sample-registry.json dashboard.html
```

Create an event-input template:

```bash
go run ./cmd/tracker template event.json
```

Publish a static public tracker directory containing `index.html` and `registry.json`:

```bash
go run ./cmd/tracker publish data/sample-registry.json public
```

Start a guided event-entry session:

```bash
go run ./cmd/tracker new-event data/sample-registry.json
```

Serve the tracker locally with live registry reloads:

```bash
cp data/sample-registry.json data/local-registry.json
go run ./cmd/tracker serve data/local-registry.json localhost:8080
```

Public reads require no authentication. The public dashboard remains at `GET /`; local registry operations are separated at `GET /operations` and restricted to loopback clients. On localhost, the operations interface can create actors, register proposals, record lifecycle events, correct events without rewriting history, import historical events, and update registry settings through HTML forms. Form writes are restricted to loopback clients when no development token is configured, and browser-originated requests must be same-origin to reduce cross-site form submission risk. Responses include restrictive security headers, and JSON/upload endpoints have request-size limits.

The JSON write endpoint is:

```text
POST /api/events
Authorization: Bearer <ASSEMBLY_DEV_WRITE_TOKEN>
```

Setting `ASSEMBLY_DEV_WRITE_TOKEN` protects API writes in local development. This is not a production authentication model; production authentication should use OIDC/SAML or passkeys with scoped role authorization, short-lived sessions, and administrative audit logging.

Summarize it:

```bash
go run ./cmd/tracker summarize data/sample-registry.json
```

The generated dashboard is deliberately minimal: gray tones, no decorative iconography, automatic light/dark mode with manual switching, centered responsive layout, status filtering, and no unnecessary visual chrome.

## Registry principles

1. **Public rationale is mandatory.** A silent status change is not accountability.
2. **Modification is visible.** Modified recommendations must carry a modification summary rather than pretending the original passed unchanged.
3. **Deadlines are explicit.** Accepted work without an implementation date can become invisible.
4. **Evidence is linked.** Events should cite resolutions, budgets, meeting minutes, procurement records, completion evidence, or evaluation reports. Budgeting, implementation, and evaluation claims require at least one evidence reference.
5. **Hashing is tamper-evidence, not truth.** The hash chain helps detect registry modification, but it cannot prove that the underlying evidence is accurate.
6. **Privacy outranks completeness.** Participant-identifying information should not be included unless there is explicit consent and a public-interest reason.

## Project status

This is an initial protocol core, not a production government platform. The next implementation layers should include:

- deployment hardening and hosted publishing guidance;
- CSV/JSON import workflows for clerks and civil-society auditors;
- proposal modification diffs;
- participant follow-up notifications;
- immutable publication or transparency-log integration;
- production role-based write access with public read access;
- multilingual accessibility;
- independent evaluation methodology.

## Repository layout

```text
cmd/tracker/        Go CLI entrypoint
internal/lifecycle/ lifecycle state machine, hashing, validation, summaries
internal/render/    minimalist static dashboard renderer
src/                original TypeScript prototype
test/               original TypeScript prototype tests
data/               generated sample registry and event examples
docs/               protocol notes and implementation guidance
```

## License

CC0-1.0 unless otherwise noted.
