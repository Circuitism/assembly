package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Circuitism/assembly/internal/lifecycle"
	"github.com/Circuitism/assembly/internal/render"
)

func usage() {
	fmt.Fprintln(os.Stderr, `Usage:
  tracker init <output.json>
  tracker validate <registry.json>
  tracker summarize <registry.json>
  tracker render <registry.json> <output.html>
  tracker append <registry.json> <event.json>
  tracker import <registry.json> <events.json>
  tracker template <event-output.json>
  tracker publish <registry.json> <output-dir>
  tracker serve <registry.json> <address>
  tracker new-event <registry.json>`)
}

func sample() lifecycle.Registry {
	r := lifecycle.Registry{SchemaVersion: "0.1.0", Jurisdiction: "Example City", PublicBody: "Example City Council", Actors: []lifecycle.Actor{{ID: "clerk-001", Name: "Office of the City Clerk", Role: "registry steward"}, {ID: "pw-001", Name: "Department of Public Works", Role: "implementation authority"}}, Proposals: []lifecycle.Proposal{{ID: "pb-2026-001", Title: "Protected crossings near elementary schools", Summary: "Install raised crossings, lighting, and curb extensions near high-risk elementary school routes.", SourceProcess: "2026 Participatory Budget", SubmittedAt: "2026-03-15T00:00:00Z", Topics: []string{"transport", "safety"}, EvidenceRefs: []lifecycle.EvidenceRef{{Label: "Proposal record", URL: "https://example.org/proposals/pb-2026-001"}}}}}
	for _, input := range []lifecycle.Event{
		{ID: "evt-000", ProposalID: "pb-2026-001", Status: lifecycle.Proposed, OccurredAt: "2026-03-15T00:00:00Z", ActorID: "clerk-001", Rationale: "The proposal was registered in the public implementation record.", EvidenceRefs: []lifecycle.EvidenceRef{{Label: "Proposal record", URL: "https://example.org/proposals/pb-2026-001"}}},
		{ID: "evt-001", ProposalID: "pb-2026-001", Status: lifecycle.Acknowledged, OccurredAt: "2026-03-29T00:00:00Z", ActorID: "clerk-001", Rationale: "The authority publicly acknowledged receipt.", EvidenceRefs: []lifecycle.EvidenceRef{{Label: "Acknowledgment", URL: "https://example.org/responses/pb-2026-001"}}},
		{ID: "evt-002", ProposalID: "pb-2026-001", Status: lifecycle.Accepted, OccurredAt: "2026-05-10T00:00:00Z", ActorID: "clerk-001", Rationale: "The authority accepted the proposal subject to final engineering design.", ImplementationDeadline: "2027-05-10T00:00:00Z", CostEstimate: "$420,000 planning estimate"},
	} {
		event, err := lifecycle.AppendEvent(r, input)
		if err != nil {
			panic(err)
		}
		r.Events = append(r.Events, event)
	}
	return r
}

func load(path string) (lifecycle.Registry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return lifecycle.Registry{}, err
	}
	var registry lifecycle.Registry
	if err := decodeJSONStrict(data, &registry); err != nil {
		return registry, err
	}
	return registry, lifecycle.Validate(registry)
}
func decodeJSONStrict(data []byte, value any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var trailing struct{}
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("unexpected trailing JSON data")
		}
		return err
	}
	return nil
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, append(data, 10), 0644); err != nil {
		return err
	}
	if err := os.Rename(temporary, path); err != nil {
		_ = os.Remove(temporary)
		return err
	}
	return nil
}

func loopbackRemote(request *http.Request) bool {
	host, _, err := net.SplitHostPort(request.RemoteAddr)
	return err == nil && (host == "127.0.0.1" || host == "::1" || host == "localhost")
}

func authorizedWrite(request *http.Request, token string) bool {
	if token == "" {
		if !loopbackRemote(request) {
			return false
		}
		fetchSite := request.Header.Get("Sec-Fetch-Site")
		if fetchSite != "" && fetchSite != "same-origin" && fetchSite != "same-site" {
			return false
		}
		origin := request.Header.Get("Origin")
		if origin == "" {
			return true
		}
		parsed, err := url.Parse(origin)
		return err == nil && parsed.Host == request.Host
	}
	authorization := request.Header.Get("Authorization")
	if !strings.HasPrefix(authorization, "Bearer ") {
		return false
	}
	provided := strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer "))
	return subtle.ConstantTimeCompare([]byte(provided), []byte(token)) == 1
}

func newID(prefix string) string {
	entropy := make([]byte, 12)
	if _, err := rand.Read(entropy); err == nil {
		return fmt.Sprintf("%s-%x", prefix, entropy)
	}
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func formTime(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05"} {
		parsed, err := time.ParseInLocation(layout, value, time.Local)
		if err == nil {
			return parsed.UTC().Format(time.RFC3339), nil
		}
	}
	return "", fmt.Errorf("invalid date or time %q", value)
}

func splitTopics(value string) []string {
	parts := strings.Split(value, ",")
	topics := make([]string, 0)
	for _, part := range parts {
		topic := strings.TrimSpace(part)
		if topic != "" {
			topics = append(topics, topic)
		}
	}
	return topics
}

func actorFromForm(r *http.Request, now time.Time) (lifecycle.Actor, error) {
	name := strings.TrimSpace(r.FormValue("name"))
	role := strings.TrimSpace(r.FormValue("role"))
	if name == "" || role == "" {
		return lifecycle.Actor{}, fmt.Errorf("actor name and role are required")
	}
	return lifecycle.Actor{ID: newID("actor"), Name: name, Role: role, PublicContact: strings.TrimSpace(r.FormValue("publicContact"))}, nil
}

func proposalFromForm(r *http.Request, actorID string, now time.Time) (lifecycle.Proposal, lifecycle.Event, error) {
	title := strings.TrimSpace(r.FormValue("title"))
	summary := strings.TrimSpace(r.FormValue("summary"))
	sourceProcess := strings.TrimSpace(r.FormValue("sourceProcess"))
	if title == "" || summary == "" || sourceProcess == "" || actorID == "" {
		return lifecycle.Proposal{}, lifecycle.Event{}, fmt.Errorf("title, summary, source process, and actor are required")
	}
	submittedAt, err := formTime(r.FormValue("submittedAt"))
	if err != nil {
		return lifecycle.Proposal{}, lifecycle.Event{}, err
	}
	if submittedAt == "" {
		submittedAt = now.UTC().Format(time.RFC3339)
	}
	id := newID("proposal")
	proposal := lifecycle.Proposal{ID: id, Title: title, Summary: summary, SourceProcess: sourceProcess, SubmittedAt: submittedAt, Topics: splitTopics(r.FormValue("topics")), EvidenceRefs: []lifecycle.EvidenceRef{}}
	event := lifecycle.Event{ID: newID("evt"), ProposalID: id, Status: lifecycle.Proposed, OccurredAt: submittedAt, ActorID: actorID, Rationale: "Proposal registered in the public implementation record.", EvidenceRefs: []lifecycle.EvidenceRef{}}
	return proposal, event, nil
}

func eventFromForm(r *http.Request, now time.Time) (lifecycle.Event, error) {
	evidence := make([]lifecycle.EvidenceRef, 0)
	label := strings.TrimSpace(r.FormValue("evidenceLabel"))
	evidenceURL := strings.TrimSpace(r.FormValue("evidenceUrl"))
	if (label == "") != (evidenceURL == "") {
		return lifecycle.Event{}, fmt.Errorf("evidence label and URL must be provided together")
	}
	if label != "" {
		evidence = append(evidence, lifecycle.EvidenceRef{Label: label, URL: evidenceURL})
	}
	occurredAt, err := formTime(r.FormValue("occurredAt"))
	if err != nil {
		return lifecycle.Event{}, err
	}
	if occurredAt == "" {
		occurredAt = now.UTC().Format(time.RFC3339)
	}
	deadline, err := formTime(r.FormValue("implementationDeadline"))
	if err != nil {
		return lifecycle.Event{}, err
	}
	return lifecycle.Event{
		ID:                     newID("evt"),
		ProposalID:             strings.TrimSpace(r.FormValue("proposalId")),
		Status:                 lifecycle.Status(strings.TrimSpace(r.FormValue("status"))),
		OccurredAt:             occurredAt,
		ActorID:                strings.TrimSpace(r.FormValue("actorId")),
		Rationale:              strings.TrimSpace(r.FormValue("rationale")),
		ImplementationDeadline: deadline,
		CostEstimate:           strings.TrimSpace(r.FormValue("costEstimate")),
		ModificationSummary:    strings.TrimSpace(r.FormValue("modificationSummary")),
		EvidenceRefs:           evidence,
	}, nil
}

func correctionFromForm(r *http.Request, registry lifecycle.Registry, now time.Time) (lifecycle.Event, error) {
	targetID := strings.TrimSpace(r.FormValue("correctsEventId"))
	var target lifecycle.Event
	found := false
	for _, event := range registry.Events {
		if event.ID == targetID {
			target = event
			found = true
			break
		}
	}
	if !found {
		return lifecycle.Event{}, fmt.Errorf("choose an existing event to correct")
	}
	evidence := make([]lifecycle.EvidenceRef, 0)
	label := strings.TrimSpace(r.FormValue("evidenceLabel"))
	evidenceURL := strings.TrimSpace(r.FormValue("evidenceUrl"))
	if (label == "") != (evidenceURL == "") {
		return lifecycle.Event{}, fmt.Errorf("evidence label and URL must be provided together")
	}
	if label != "" {
		evidence = append(evidence, lifecycle.EvidenceRef{Label: label, URL: evidenceURL})
	}
	occurredAt, err := formTime(r.FormValue("occurredAt"))
	if err != nil {
		return lifecycle.Event{}, err
	}
	if occurredAt == "" {
		occurredAt = now.UTC().Format(time.RFC3339)
	}
	deadline, err := formTime(r.FormValue("implementationDeadline"))
	if err != nil {
		return lifecycle.Event{}, err
	}
	return lifecycle.Event{
		ID:                     newID("evt"),
		ProposalID:             target.ProposalID,
		Status:                 target.Status,
		OccurredAt:             occurredAt,
		ActorID:                strings.TrimSpace(r.FormValue("actorId")),
		Rationale:              strings.TrimSpace(r.FormValue("rationale")),
		ImplementationDeadline: deadline,
		CostEstimate:           strings.TrimSpace(r.FormValue("costEstimate")),
		ModificationSummary:    strings.TrimSpace(r.FormValue("modificationSummary")),
		CorrectsEventID:        targetID,
		CorrectionSummary:      strings.TrimSpace(r.FormValue("correctionSummary")),
		EvidenceRefs:           evidence,
	}, nil
}

func parseLimitedForm(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	return r.ParseForm()
}

func writeFormError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Unable to save record</title><style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#f6f6f5;color:#181818;font-family:ui-sans-serif,system-ui,sans-serif}main{width:min(560px,calc(100%% - 32px))}h1{margin:0 0 10px;font-size:1.5rem}p{color:#666}a{color:inherit}@media(prefers-color-scheme:dark){body{background:#111;color:#eee}p{color:#aaa}}</style></head><body><main><h1>Unable to save record</h1><p>%s</p><p><a href="/operations">Return to operations</a></p></main></body></html>`, html.EscapeString(message))
}

func importEvents(registry lifecycle.Registry, inputs []lifecycle.Event) (lifecycle.Registry, int, error) {
	if len(inputs) == 0 {
		return registry, 0, fmt.Errorf("event import is empty")
	}
	for _, input := range inputs {
		event, err := lifecycle.AppendEvent(registry, input)
		if err != nil {
			return registry, 0, fmt.Errorf("event %s: %w", input.ID, err)
		}
		registry.Events = append(registry.Events, event)
	}
	return registry, len(inputs), nil
}

func persistRegistry(path string, registry lifecycle.Registry) error {
	if err := lifecycle.Validate(registry); err != nil {
		return err
	}
	return writeJSON(path, registry)
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func serve(path, address string) error {
	var writeMutex sync.Mutex
	writeToken := os.Getenv("ASSEMBLY_DEV_WRITE_TOKEN")
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/corrections" {
			if !authorizedWrite(r, writeToken) {
				http.Error(w, "write access unavailable or unauthorized", http.StatusUnauthorized)
				return
			}
			if err := parseLimitedForm(w, r); err != nil {
				writeFormError(w, http.StatusBadRequest, "The submitted form could not be read. Check the fields and try again.")
				return
			}
			writeMutex.Lock()
			defer writeMutex.Unlock()
			registry, err := load(path)
			if err != nil {
				writeFormError(w, http.StatusInternalServerError, err.Error())
				return
			}
			input, err := correctionFromForm(r, registry, time.Now().UTC())
			if err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			event, err := lifecycle.AppendEvent(registry, input)
			if err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			registry.Events = append(registry.Events, event)
			if err := persistRegistry(path, registry); err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			http.Redirect(w, r, "/operations?saved=correction", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/settings" {
			if !authorizedWrite(r, writeToken) {
				http.Error(w, "write access unavailable or unauthorized", http.StatusUnauthorized)
				return
			}
			if err := parseLimitedForm(w, r); err != nil {
				writeFormError(w, http.StatusBadRequest, "The submitted form could not be read. Check the fields and try again.")
				return
			}
			jurisdiction := strings.TrimSpace(r.FormValue("jurisdiction"))
			publicBody := strings.TrimSpace(r.FormValue("publicBody"))
			if jurisdiction == "" || publicBody == "" {
				writeFormError(w, http.StatusBadRequest, "jurisdiction and public body are required")
				return
			}
			writeMutex.Lock()
			defer writeMutex.Unlock()
			registry, err := load(path)
			if err != nil {
				writeFormError(w, http.StatusInternalServerError, err.Error())
				return
			}
			registry.Jurisdiction = jurisdiction
			registry.PublicBody = publicBody
			if err := persistRegistry(path, registry); err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			http.Redirect(w, r, "/operations?saved=settings", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/import-events" {
			if !authorizedWrite(r, writeToken) {
				http.Error(w, "write access unavailable or unauthorized", http.StatusUnauthorized)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
			if err := r.ParseMultipartForm(10 << 20); err != nil {
				writeFormError(w, http.StatusBadRequest, "The upload could not be read. Use a JSON file under 10 MB.")
				return
			}
			file, _, err := r.FormFile("eventsFile")
			if err != nil {
				writeFormError(w, http.StatusBadRequest, "Choose a JSON file containing an array of lifecycle events.")
				return
			}
			defer file.Close()
			var inputs []lifecycle.Event
			decoder := json.NewDecoder(file)
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&inputs); err != nil {
				writeFormError(w, http.StatusBadRequest, "The file must contain a JSON array of lifecycle events.")
				return
			}
			writeMutex.Lock()
			defer writeMutex.Unlock()
			registry, err := load(path)
			if err != nil {
				writeFormError(w, http.StatusInternalServerError, err.Error())
				return
			}
			updated, count, err := importEvents(registry, inputs)
			if err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			if err := persistRegistry(path, updated); err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			http.Redirect(w, r, fmt.Sprintf("/operations?saved=import&count=%d", count), http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/actors" {
			if !authorizedWrite(r, writeToken) {
				http.Error(w, "write access unavailable or unauthorized", http.StatusUnauthorized)
				return
			}
			if err := parseLimitedForm(w, r); err != nil {
				writeFormError(w, http.StatusBadRequest, "The submitted form could not be read. Check the fields and try again.")
				return
			}
			writeMutex.Lock()
			defer writeMutex.Unlock()
			registry, err := load(path)
			if err != nil {
				writeFormError(w, http.StatusInternalServerError, err.Error())
				return
			}
			actor, err := actorFromForm(r, time.Now().UTC())
			if err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			registry.Actors = append(registry.Actors, actor)
			if err := persistRegistry(path, registry); err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			http.Redirect(w, r, "/operations?saved=actor", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/proposals" {
			if !authorizedWrite(r, writeToken) {
				http.Error(w, "write access unavailable or unauthorized", http.StatusUnauthorized)
				return
			}
			if err := parseLimitedForm(w, r); err != nil {
				writeFormError(w, http.StatusBadRequest, "The submitted form could not be read. Check the fields and try again.")
				return
			}
			writeMutex.Lock()
			defer writeMutex.Unlock()
			registry, err := load(path)
			if err != nil {
				writeFormError(w, http.StatusInternalServerError, err.Error())
				return
			}
			actorID := strings.TrimSpace(r.FormValue("actorId"))
			proposal, genesis, err := proposalFromForm(r, actorID, time.Now().UTC())
			if err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			registry.Proposals = append(registry.Proposals, proposal)
			event, err := lifecycle.AppendEvent(registry, genesis)
			if err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			registry.Events = append(registry.Events, event)
			if err := persistRegistry(path, registry); err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			http.Redirect(w, r, "/operations?saved=proposal", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/events" {
			if !authorizedWrite(r, writeToken) {
				http.Error(w, "write access unavailable or unauthorized", http.StatusUnauthorized)
				return
			}
			if err := parseLimitedForm(w, r); err != nil {
				writeFormError(w, http.StatusBadRequest, "The submitted form could not be read. Check the fields and try again.")
				return
			}
			writeMutex.Lock()
			defer writeMutex.Unlock()
			registry, err := load(path)
			if err != nil {
				writeFormError(w, http.StatusInternalServerError, err.Error())
				return
			}
			input, err := eventFromForm(r, time.Now().UTC())
			if err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			event, err := lifecycle.AppendEvent(registry, input)
			if err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			registry.Events = append(registry.Events, event)
			if err := persistRegistry(path, registry); err != nil {
				writeFormError(w, http.StatusBadRequest, err.Error())
				return
			}
			http.Redirect(w, r, "/operations?saved=event", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/api/events" {
			if !authorizedWrite(r, writeToken) {
				http.Error(w, "write access unavailable or unauthorized", http.StatusUnauthorized)
				return
			}
			var input lifecycle.Event
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&input); err != nil {
				http.Error(w, "invalid event JSON", http.StatusBadRequest)
				return
			}
			writeMutex.Lock()
			defer writeMutex.Unlock()
			registry, err := load(path)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			event, err := lifecycle.AppendEvent(registry, input)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			registry.Events = append(registry.Events, event)
			if err := persistRegistry(path, registry); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(event)
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		registry, err := load(path)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if r.URL.Path == "/registry.json" {
			data, err := json.MarshalIndent(registry, "", "  ")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
			return
		}
		if r.URL.Path == "/operations" {
			if !loopbackRemote(r) {
				http.Error(w, "operations console is restricted to localhost", http.StatusForbidden)
				return
			}
			html, err := render.Operations(registry, time.Now().UTC())
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(html)
			return
		}
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		html, err := render.Dashboard(registry, time.Now().UTC())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(html)
	}
	fmt.Printf("Serving %s at http://%s\n", path, address)
	if writeToken == "" {
		fmt.Println("Localhost form writes enabled; set ASSEMBLY_DEV_WRITE_TOKEN to require bearer authentication for API writes.")
	}
	return http.ListenAndServe(address, withSecurityHeaders(http.HandlerFunc(handler)))
}

func main() {
	if len(os.Args) < 3 {
		usage()
		os.Exit(1)
	}
	command, path := os.Args[1], os.Args[2]
	switch command {
	case "init":
		if _, err := os.Stat(path); err == nil {
			fatal(fmt.Errorf("refusing to overwrite existing registry %s", path))
		} else if !os.IsNotExist(err) {
			fatal(err)
		}
		if err := writeJSON(path, sample()); err != nil {
			fatal(err)
		}
	case "validate":
		if _, err := load(path); err != nil {
			fatal(err)
		}
		fmt.Println("Registry validation passed.")
	case "summarize":
		registry, err := load(path)
		if err != nil {
			fatal(err)
		}
		out, _ := json.MarshalIndent(lifecycle.Summarize(registry, time.Now().UTC()), "", "  ")
		fmt.Println(string(out))
	case "render", "publish":
		if len(os.Args) < 4 {
			usage()
			os.Exit(1)
		}
		registry, err := load(path)
		if err != nil {
			fatal(err)
		}
		html, err := render.Dashboard(registry, time.Now().UTC())
		if err != nil {
			fatal(err)
		}
		if command == "render" {
			err = os.WriteFile(os.Args[3], html, 0644)
		} else {
			err = os.MkdirAll(os.Args[3], 0755)
			if err == nil {
				err = os.WriteFile(filepath.Join(os.Args[3], "index.html"), html, 0644)
			}
			if err == nil {
				err = writeJSON(filepath.Join(os.Args[3], "registry.json"), registry)
			}
		}
		if err != nil {
			fatal(err)
		}
	case "append":
		if len(os.Args) < 4 {
			usage()
			os.Exit(1)
		}
		registry, err := load(path)
		if err != nil {
			fatal(err)
		}
		data, err := os.ReadFile(os.Args[3])
		if err != nil {
			fatal(err)
		}
		var input lifecycle.Event
		if err := decodeJSONStrict(data, &input); err != nil {
			fatal(err)
		}
		event, err := lifecycle.AppendEvent(registry, input)
		if err != nil {
			fatal(err)
		}
		registry.Events = append(registry.Events, event)
		if err := persistRegistry(path, registry); err != nil {
			fatal(err)
		}
		fmt.Printf("Appended event %s\n", event.ID)
	case "import":
		if len(os.Args) < 4 {
			usage()
			os.Exit(1)
		}
		registry, err := load(path)
		if err != nil {
			fatal(err)
		}
		data, err := os.ReadFile(os.Args[3])
		if err != nil {
			fatal(err)
		}
		var inputs []lifecycle.Event
		if err := decodeJSONStrict(data, &inputs); err != nil {
			fatal(err)
		}
		updated, count, err := importEvents(registry, inputs)
		if err != nil {
			fatal(err)
		}
		if err := persistRegistry(path, updated); err != nil {
			fatal(err)
		}
		fmt.Printf("Imported %d events\n", count)
	case "template":
		input := lifecycle.Event{ID: "evt-000", ProposalID: "proposal-id", Status: lifecycle.Acknowledged, OccurredAt: time.Now().UTC().Format(time.RFC3339), ActorID: "actor-id", Rationale: "Public explanation of this lifecycle transition.", EvidenceRefs: []lifecycle.EvidenceRef{{Label: "Evidence label", URL: "https://example.org/evidence"}}}
		if err := writeJSON(path, input); err != nil {
			fatal(err)
		}
	case "new-event":
		if err := appendGuidedEvent(path, os.Stdin, os.Stdout); err != nil {
			fatal(err)
		}
	case "serve":
		if len(os.Args) < 4 {
			usage()
			os.Exit(1)
		}
		if err := serve(path, os.Args[3]); err != nil {
			fatal(err)
		}
	default:
		usage()
		os.Exit(1)
	}
}
func fatal(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
