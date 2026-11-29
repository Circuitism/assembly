# Protocol Notes

## Design intent

The registry separates three questions that are often collapsed:

1. What did participants propose?
2. How did the authority respond?
3. What actually happened afterward?

A proposal can be accepted sincerely, accepted symbolically, modified into something weaker, budgeted but never implemented, implemented partially, or implemented and evaluated. The lifecycle therefore preserves modification, budget, implementation, and evaluation as distinct public facts.

Every proposal must begin with a `proposed` genesis event. Lifecycle events must be chronological within each proposal. Backfilled historical entries should therefore be imported in occurrence order.

Implementation accountability distinguishes current overdue states from work completed after its public deadline. A terminal `implemented` or `evaluated` state therefore does not erase evidence that implementation occurred late.

Post-acceptance modification is representable because implementation agreements often change after acceptance. Active lifecycle states may transition to `modified`, and every modification requires a public summary of what changed.

## Corrections

Corrections are hash-linked events that reference a prior event through `correctsEventId`. A correction must explain the correction in `correctionSummary`, must use the same lifecycle status as the event it corrects, and does not advance the lifecycle state machine. The original event remains visible; the correction annotates the public record rather than rewriting canonical history.

Corrections are annotations, not silent replacement of derived state. Consumers should display both the original event and its correction. A future protocol revision may add machine-readable field-level correction masks for automated state resolution.

## Evidence model

Every lifecycle event requires a public rationale. Evidence references are optional for low-stakes administrative transitions but required for `budgeted`, `implemented`, and `evaluated` claims. Evidence should be concrete: resolutions, minutes, budgets, procurement records, implementation photographs or inspection reports only when privacy-safe, independent evaluations, and participant follow-up records.

Textual congruence alone is insufficient. Authorities may already support a proposal or may adopt only convenient language. Evaluation should compare prior policy, cost, scope, timing, distributive effect, and participant judgment.

## Security and integrity

The hash chain is SHA-256 over the Go implementation's deterministic event-payload encoding. Cross-language canonicalization still requires an explicit canonical JSON specification. It makes silent rewriting easier to detect when registries or snapshots are replicated. It is not a blockchain and does not make false claims true. Public transparency logs, signed releases, or independent mirroring can be added later.

## Privacy model

Prefer institutional actors over named individuals. Do not include participant addresses, demographic attributes, health data, immigration status, or deliberation transcripts without explicit consent and minimization review. Public accountability should expose power, not vulnerable participants.

## Known limitations

- corrections are hash-linked annotations, but field-level automatic state resolution is not implemented yet;
- no multi-writer concurrency model yet;
- no cryptographic signatures or transparency log yet;
- no jurisdiction-specific legal records integration yet;
- implementation-rate metrics do not measure quality, equity, or durability.
