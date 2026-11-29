package render

import (
	"strings"
	"testing"
	"time"

	"github.com/Circuitism/assembly/internal/lifecycle"
)

func TestDashboardIncludesInteractiveControls(t *testing.T) {
	registry := lifecycle.Registry{
		SchemaVersion: "0.1.0",
		Jurisdiction:  "Example City",
		PublicBody:    "Example Council",
		Actors:        []lifecycle.Actor{{ID: "clerk", Name: "Clerk", Role: "steward"}},
		Proposals:     []lifecycle.Proposal{{ID: "p1", Title: "Crossings", Summary: "Safe crossings", SourceProcess: "PB", SubmittedAt: "2026-01-01T00:00:00Z"}},
	}
	now, _ := time.Parse(time.RFC3339, "2026-01-02T00:00:00Z")
	html, err := Dashboard(registry, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"Search proposals", "Switch theme", "All statuses", "implemented of actionable", "Operations", "Permalink"} {
		if !strings.Contains(string(html), expected) {
			t.Fatalf("dashboard missing %q", expected)
		}
	}
}

func TestOperationsPageIncludesWorkflows(t *testing.T) {
	registry := lifecycle.Registry{
		SchemaVersion: "0.1.0",
		Jurisdiction:  "Example City",
		PublicBody:    "Example Council",
		Actors:        []lifecycle.Actor{{ID: "clerk", Name: "Clerk", Role: "steward"}},
		Proposals:     []lifecycle.Proposal{{ID: "p1", Title: "Crossings", Summary: "Safe crossings", SourceProcess: "PB", SubmittedAt: "2026-01-01T00:00:00Z"}},
	}
	now, _ := time.Parse(time.RFC3339, "2026-01-02T00:00:00Z")
	html, err := Operations(registry, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"Registry operations", "Accountable actors", "Record event", "Correct event", "Add proposal", "Add actor", "Import events", "Settings", "data-allowed"} {
		if !strings.Contains(string(html), expected) {
			t.Fatalf("operations page missing %q", expected)
		}
	}
}
