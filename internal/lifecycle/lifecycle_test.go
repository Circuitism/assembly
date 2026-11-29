package lifecycle

import (
	"testing"
	"time"
)

func testRegistry(t *testing.T) Registry {
	t.Helper()
	r := Registry{SchemaVersion: "0.1.0", Jurisdiction: "Example City", PublicBody: "Example Council", Actors: []Actor{{ID: "clerk", Name: "Clerk", Role: "steward"}}, Proposals: []Proposal{{ID: "p1", Title: "Crossings", Summary: "Safe crossings", SourceProcess: "PB", SubmittedAt: "2026-01-01T00:00:00Z"}}}
	genesis, err := AppendEvent(r, Event{ID: "e0", ProposalID: "p1", Status: Proposed, OccurredAt: "2026-01-01T00:00:00Z", ActorID: "clerk", Rationale: "Registered."})
	if err != nil {
		t.Fatal(err)
	}
	r.Events = append(r.Events, genesis)
	e, err := AppendEvent(r, Event{ID: "e1", ProposalID: "p1", Status: Acknowledged, OccurredAt: "2026-01-02T00:00:00Z", ActorID: "clerk", Rationale: "Received."})
	if err != nil {
		t.Fatal(err)
	}
	r.Events = append(r.Events, e)
	return r
}

func TestLifecycleValidation(t *testing.T) {
	r := testRegistry(t)
	if err := Validate(r); err != nil {
		t.Fatal(err)
	}
}

func TestAcknowledgedCannotBeGenesis(t *testing.T) {
	r := Registry{SchemaVersion: "0.1.0", Jurisdiction: "Example City", PublicBody: "Example Council", Actors: []Actor{{ID: "clerk", Name: "Clerk", Role: "steward"}}, Proposals: []Proposal{{ID: "p1", Title: "Crossings", Summary: "Safe crossings", SourceProcess: "PB", SubmittedAt: "2026-01-01T00:00:00Z"}}}
	_, err := AppendEvent(r, Event{ID: "e1", ProposalID: "p1", Status: Acknowledged, OccurredAt: "2026-01-02T00:00:00Z", ActorID: "clerk", Rationale: "Received."})
	if err == nil {
		t.Fatal("expected acknowledged genesis event to be rejected")
	}
}

func TestModifiedRequiresSummary(t *testing.T) {
	r := testRegistry(t)
	_, err := AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Modified, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Changed."})
	if err == nil {
		t.Fatal("expected modified event without a summary to be rejected")
	}
}

func TestBackwardEventIsRejected(t *testing.T) {
	r := testRegistry(t)
	_, err := AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-01-01T12:00:00Z", ActorID: "clerk", Rationale: "Accepted before acknowledgment."})
	if err == nil {
		t.Fatal("expected backward-dated event to be rejected")
	}
}

func TestInvalidTransition(t *testing.T) {
	r := testRegistry(t)
	_, err := AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Implemented, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Skip."})
	if err == nil {
		t.Fatal("expected invalid transition")
	}
}

func TestEvidenceRequiredForImplementationClaim(t *testing.T) {
	r := testRegistry(t)
	accepted, err := AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Accepted."})
	if err != nil {
		t.Fatal(err)
	}
	r.Events = append(r.Events, accepted)
	budgeted, err := AppendEvent(r, Event{ID: "e3", ProposalID: "p1", Status: Budgeted, OccurredAt: "2026-01-04T00:00:00Z", ActorID: "clerk", Rationale: "Budgeted.", EvidenceRefs: []EvidenceRef{{Label: "Budget", URL: "https://example.org/budget"}}})
	if err != nil {
		t.Fatal(err)
	}
	r.Events = append(r.Events, budgeted)
	started, err := AppendEvent(r, Event{ID: "e4", ProposalID: "p1", Status: ImplementationStarted, OccurredAt: "2026-01-05T00:00:00Z", ActorID: "clerk", Rationale: "Started."})
	if err != nil {
		t.Fatal(err)
	}
	r.Events = append(r.Events, started)
	_, err = AppendEvent(r, Event{ID: "e5", ProposalID: "p1", Status: Implemented, OccurredAt: "2026-01-06T00:00:00Z", ActorID: "clerk", Rationale: "Implemented."})
	if err == nil {
		t.Fatal("expected implementation claim without evidence to be rejected")
	}
}

func TestOverdue(t *testing.T) {
	r := testRegistry(t)
	e, err := AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Accepted.", ImplementationDeadline: "2026-02-01T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	r.Events = append(r.Events, e)
	now, _ := time.Parse(time.RFC3339, "2026-03-01T00:00:00Z")
	if !DeriveState(r, "p1", now).Overdue {
		t.Fatal("expected overdue state")
	}
}

func TestImplementationRateUsesActionableProposals(t *testing.T) {
	r := Registry{SchemaVersion: "0.1.0", Jurisdiction: "Example City", PublicBody: "Example Council", Actors: []Actor{{ID: "clerk", Name: "Clerk", Role: "steward"}}, Proposals: []Proposal{{ID: "p1", Title: "Implemented", SourceProcess: "PB", SubmittedAt: "2026-01-01T00:00:00Z"}, {ID: "p2", Title: "Rejected", SourceProcess: "PB", SubmittedAt: "2026-01-01T00:00:00Z"}}}
	for _, input := range []Event{
		{ID: "p1-e0", ProposalID: "p1", Status: Proposed, OccurredAt: "2026-01-01T00:00:00Z", ActorID: "clerk", Rationale: "Registered."},
		{ID: "p1-e1", ProposalID: "p1", Status: Acknowledged, OccurredAt: "2026-01-02T00:00:00Z", ActorID: "clerk", Rationale: "Received."},
		{ID: "p1-e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Accepted."},
		{ID: "p1-e3", ProposalID: "p1", Status: Budgeted, OccurredAt: "2026-01-04T00:00:00Z", ActorID: "clerk", Rationale: "Budgeted.", EvidenceRefs: []EvidenceRef{{Label: "Budget", URL: "https://example.org/budget"}}},
		{ID: "p1-e4", ProposalID: "p1", Status: ImplementationStarted, OccurredAt: "2026-01-05T00:00:00Z", ActorID: "clerk", Rationale: "Started."},
		{ID: "p1-e5", ProposalID: "p1", Status: Implemented, OccurredAt: "2026-01-06T00:00:00Z", ActorID: "clerk", Rationale: "Implemented.", EvidenceRefs: []EvidenceRef{{Label: "Completion", URL: "https://example.org/complete"}}},
		{ID: "p2-e0", ProposalID: "p2", Status: Proposed, OccurredAt: "2026-01-01T00:00:00Z", ActorID: "clerk", Rationale: "Registered."},
		{ID: "p2-e1", ProposalID: "p2", Status: Acknowledged, OccurredAt: "2026-01-02T00:00:00Z", ActorID: "clerk", Rationale: "Received."},
		{ID: "p2-e2", ProposalID: "p2", Status: Rejected, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Rejected."},
	} {
		event, err := AppendEvent(r, input)
		if err != nil {
			t.Fatal(err)
		}
		r.Events = append(r.Events, event)
	}
	summary := Summarize(r, time.Now())
	if summary.ImplementationRate != 1 {
		t.Fatalf("expected rejected proposals to be excluded from implementation rate, got %f", summary.ImplementationRate)
	}
}

func TestProposalWithoutGenesisIsInvalid(t *testing.T) {
	r := Registry{SchemaVersion: "0.1.0", Jurisdiction: "Example City", PublicBody: "Example Council", Actors: []Actor{{ID: "clerk", Name: "Clerk", Role: "steward"}}, Proposals: []Proposal{{ID: "p1", Title: "Crossings", Summary: "Safe crossings", SourceProcess: "PB", SubmittedAt: "2026-01-01T00:00:00Z"}}}
	if err := Validate(r); err == nil {
		t.Fatal("expected proposal without a genesis event to be invalid")
	}
}

func TestDeadlineCannotPrecedeEvent(t *testing.T) {
	r := testRegistry(t)
	_, err := AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-02-01T00:00:00Z", ActorID: "clerk", Rationale: "Accepted.", ImplementationDeadline: "2026-01-15T00:00:00Z"})
	if err == nil {
		t.Fatal("expected implementation deadline before occurredAt to be rejected")
	}
}

func TestCompletedLateIsDerived(t *testing.T) {
	r := testRegistry(t)
	inputs := []Event{
		{ID: "e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Accepted.", ImplementationDeadline: "2026-02-01T00:00:00Z"},
		{ID: "e3", ProposalID: "p1", Status: ImplementationStarted, OccurredAt: "2026-01-10T00:00:00Z", ActorID: "clerk", Rationale: "Started."},
		{ID: "e4", ProposalID: "p1", Status: Implemented, OccurredAt: "2026-02-15T00:00:00Z", ActorID: "clerk", Rationale: "Implemented.", EvidenceRefs: []EvidenceRef{{Label: "Completion", URL: "https://example.org/complete"}}},
	}
	for _, input := range inputs {
		event, err := AppendEvent(r, input)
		if err != nil {
			t.Fatal(err)
		}
		r.Events = append(r.Events, event)
	}
	state := DeriveState(r, "p1", time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	if state.Overdue {
		t.Fatal("completed proposal should not be currently overdue")
	}
	if !state.CompletedLate {
		t.Fatal("expected implementation after the deadline to be marked completed late")
	}
}

func TestLifecycleFieldsAreStatusSpecific(t *testing.T) {
	r := testRegistry(t)
	_, err := AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Accepted.", ModificationSummary: "Unrelated modification text"})
	if err == nil {
		t.Fatal("expected modification summary outside a modified event to be rejected")
	}
	_, err = AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Accepted.", ImplementationDeadline: "2026-02-01T00:00:00Z"})
	if err != nil {
		t.Fatalf("expected deadline on accepted event to be valid, got %v", err)
	}
	_, err = AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Rejected, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Rejected.", ImplementationDeadline: "2026-02-01T00:00:00Z"})
	if err == nil {
		t.Fatal("expected deadline on rejected event to be rejected")
	}
}

func TestAcceptedProposalCanBeModified(t *testing.T) {
	r := testRegistry(t)
	accepted, err := AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Accepted."})
	if err != nil {
		t.Fatal(err)
	}
	r.Events = append(r.Events, accepted)
	_, err = AppendEvent(r, Event{ID: "e3", ProposalID: "p1", Status: Modified, OccurredAt: "2026-01-04T00:00:00Z", ActorID: "clerk", Rationale: "The implementation scope changed.", ModificationSummary: "Reduced the first phase to two priority crossings."})
	if err != nil {
		t.Fatalf("expected accepted proposal to be publicly modifiable, got %v", err)
	}
}

func TestCorrectionDoesNotAdvanceLifecycle(t *testing.T) {
	r := testRegistry(t)
	accepted, err := AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Accepted."})
	if err != nil {
		t.Fatal(err)
	}
	r.Events = append(r.Events, accepted)
	correction, err := AppendEvent(r, Event{ID: "e3", ProposalID: "p1", Status: Acknowledged, OccurredAt: "2026-01-04T00:00:00Z", ActorID: "clerk", Rationale: "Corrected acknowledgment rationale.", CorrectsEventID: "e1", CorrectionSummary: "The original acknowledgment omitted the responsible office."})
	if err != nil {
		t.Fatal(err)
	}
	r.Events = append(r.Events, correction)
	if CurrentStatus(r, "p1") != Accepted {
		t.Fatalf("expected correction to leave lifecycle status unchanged, got %s", CurrentStatus(r, "p1"))
	}
	_, err = AppendEvent(r, Event{ID: "e4", ProposalID: "p1", Status: Budgeted, OccurredAt: "2026-01-05T00:00:00Z", ActorID: "clerk", Rationale: "Budgeted.", EvidenceRefs: []EvidenceRef{{Label: "Budget", URL: "https://example.org/budget"}}})
	if err != nil {
		t.Fatalf("expected lifecycle transition after correction to use corrected chain state, got %v", err)
	}
	if err := Validate(r); err != nil {
		t.Fatalf("expected correction chain to validate, got %v", err)
	}
}

func TestCorrectionValidation(t *testing.T) {
	r := testRegistry(t)
	_, err := AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Acknowledged, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Corrected.", CorrectsEventID: "e1"})
	if err == nil {
		t.Fatal("expected correction without a correction summary to be rejected")
	}
	_, err = AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Acknowledged, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Corrected.", CorrectsEventID: "missing", CorrectionSummary: "Missing target."})
	if err == nil {
		t.Fatal("expected correction with a missing target to be rejected")
	}
	_, err = AppendEvent(r, Event{ID: "e2", ProposalID: "p1", Status: Accepted, OccurredAt: "2026-01-03T00:00:00Z", ActorID: "clerk", Rationale: "Corrected.", CorrectsEventID: "e1", CorrectionSummary: "Wrong status."})
	if err == nil {
		t.Fatal("expected correction status mismatch to be rejected")
	}
}
