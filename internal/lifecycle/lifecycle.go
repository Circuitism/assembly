package lifecycle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type Status string

const (
	Proposed              Status = "proposed"
	Acknowledged          Status = "acknowledged"
	Accepted              Status = "accepted"
	Modified              Status = "modified"
	Rejected              Status = "rejected"
	Budgeted              Status = "budgeted"
	ImplementationStarted Status = "implementation_started"
	Stalled               Status = "stalled"
	Implemented           Status = "implemented"
	Evaluated             Status = "evaluated"
	Withdrawn             Status = "withdrawn"
)

type Actor struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Role          string `json:"role"`
	PublicContact string `json:"publicContact,omitempty"`
}
type EvidenceRef struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}
type Proposal struct {
	ID            string        `json:"id"`
	Title         string        `json:"title"`
	Summary       string        `json:"summary"`
	SourceProcess string        `json:"sourceProcess"`
	SubmittedAt   string        `json:"submittedAt"`
	Topics        []string      `json:"topics"`
	EvidenceRefs  []EvidenceRef `json:"evidenceRefs"`
}
type Event struct {
	ID                     string        `json:"id"`
	ProposalID             string        `json:"proposalId"`
	Status                 Status        `json:"status"`
	OccurredAt             string        `json:"occurredAt"`
	ActorID                string        `json:"actorId"`
	Rationale              string        `json:"rationale"`
	EvidenceRefs           []EvidenceRef `json:"evidenceRefs"`
	ImplementationDeadline string        `json:"implementationDeadline,omitempty"`
	CostEstimate           string        `json:"costEstimate,omitempty"`
	ModificationSummary    string        `json:"modificationSummary,omitempty"`
	CorrectsEventID        string        `json:"correctsEventId,omitempty"`
	CorrectionSummary      string        `json:"correctionSummary,omitempty"`
	PreviousHash           string        `json:"previousHash"`
	Hash                   string        `json:"hash"`
}
type Registry struct {
	SchemaVersion string     `json:"schemaVersion"`
	Jurisdiction  string     `json:"jurisdiction"`
	PublicBody    string     `json:"publicBody"`
	Actors        []Actor    `json:"actors"`
	Proposals     []Proposal `json:"proposals"`
	Events        []Event    `json:"events"`
}
type State struct {
	ProposalID    string
	Status        Status
	Deadline      string
	Overdue       bool
	CompletedLate bool
}
type Summary struct {
	TotalProposals, OverdueCount, CompletedLateCount int
	ByStatus                                         map[Status]int
	ImplementationRate                               float64
}

var transitions = map[Status][]Status{
	Proposed: {Acknowledged, Withdrawn}, Acknowledged: {Accepted, Modified, Rejected, Withdrawn},
	Accepted: {Modified, Budgeted, ImplementationStarted, Stalled, Withdrawn}, Modified: {Accepted, Budgeted, ImplementationStarted, Stalled, Withdrawn},
	Budgeted: {Modified, ImplementationStarted, Stalled, Withdrawn}, ImplementationStarted: {Modified, Implemented, Stalled},
	Stalled: {Modified, ImplementationStarted, Rejected, Withdrawn}, Implemented: {Evaluated}, Rejected: {}, Evaluated: {}, Withdrawn: {},
}

func validStatus(status Status) bool {
	switch status {
	case Proposed, Acknowledged, Accepted, Modified, Rejected, Budgeted, ImplementationStarted, Stalled, Implemented, Evaluated, Withdrawn:
		return true
	default:
		return false
	}
}

func evidenceRequired(status Status) bool {
	return status == Budgeted || status == Implemented || status == Evaluated
}

func deadlineAllowed(status Status) bool {
	switch status {
	case Accepted, Modified, Budgeted, ImplementationStarted, Stalled:
		return true
	default:
		return false
	}
}

func validEvidenceRef(ref EvidenceRef) bool {
	if blank(ref.Label) || blank(ref.URL) {
		return false
	}
	parsed, err := url.Parse(ref.URL)
	return err == nil && (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}

func blank(value string) bool       { return strings.TrimSpace(value) == "" }
func IsCorrection(event Event) bool { return event.CorrectsEventID != "" }
func lifecycleEvents(events []Event) []Event {
	out := make([]Event, 0, len(events))
	for _, event := range events {
		if !IsCorrection(event) {
			out = append(out, event)
		}
	}
	return out
}
func findEvent(events []Event, id string) (Event, bool) {
	for _, event := range events {
		if event.ID == id {
			return event, true
		}
	}
	return Event{}, false
}
func validTime(value string) bool { _, err := time.Parse(time.RFC3339, value); return err == nil }
func ProposalEvents(r Registry, proposalID string) []Event {
	out := make([]Event, 0)
	for _, event := range r.Events {
		if event.ProposalID == proposalID {
			out = append(out, event)
		}
	}
	return out
}
func payload(e Event) ([]byte, error) {
	e.Hash = ""
	return json.Marshal(e)
}
func HashEvent(e Event) string {
	data, _ := payload(e)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
func AppendEvent(r Registry, input Event) (Event, error) {
	if blank(input.ID) || blank(input.ProposalID) || blank(input.ActorID) || blank(input.Rationale) {
		return Event{}, errors.New("events require id, proposalId, actorId, and rationale")
	}
	if !validStatus(input.Status) {
		return Event{}, fmt.Errorf("unknown lifecycle status %q", input.Status)
	}
	for _, existing := range r.Events {
		if existing.ID == input.ID {
			return Event{}, fmt.Errorf("duplicate event id %q", input.ID)
		}
	}
	for _, ref := range input.EvidenceRefs {
		if !validEvidenceRef(ref) {
			return Event{}, fmt.Errorf("event %s has invalid evidence reference", input.ID)
		}
	}
	proposalExists := false
	for _, proposal := range r.Proposals {
		if proposal.ID == input.ProposalID {
			proposalExists = true
		}
	}
	if !proposalExists {
		return Event{}, fmt.Errorf("unknown proposal %s", input.ProposalID)
	}
	events := ProposalEvents(r, input.ProposalID)
	lifecycleChain := lifecycleEvents(events)
	current := Proposed
	if len(lifecycleChain) > 0 {
		current = lifecycleChain[len(lifecycleChain)-1].Status
	}
	previous := "GENESIS"
	if len(events) > 0 {
		previous = events[len(events)-1].Hash
	}
	correctionTargetOccurredAt := ""
	if IsCorrection(input) {
		if blank(input.CorrectionSummary) {
			return Event{}, errors.New("correction events require a correction summary")
		}
		target, found := findEvent(events, input.CorrectsEventID)
		if !found {
			return Event{}, fmt.Errorf("correction target %s does not exist in this proposal history", input.CorrectsEventID)
		}
		if IsCorrection(target) {
			return Event{}, errors.New("correction events cannot target other corrections")
		}
		if target.Status != input.Status {
			return Event{}, fmt.Errorf("correction status must match corrected event status %s", target.Status)
		}
		correctionTargetOccurredAt = target.OccurredAt
	} else {
		if input.CorrectionSummary != "" {
			return Event{}, errors.New("correction summaries require a correction target")
		}
		allowed := false
		if len(lifecycleChain) == 0 {
			allowed = input.Status == Proposed
		} else {
			for _, status := range transitions[current] {
				if status == input.Status {
					allowed = true
				}
			}
		}
		if !allowed {
			return Event{}, fmt.Errorf("invalid transition from %s to %s", current, input.Status)
		}
	}
	if !validTime(input.OccurredAt) {
		return Event{}, errors.New("invalid occurredAt timestamp")
	}
	if input.ImplementationDeadline != "" {
		if !deadlineAllowed(input.Status) {
			return Event{}, fmt.Errorf("implementationDeadline is not valid for status %s", input.Status)
		}
		if !validTime(input.ImplementationDeadline) {
			return Event{}, errors.New("invalid implementationDeadline timestamp")
		}
		referenceTime := input.OccurredAt
		if correctionTargetOccurredAt != "" {
			referenceTime = correctionTargetOccurredAt
		}
		occurred, _ := time.Parse(time.RFC3339, referenceTime)
		deadline, _ := time.Parse(time.RFC3339, input.ImplementationDeadline)
		if deadline.Before(occurred) {
			return Event{}, errors.New("implementationDeadline cannot precede occurredAt")
		}
	}
	if len(events) > 0 {
		latest, _ := time.Parse(time.RFC3339, events[len(events)-1].OccurredAt)
		occurred, _ := time.Parse(time.RFC3339, input.OccurredAt)
		if occurred.Before(latest) {
			return Event{}, errors.New("occurredAt cannot be earlier than the latest registry event")
		}
	}
	if input.Status == Modified && blank(input.ModificationSummary) {
		return Event{}, errors.New("modified events require a modification summary")
	}
	if input.Status != Modified && !blank(input.ModificationSummary) {
		return Event{}, errors.New("modification summaries are only valid for modified events")
	}
	if evidenceRequired(input.Status) && len(input.EvidenceRefs) == 0 {
		return Event{}, fmt.Errorf("%s events require at least one evidence reference", input.Status)
	}
	actorFound := false
	for _, actor := range r.Actors {
		if actor.ID == input.ActorID {
			actorFound = true
		}
	}
	if !actorFound {
		return Event{}, fmt.Errorf("unknown actor %s", input.ActorID)
	}
	input.PreviousHash = previous
	input.Hash = HashEvent(input)
	return input, nil
}
func DeriveState(r Registry, proposalID string, now time.Time) State {
	events := lifecycleEvents(ProposalEvents(r, proposalID))
	state := State{ProposalID: proposalID, Status: Proposed}
	if len(events) == 0 {
		return state
	}
	last := events[len(events)-1]
	state.Status = last.Status
	for i := len(events) - 1; i >= 0; i-- {
		if events[i].ImplementationDeadline != "" {
			state.Deadline = events[i].ImplementationDeadline
			break
		}
	}
	active := map[Status]bool{Accepted: true, Modified: true, Budgeted: true, ImplementationStarted: true, Stalled: true}
	deadline, err := time.Parse(time.RFC3339, state.Deadline)
	state.Overdue = active[last.Status] && err == nil && deadline.Before(now)
	if (last.Status == Implemented || last.Status == Evaluated) && err == nil {
		for _, event := range events {
			if event.Status != Implemented {
				continue
			}
			implementedAt, implementationErr := time.Parse(time.RFC3339, event.OccurredAt)
			state.CompletedLate = implementationErr == nil && implementedAt.After(deadline)
			break
		}
	}
	return state
}
func Summarize(r Registry, now time.Time) Summary {
	out := Summary{ByStatus: map[Status]int{}}
	completed := 0
	actionable := 0
	for _, proposal := range r.Proposals {
		state := DeriveState(r, proposal.ID, now)
		out.TotalProposals++
		out.ByStatus[state.Status]++
		if state.Overdue {
			out.OverdueCount++
		}
		if state.CompletedLate {
			out.CompletedLateCount++
		}
		switch state.Status {
		case Implemented, Evaluated:
			completed++
			actionable++
		case Accepted, Modified, Budgeted, ImplementationStarted, Stalled:
			actionable++
		}
	}
	if actionable > 0 {
		out.ImplementationRate = float64(completed) / float64(actionable)
	}
	return out
}
func Validate(r Registry) error {
	if r.SchemaVersion != "0.1.0" {
		return errors.New("schemaVersion must be 0.1.0")
	}
	if r.Jurisdiction == "" || r.PublicBody == "" {
		return errors.New("jurisdiction and publicBody are required")
	}
	actors := map[string]bool{}
	proposals := map[string]bool{}
	events := map[string]bool{}
	for _, actor := range r.Actors {
		if blank(actor.ID) || blank(actor.Name) || blank(actor.Role) {
			return errors.New("actors require id, name, and role")
		}
		if actors[actor.ID] {
			return fmt.Errorf("duplicate actor id %q", actor.ID)
		}
		actors[actor.ID] = true
	}
	for _, proposal := range r.Proposals {
		if blank(proposal.ID) || blank(proposal.Title) || blank(proposal.Summary) || blank(proposal.SourceProcess) {
			return fmt.Errorf("proposal %q requires id, title, summary, and sourceProcess", proposal.ID)
		}
		if proposals[proposal.ID] {
			return fmt.Errorf("duplicate proposal id %q", proposal.ID)
		}
		if !validTime(proposal.SubmittedAt) {
			return fmt.Errorf("proposal %q has invalid submittedAt", proposal.ID)
		}
		for _, ref := range proposal.EvidenceRefs {
			if !validEvidenceRef(ref) {
				return fmt.Errorf("proposal %q has invalid evidence reference", proposal.ID)
			}
		}
		proposals[proposal.ID] = true
	}
	for _, event := range r.Events {
		if blank(event.ID) || blank(event.ProposalID) || blank(event.ActorID) || blank(event.Rationale) {
			return fmt.Errorf("event %s is incomplete", event.ID)
		}
		if !validStatus(event.Status) {
			return fmt.Errorf("event %s has unknown status %q", event.ID, event.Status)
		}
		if events[event.ID] {
			return fmt.Errorf("duplicate event id %q", event.ID)
		}
		events[event.ID] = true
		if IsCorrection(event) && blank(event.CorrectionSummary) {
			return fmt.Errorf("event %s requires a correction summary", event.ID)
		}
		if !IsCorrection(event) && event.CorrectionSummary != "" {
			return fmt.Errorf("event %s has a correction summary without a correction target", event.ID)
		}
		if !proposals[event.ProposalID] {
			return fmt.Errorf("event %s references unknown proposal %q", event.ID, event.ProposalID)
		}
		if !actors[event.ActorID] {
			return fmt.Errorf("event %s references unknown actor %q", event.ID, event.ActorID)
		}
		if !validTime(event.OccurredAt) {
			return fmt.Errorf("event %s has invalid occurredAt", event.ID)
		}
		if event.ImplementationDeadline != "" {
			if !deadlineAllowed(event.Status) {
				return fmt.Errorf("event %s implementationDeadline is not valid for status %s", event.ID, event.Status)
			}
			if !validTime(event.ImplementationDeadline) {
				return fmt.Errorf("event %s has invalid implementationDeadline", event.ID)
			}
			referenceTime := event.OccurredAt
			if IsCorrection(event) {
				if target, found := findEvent(r.Events, event.CorrectsEventID); found {
					referenceTime = target.OccurredAt
				}
			}
			occurred, _ := time.Parse(time.RFC3339, referenceTime)
			deadline, _ := time.Parse(time.RFC3339, event.ImplementationDeadline)
			if deadline.Before(occurred) {
				return fmt.Errorf("event %s implementationDeadline precedes occurredAt", event.ID)
			}
		}
		for _, ref := range event.EvidenceRefs {
			if !validEvidenceRef(ref) {
				return fmt.Errorf("event %s has invalid evidence reference", event.ID)
			}
		}
		if event.Status == Modified && blank(event.ModificationSummary) {
			return fmt.Errorf("event %s requires a modification summary", event.ID)
		}
		if event.Status != Modified && !blank(event.ModificationSummary) {
			return fmt.Errorf("event %s has a modification summary outside a modified event", event.ID)
		}
		if evidenceRequired(event.Status) && len(event.EvidenceRefs) == 0 {
			return fmt.Errorf("event %s requires evidence for status %s", event.ID, event.Status)
		}
		if event.Hash != HashEvent(event) {
			return fmt.Errorf("event %s hash mismatch", event.ID)
		}
	}
	for _, event := range r.Events {
		if !IsCorrection(event) {
			continue
		}
		target, found := findEvent(r.Events, event.CorrectsEventID)
		if !found {
			return fmt.Errorf("event %s correction target %q does not exist", event.ID, event.CorrectsEventID)
		}
		if target.ProposalID != event.ProposalID {
			return fmt.Errorf("event %s correction target belongs to another proposal", event.ID)
		}
		if IsCorrection(target) {
			return fmt.Errorf("event %s cannot correct another correction", event.ID)
		}
		if target.Status != event.Status {
			return fmt.Errorf("event %s correction status must match target status %s", event.ID, target.Status)
		}
	}
	for _, proposal := range r.Proposals {
		chain := ProposalEvents(r, proposal.ID)
		if len(chain) == 0 {
			return fmt.Errorf("proposal %q has no proposed genesis event", proposal.ID)
		}
		previous := "GENESIS"
		current := Proposed
		lifecycleIndex := 0
		seenEvents := map[string]bool{}
		for index, event := range chain {
			if event.PreviousHash != previous {
				return fmt.Errorf("event %s chain mismatch", event.ID)
			}
			if index > 0 {
				priorTime, _ := time.Parse(time.RFC3339, chain[index-1].OccurredAt)
				eventTime, _ := time.Parse(time.RFC3339, event.OccurredAt)
				if eventTime.Before(priorTime) {
					return fmt.Errorf("event %s is earlier than the previous registry event", event.ID)
				}
			}
			if IsCorrection(event) {
				if !seenEvents[event.CorrectsEventID] {
					return fmt.Errorf("event %s corrects an event that does not precede it", event.ID)
				}
				seenEvents[event.ID] = true
				previous = event.Hash
				continue
			}
			if lifecycleIndex == 0 {
				if event.Status != Proposed {
					return fmt.Errorf("event %s must be a proposed genesis event", event.ID)
				}
			} else {
				allowed := false
				for _, status := range transitions[current] {
					if status == event.Status {
						allowed = true
					}
				}
				if !allowed {
					return fmt.Errorf("event %s invalid transition from %s to %s", event.ID, current, event.Status)
				}
			}
			seenEvents[event.ID] = true
			previous = event.Hash
			current = event.Status
			lifecycleIndex++
		}
		if lifecycleIndex == 0 {
			return fmt.Errorf("proposal %q has no proposed genesis event", proposal.ID)
		}
	}
	return nil
}

func AllowedTransitions(status Status) []Status {
	out := make([]Status, len(transitions[status]))
	copy(out, transitions[status])
	return out
}

func CurrentStatus(registry Registry, proposalID string) Status {
	events := lifecycleEvents(ProposalEvents(registry, proposalID))
	if len(events) == 0 {
		return Proposed
	}
	return events[len(events)-1].Status
}
