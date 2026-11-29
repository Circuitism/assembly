# Authentication and Authorization Design

## Core principle

Public accountability should not require public identity. Reading the registry, dashboard, evidence references, and audit data must be anonymous and unauthenticated by default. Authentication is only for actions that change or attest to registry state.

## Access zones

### Public read zone

No authentication:

- dashboard;
- proposal registry export;
- lifecycle event history;
- evidence links;
- validation summaries;
- integrity hashes;
- correction and implementation status.

### Steward write zone

Authentication required:

- register proposals;
- record acknowledgments;
- append lifecycle events on behalf of institutions;
- attach evidence;
- correct metadata through new correction events;
- publish signed registry snapshots.

### Auditor zone

Authentication optional but recommended:

- independently verify exported registries;
- submit signed audit attestations;
- flag contradictions or missing evidence;
- publish replicas or transparency proofs.

Auditors must not silently edit canonical lifecycle history.

## Authentication methods

### Municipal and institutional deployments

Prefer existing workforce identity:

- OpenID Connect;
- SAML where already required;
- institutional MFA;
- short-lived sessions;
- centralized account deprovisioning.

Assembly should not become another password database for government users.

### Small organizations and civic stewards

Prefer phishing-resistant authentication:

- passkeys/WebAuthn as the primary method;
- recovery codes held offline;
- email links only as a fallback for low-privilege deployments.

### Service-to-service access

Use scoped service credentials:

- OIDC client credentials where available;
- short-lived signed tokens;
- separate credentials for importer, publisher, replication, and audit jobs;
- no shared static API keys embedded in client-side code.

## Authorization model

Use role-based access control as the baseline, with jurisdiction and process scoping.

Suggested roles:

| Role | Permissions |
| --- | --- |
| viewer | anonymous public read access |
| clerk | register proposals, append routine lifecycle events, attach evidence |
| implementation authority | attest budgeted, started, implemented, or evaluated states within assigned scope |
| registry steward | manage actors, process configuration, publication, corrections |
| auditor | verify, mirror, annotate, and attest independent checks |
| administrator | configure deployment and credentials, without unlimited content-editing power |

Authorization should check:

- role;
- jurisdiction;
- public body;
- source process;
- assigned department;
- lifecycle transition being requested;
- whether the actor may attest that transition.

For example, a clerk may record that a department reported implementation, but only the authorized implementation authority should attest implementation completion unless the deployment explicitly assigns that power to the clerk.

## Separation of duties

Critical transitions should support dual control:

- acceptance requires executive or delegated authority;
- budget allocation requires budget authority;
- implementation completion requires implementing institution;
- evaluation requires evaluator or review body;
- correction of the public record requires steward review.

High-assurance deployments can require two independent attestations before a transition becomes publicly authoritative.

## Event integrity model

Authentication answers “who had access?” It does not answer “is this claim true?” The registry therefore needs three separate layers:

1. authenticated session or service credential;
2. authorized lifecycle transition;
3. evidence and public rationale supporting the claim.

Optional event signing can add a fourth layer: the institution signs the canonical event payload with a published key. This makes forged or altered events easier to detect across mirrors.

## Corrections and deletion

Canonical history must not be rewritten through normal operations. Correction events are implemented as hash-linked annotations that preserve the original claim, reference the corrected event, explain the correction, and do not advance lifecycle state.

Deletion should be limited to legally required privacy corrections and should still leave a non-sensitive tombstone indicating that a redaction occurred.

## Audit logging

Every privileged action should produce a tamper-evident administrative audit record:

- actor or service identity;
- role and scope;
- action;
- timestamp;
- affected proposal;
- event hash before and after;
- authentication method;
- source IP or service identifier where lawful and proportionate.

Audit logs should be append-only and independently exportable.

## Privacy requirements

- Do not require participants in assemblies or participatory budgeting to create accounts merely to view outcomes.
- Do not publish participant personal data in registry events.
- Prefer institutional actor identities over individual names.
- Minimize logged IP addresses and session metadata.
- Separate public accountability records from restricted administrative audit records.

## Future implementation order

1. read-only public server;
2. authenticated steward interface using OIDC or passkeys;
3. role- and jurisdiction-scoped write authorization;
4. dual-control high-stakes transitions;
5. signed event attestations;
6. transparency-log or independent mirror verification;
7. PostgreSQL row-level security for multi-jurisdiction deployments.

## Current implementation boundary

The Go server now separates public reads from writes:

- `GET /` is public;
- `GET /registry.json` is public;
- `GET /operations` serves the local operations console and is restricted to loopback clients;
- HTML form endpoints for actors, proposals, and lifecycle events are available to loopback clients when no development token is configured;
- browser-originated form writes must also present a same-origin `Origin` header and non-cross-site `Sec-Fetch-Site` metadata when those browser headers are present;
- responses include CSP, referrer, frame-ancestor, and content-type security headers;
- JSON writes are limited to 1 MB and event-import uploads to 10 MB;
- `POST /api/events` requires a bearer token when `ASSEMBLY_DEV_WRITE_TOKEN` is set;
- writes are serialized with a server mutex before validation, hash-chain extension, and registry persistence;
- registry writes use a temporary file followed by rename, reducing the risk of partially written JSON files.

`ASSEMBLY_DEV_WRITE_TOKEN` is explicitly a local development boundary, not the production authentication model. Production deployments should replace it with OIDC/SAML or passkey-authenticated sessions, scoped role claims, short-lived tokens, and administrative audit logging.
