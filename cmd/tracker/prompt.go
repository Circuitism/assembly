package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Circuitism/assembly/internal/lifecycle"
)

func prompt(reader *bufio.Reader, out io.Writer, label string) (string, error) {
	fmt.Fprintf(out, "%s: ", label)
	text, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimSpace(text), nil
}

func promptRequired(reader *bufio.Reader, out io.Writer, label string) (string, error) {
	value, err := prompt(reader, out, label)
	if err != nil {
		return "", err
	}
	if value == "" {
		return "", fmt.Errorf("%s is required", label)
	}
	return value, nil
}

func printOptions(out io.Writer, title string, values []string) {
	fmt.Fprintln(out, title)
	for _, value := range values {
		fmt.Fprintf(out, "  %s\n", value)
	}
}

func buildGuidedEvent(registry lifecycle.Registry, input io.Reader, output io.Writer) (lifecycle.Event, error) {
	reader := bufio.NewReader(input)
	proposalIDs := make([]string, 0)
	for _, proposal := range registry.Proposals {
		proposalIDs = append(proposalIDs, proposal.ID)
	}
	printOptions(output, "Proposals:", proposalIDs)
	proposalID, err := promptRequired(reader, output, "Proposal ID")
	if err != nil {
		return lifecycle.Event{}, err
	}
	allowed := lifecycle.AllowedTransitions(lifecycle.CurrentStatus(registry, proposalID))
	allowedText := make([]string, 0)
	for _, status := range allowed {
		allowedText = append(allowedText, string(status))
	}
	printOptions(output, "Allowed next statuses:", allowedText)
	status, err := promptRequired(reader, output, "New status")
	if err != nil {
		return lifecycle.Event{}, err
	}
	actorIDs := make([]string, 0)
	for _, actor := range registry.Actors {
		actorIDs = append(actorIDs, actor.ID)
	}
	printOptions(output, "Actors:", actorIDs)
	actorID, err := promptRequired(reader, output, "Actor ID")
	if err != nil {
		return lifecycle.Event{}, err
	}
	rationale, err := promptRequired(reader, output, "Public rationale")
	if err != nil {
		return lifecycle.Event{}, err
	}
	deadline, err := prompt(reader, output, "Implementation deadline RFC3339, optional")
	if err != nil {
		return lifecycle.Event{}, err
	}
	cost, err := prompt(reader, output, "Cost estimate, optional")
	if err != nil {
		return lifecycle.Event{}, err
	}
	if deadline != "" {
		if _, err := time.Parse(time.RFC3339, deadline); err != nil {
			return lifecycle.Event{}, fmt.Errorf("implementation deadline must use RFC3339 format")
		}
	}
	modification, err := prompt(reader, output, "Modification summary, optional")
	if err != nil {
		return lifecycle.Event{}, err
	}
	evidenceLabel, err := prompt(reader, output, "Evidence label, required for budgeted/implemented/evaluated")
	if err != nil {
		return lifecycle.Event{}, err
	}
	evidence := make([]lifecycle.EvidenceRef, 0)
	if evidenceLabel != "" {
		evidenceURL, err := promptRequired(reader, output, "Evidence URL")
		if err != nil {
			return lifecycle.Event{}, err
		}
		evidence = append(evidence, lifecycle.EvidenceRef{Label: evidenceLabel, URL: evidenceURL})
	}
	return lifecycle.Event{
		ID:                     newID("evt"),
		ProposalID:             proposalID,
		Status:                 lifecycle.Status(status),
		OccurredAt:             time.Now().UTC().Format(time.RFC3339),
		ActorID:                actorID,
		Rationale:              rationale,
		ImplementationDeadline: deadline,
		CostEstimate:           cost,
		ModificationSummary:    modification,
		EvidenceRefs:           evidence,
	}, nil
}

func appendGuidedEvent(path string, input io.Reader, output io.Writer) error {
	registry, err := load(path)
	if err != nil {
		return err
	}
	eventInput, err := buildGuidedEvent(registry, input, output)
	if err != nil {
		return err
	}
	event, err := lifecycle.AppendEvent(registry, eventInput)
	if err != nil {
		return err
	}
	registry.Events = append(registry.Events, event)
	if err := persistRegistry(path, registry); err != nil {
		return err
	}
	fmt.Fprintf(output, "Appended event %s\n", event.ID)
	return nil
}
