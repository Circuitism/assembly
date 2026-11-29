package render

import (
	"bytes"
	"html/template"
	"strings"
	"time"

	"github.com/Circuitism/assembly/internal/lifecycle"
)

type page struct {
	Mode      string
	Registry  lifecycle.Registry
	Summary   lifecycle.Summary
	Percent   int
	Generated string
	Proposals []proposalView
}

type proposalView struct {
	Proposal lifecycle.Proposal
	State    lifecycle.State
	Events   []lifecycle.Event
	Allowed  string
}

func statusCSV(statuses []lifecycle.Status) string {
	values := make([]string, 0, len(statuses))
	for _, status := range statuses {
		values = append(values, string(status))
	}
	return strings.Join(values, ",")
}

func statusLabel(status lifecycle.Status) string {
	label := strings.ReplaceAll(string(status), "_", " ")
	if label == "" {
		return label
	}
	return strings.ToUpper(label[:1]) + label[1:]
}

func eventDate(value string) string {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return value
	}
	return parsed.UTC().Format("2 Jan 2006")
}

func joinStrings(values []string) string {
	return strings.Join(values, ", ")
}

func eventTime(value string) string {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return ""
	}
	return parsed.UTC().Format("15:04 UTC")
}

const pageTemplate = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Registry.PublicBody}} · Assembly</title>
<style>
:root {
  color-scheme: light dark;
  --background: #f6f6f5;
  --surface: #ffffff;
  --surface-soft: #e8e8e6;
  --text: #181818;
  --muted: #676765;
  --faint: #9a9a96;
  --inverse: #f4f4f3;
  --inverse-text: #171717;
  --focus: #555553;
}
[data-theme="dark"] {
  --background: #111111;
  --surface: #191919;
  --surface-soft: #282828;
  --text: #eeeeec;
  --muted: #a2a29f;
  --faint: #676765;
  --inverse: #eeeeec;
  --inverse-text: #141414;
  --focus: #bbbbB7;
}
@media (prefers-color-scheme: dark) {
  :root:not([data-theme="light"]) {
    --background: #111111;
    --surface: #191919;
    --surface-soft: #282828;
    --text: #eeeeec;
    --muted: #a2a29f;
    --faint: #676765;
    --inverse: #eeeeec;
    --inverse-text: #141414;
    --focus: #bbbbB7;
  }
}
* { box-sizing: border-box; }
html { background: var(--background); }
body {
  margin: 0;
  min-height: 100vh;
  background: var(--background);
  color: var(--text);
  font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  font-size: 16px;
  line-height: 1.5;
}
main, .nav-inner, .footer-inner {
  width: min(1120px, calc(100% - 32px));
  margin: 0 auto;
}
main { padding: 34px 0 64px; }
.skip-link {
  position: absolute;
  top: 8px;
  left: 8px;
  z-index: 100;
  transform: translateY(-180%);
  padding: 8px 10px;
  background: var(--text);
  color: var(--background);
  border-radius: 4px;
  text-decoration: none;
}
.skip-link:focus { transform: none; }
a { color: inherit; text-decoration-thickness: 1px; text-underline-offset: 3px; }
a:hover { color: var(--muted); }
button, input, select {
  height: 38px;
  font: inherit;
  color: var(--text);
  background: var(--surface-soft);
  border: 0;
  border-radius: 4px;
  padding: 0 12px;
  outline: none;
}
button { cursor: pointer; }
button:focus-visible, input:focus-visible, select:focus-visible, textarea:focus-visible, a:focus-visible {
  outline: 2px solid var(--focus);
  outline-offset: 2px;
}
.nav {
  position: sticky;
  top: 0;
  z-index: 20;
  background: var(--background);
  border-bottom: 1px solid var(--surface-soft);
}
.nav-inner {
  min-height: 56px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  position: relative;
}
.brand {
  color: var(--text);
  font-weight: 650;
  text-decoration: none;
  white-space: nowrap;
}
.nav-links { display: flex; align-items: center; gap: 2px; }
.nav-links a, .nav-links button {
  display: inline-flex;
  align-items: center;
  height: auto;
  min-height: 32px;
  padding: 5px 9px;
  border-radius: 4px;
  color: var(--muted);
  font-size: 0.92rem;
  text-decoration: none;
  background: transparent;
}
.nav-links a:hover, .nav-links button:hover { color: var(--text); background: var(--surface-soft); }
.menu-button { display: none; }
.header { padding: 8px 0 26px; }
.eyebrow {
  margin: 0 0 7px;
  color: var(--muted);
  font-size: 0.78rem;
  font-weight: 650;
  letter-spacing: 0.1em;
  text-transform: uppercase;
}
h1 {
  margin: 0 0 8px;
  font-size: clamp(1.7rem, 4vw, 2.5rem);
  line-height: 1.1;
  letter-spacing: -0.03em;
  font-weight: 640;
}
.subtitle { max-width: 680px; margin: 0; color: var(--muted); }
.result-count { color: var(--muted); font-size: 0.9rem; }
.controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 12px 0;
  border-top: 1px solid var(--surface-soft);
  border-bottom: 1px solid var(--surface-soft);
}
input { width: min(360px, 100%); }
.metrics {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 0;
  margin: 0 0 8px;
  border-bottom: 1px solid var(--surface-soft);
}
.metric { padding: 16px 14px 18px; }
.metric + .metric { border-left: 1px solid var(--surface-soft); }
.metric strong {
  display: block;
  margin-bottom: 2px;
  font-size: 1.7rem;
  line-height: 1.1;
  font-weight: 620;
}
.metric span { color: var(--muted); font-size: 0.9rem; }
.proposal {
  padding: 26px 0 8px;
  border-bottom: 1px solid var(--surface-soft);
}
.proposal-top {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: start;
  gap: 20px;
  margin-bottom: 10px;
}
h2 {
  margin: 0;
  font-size: 1.25rem;
  line-height: 1.2;
  letter-spacing: -0.015em;
  font-weight: 630;
}
.status {
  padding: 5px 8px;
  border-radius: 4px;
  background: var(--surface-soft);
  color: var(--muted);
  font-size: 0.82rem;
  white-space: nowrap;
}
.status.overdue { background: var(--inverse-text); color: var(--inverse); }
.summary-text { max-width: 780px; margin: 0 0 6px; }
.meta { margin: 0 0 18px; color: var(--muted); font-size: 0.9rem; }
.timeline { margin: 0; padding: 0; list-style: none; }
.event {
  display: grid;
  grid-template-columns: 118px minmax(0, 1fr);
  gap: 22px;
  padding: 15px 0;
}
.event + .event { border-top: 1px solid var(--surface-soft); }
.event-date { color: var(--muted); font-size: 0.88rem; }
.event-date span { display: block; color: var(--faint); font-size: 0.76rem; }
.event-status {
  margin: 0 0 3px;
  font-size: 0.78rem;
  font-weight: 650;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
.event p { margin: 0 0 6px; }
.event .details { color: var(--muted); font-size: 0.9rem; }
.evidence { display: flex; flex-wrap: wrap; gap: 7px 14px; margin-top: 7px; font-size: 0.9rem; }
details { margin-top: 7px; color: var(--faint); font-size: 0.8rem; }
summary { cursor: pointer; }
code { display: block; margin-top: 6px; word-break: break-all; font-size: 0.72rem; }
.operations {
  padding: 24px 0 26px;
  border-bottom: 1px solid var(--surface-soft);
}
.operations-header {
  display: flex;
  justify-content: space-between;
  align-items: end;
  gap: 18px;
  margin-bottom: 14px;
}
.operations h2, .operations h3 {
  margin: 0;
  font-size: 1.15rem;
  font-weight: 630;
}
.operations-header p { margin: 3px 0 0; color: var(--muted); font-size: 0.92rem; }
.form-hint { margin: 0; color: var(--faint); font-size: 0.82rem; }
.setup-hint {
  margin: 0 0 10px;
  padding: 10px 12px;
  background: var(--surface-soft);
  border-radius: 4px;
  color: var(--muted);
  font-size: 0.9rem;
}
.operation-tabs { display: flex; flex-wrap: wrap; gap: 6px; }
.operation-tab {
  height: 34px;
  padding: 0 11px;
  background: transparent;
  color: var(--muted);
}
.operation-tab.active { background: var(--surface-soft); color: var(--text); }
.operations-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 260px;
  gap: 34px;
  align-items: start;
}
.operation-panel[hidden] { display: none; }
.operations-context {
  color: var(--muted);
  font-size: 0.9rem;
}
.operations-context h3 {
  margin: 0 0 8px;
  color: var(--text);
  font-size: 0.92rem;
  font-weight: 630;
}
.operations-context ul { margin: 0; padding: 0; list-style: none; }
.operations-context li { padding: 8px 0; border-top: 1px solid var(--surface-soft); }
.operations-context strong { display: block; color: var(--text); font-weight: 560; }
.operations-context span { display: block; font-size: 0.82rem; }
.operation-panel form {
  display: grid;
  gap: 10px;
  max-width: 780px;
  padding-top: 4px;
}
.operation-panel label {
  display: grid;
  gap: 5px;
  color: var(--muted);
  font-size: 0.86rem;
}
.operation-panel input, .operation-panel select, .operation-panel textarea {
  width: 100%;
  height: auto;
  min-height: 38px;
  font: inherit;
  color: var(--text);
  background: var(--surface-soft);
  border: 0;
  border-radius: 4px;
  padding: 9px 10px;
  outline: none;
}
.operation-panel textarea { min-height: 92px; resize: vertical; }
.operation-panel button[type="submit"] {
  width: fit-content;
  height: 38px;
  padding: 0 14px;
  background: var(--inverse);
  color: var(--inverse-text);
  font-weight: 620;
}
.form-row { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
.proposal-evidence { margin: -10px 0 16px; }
.empty { padding: 30px 0; color: var(--muted); }
.site-footer {
  background: var(--surface);
  border-top: 1px solid var(--surface-soft);
  color: var(--muted);
}
.footer-inner { padding: 28px 0; }
.footer-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) repeat(2, minmax(130px, 0.6fr));
  gap: 24px;
}
.site-footer strong { display: block; margin-bottom: 5px; color: var(--text); }
.site-footer span { display: block; margin-bottom: 5px; color: var(--faint); font-size: 0.78rem; text-transform: uppercase; letter-spacing: 0.08em; }
.site-footer p { margin: 0; font-size: 0.9rem; }
.footer-links { display: grid; gap: 4px; }
.footer-links a { color: var(--muted); text-decoration: none; }
.footer-links a:hover { color: var(--text); }
.generated { margin-top: 20px; color: var(--faint); font-size: 0.8rem; }
@media (max-width: 680px) {
  main, .nav-inner, .footer-inner { width: min(1120px, calc(100% - 24px)); }
  .menu-button { display: block; }
  .nav-links {
    position: absolute;
    top: calc(100% + 1px);
    right: 0;
    display: none;
    flex-direction: column;
    align-items: stretch;
    min-width: 180px;
    padding: 6px;
    background: var(--surface);
    border: 1px solid var(--surface-soft);
    border-radius: 4px;
  }
  .nav-links.open { display: flex; }
  .nav-links a, .nav-links button { text-align: left; }
  .controls { align-items: stretch; flex-direction: column; }
  input, select { width: 100%; }
  .metrics { grid-template-columns: 1fr; }
  .metric + .metric { border-left: 0; border-top: 1px solid var(--surface-soft); }
  .proposal-top { grid-template-columns: 1fr; }
  .status { justify-self: start; }
  .event { grid-template-columns: 1fr; gap: 4px; }
  .footer-grid { grid-template-columns: 1fr; }
  .operations-header { align-items: stretch; flex-direction: column; }
  .operations-layout { grid-template-columns: 1fr; }
  .form-row { grid-template-columns: 1fr; }
}
</style>
</head>
<body>
<a class="skip-link" href="#content">Skip to content</a>
<nav class="nav" aria-label="Primary navigation">
<div class="nav-inner">
  <a class="brand" href="/">Assembly · {{.Registry.PublicBody}}</a>
  <button class="menu-button" id="menuToggle" type="button" aria-expanded="false" aria-controls="navLinks">Menu</button>
  <div class="nav-links" id="navLinks">
    <a href="/#overview">Overview</a>
    <a href="/#proposals">Proposals</a>
    <a href="/operations"{{if eq .Mode "operations"}} aria-current="page"{{end}}>Operations</a>
    <a href="/registry.json">Registry</a>
    <a href="/#about">About</a>
    <button id="themeToggle" type="button">Switch theme</button>
  </div>
</div>
</nav>
<main id="content">
<header class="header">
{{if eq .Mode "operations"}}
  <p class="eyebrow">Registry operations</p>
  <h1>{{.Registry.PublicBody}}</h1>
  <p class="subtitle">Create actors, register proposals, and append lifecycle events. Public records remain readable without authentication.</p>
{{else}}
  <p class="eyebrow">Public implementation record</p>
  <h1>{{.Registry.Jurisdiction}}</h1>
  <p class="subtitle">Track what was proposed, what was accepted, what changed, what was funded, and what was actually implemented.</p>
{{end}}
</header>
<p class="notice" id="notice" role="status" aria-live="polite" hidden></p>

{{if eq .Mode "dashboard"}}
<div class="controls" id="overview" aria-label="Dashboard controls">
  <input id="search" type="search" placeholder="Search proposals" aria-label="Search proposals">
  <select id="statusFilter" aria-label="Filter proposals by status">
    <option value="all">All statuses</option>
    <option value="overdue">Currently overdue</option>
    <option value="completed-late">Implemented late</option>
    <option value="proposed">Proposed</option>
    <option value="acknowledged">Acknowledged</option>
    <option value="accepted">Accepted</option>
    <option value="modified">Modified</option>
    <option value="budgeted">Budgeted</option>
    <option value="implementation_started">Implementation started</option>
    <option value="stalled">Stalled</option>
    <option value="implemented">Implemented</option>
    <option value="evaluated">Evaluated</option>
    <option value="rejected">Rejected</option>
    <option value="withdrawn">Withdrawn</option>
  </select>
  <span class="result-count" id="resultCount" aria-live="polite"></span>
</div>

<section class="metrics" aria-label="Registry summary">
  <div class="metric"><strong>{{.Summary.TotalProposals}}</strong><span>proposals</span></div>
  <div class="metric"><strong>{{.Summary.OverdueCount}}</strong><span>currently overdue</span></div>
  <div class="metric"><strong>{{.Summary.CompletedLateCount}}</strong><span>implemented late</span></div>
  <div class="metric"><strong>{{.Percent}}%</strong><span>implemented of actionable</span></div>
</section>
<p class="empty" id="noFilterResults" role="status" hidden>No proposals match the current search and status filter.</p>
{{end}}

{{if eq .Mode "operations"}}
<section class="operations" id="operations" aria-labelledby="operationsTitle">
  <div class="operations-header">
    <div>
      <h2 id="operationsTitle">Operations</h2>
      <p>Create the public record, register responsible actors, and append lifecycle events.</p>
    </div>
    <div class="operation-tabs" role="tablist" aria-label="Registry operations">
      <button class="operation-tab active" id="tab-event" role="tab" aria-selected="true" aria-controls="panel-event" type="button" data-operation="event">Record event</button>
      <button class="operation-tab" id="tab-correction" role="tab" aria-selected="false" tabindex="-1" aria-controls="panel-correction" type="button" data-operation="correction">Correct event</button>
      <button class="operation-tab" id="tab-proposal" role="tab" aria-selected="false" tabindex="-1" aria-controls="panel-proposal" type="button" data-operation="proposal">Add proposal</button>
      <button class="operation-tab" id="tab-actor" role="tab" aria-selected="false" tabindex="-1" aria-controls="panel-actor" type="button" data-operation="actor">Add actor</button>
      <button class="operation-tab" id="tab-import" role="tab" aria-selected="false" tabindex="-1" aria-controls="panel-import" type="button" data-operation="import">Import events</button>
      <button class="operation-tab" id="tab-settings" role="tab" aria-selected="false" tabindex="-1" aria-controls="panel-settings" type="button" data-operation="settings">Settings</button>
    </div>
  </div>

  <div class="operations-layout">
  <div class="operation-panels">
  <div class="operation-panel" id="panel-event" role="tabpanel" aria-labelledby="tab-event" data-panel="event">
    {{if not .Registry.Actors}}<p class="setup-hint">Add an accountable actor before recording lifecycle events.</p>{{end}}
    {{if not .Proposals}}<p class="setup-hint">Register a proposal before recording lifecycle events.</p>{{end}}
    <form method="post" action="/events">
      <div class="form-row">
        <label>Proposal<select id="eventProposal" name="proposalId" required>{{range .Proposals}}<option value="{{.Proposal.ID}}" data-allowed="{{.Allowed}}">{{.Proposal.Title}}</option>{{end}}</select></label>
        <label>Status<select id="eventStatus" name="status" aria-describedby="transitionHint" required><option value="acknowledged">Acknowledged</option><option value="accepted">Accepted</option><option value="modified">Modified</option><option value="rejected">Rejected</option><option value="budgeted">Budgeted</option><option value="implementation_started">Implementation started</option><option value="stalled">Stalled</option><option value="implemented">Implemented</option><option value="evaluated">Evaluated</option><option value="withdrawn">Withdrawn</option></select></label>
      </div>
      <p class="form-hint" id="transitionHint"></p>
      <label>Actor<select name="actorId" required>{{range .Registry.Actors}}<option value="{{.ID}}">{{.Name}} · {{.Role}}</option>{{end}}</select></label>
      <label>Public rationale<textarea name="rationale" required placeholder="State the official reason and what happens next"></textarea></label>
      <div class="form-row">
        <label>Implementation deadline<input name="implementationDeadline" type="datetime-local" aria-describedby="eventTimeHint"></label>
        <label>Event time<input name="occurredAt" type="datetime-local" aria-describedby="eventTimeHint"></label>
      </div>
      <p class="form-hint" id="eventTimeHint">Times are entered in local time and publicly displayed in UTC.</p>
      <label>Cost estimate<input name="costEstimate" placeholder="Optional public cost estimate"></label>
      <label>Modification summary<input name="modificationSummary" placeholder="Required when status is modified"></label>
      <p class="form-hint" id="evidenceHint">Evidence is required for budgeted, implemented, and evaluated claims.</p>
      <div class="form-row">
        <label>Evidence label<input id="evidenceLabel" name="evidenceLabel" aria-describedby="evidenceHint" placeholder="Council minutes, budget line, evaluation"></label>
        <label>Evidence URL<input id="evidenceUrl" name="evidenceUrl" type="url" aria-describedby="evidenceHint" placeholder="https://"></label>
      </div>
      <button id="eventSubmit" type="submit">Record event</button>
    </form>
  </div>

  <div class="operation-panel" id="panel-correction" role="tabpanel" aria-labelledby="tab-correction" data-panel="correction" hidden>
    {{if not .Proposals}}<p class="setup-hint">Register a proposal and lifecycle event before correcting records.</p>{{end}}
    <form method="post" action="/corrections">
      <label>Event to correct<select id="correctionTarget" name="correctsEventId" aria-describedby="correctionTargetHint" required>{{range .Proposals}}{{$proposal := .}}{{range .Events}}{{if eq .CorrectsEventID ""}}<option value="{{.ID}}" data-status="{{.Status}}">{{$proposal.Proposal.Title}} · {{statusLabel .Status}} · {{eventDate .OccurredAt}} · {{.ID}}</option>{{end}}{{end}}{{end}}</select></label>
      <p class="form-hint" id="correctionTargetHint">Corrections preserve the original event and do not advance the lifecycle.</p>
      <label>Actor<select name="actorId" required>{{range .Registry.Actors}}<option value="{{.ID}}">{{.Name}} · {{.Role}}</option>{{end}}</select></label>
      <label>Correction summary<textarea name="correctionSummary" required placeholder="Explain what was wrong and why this correction is needed"></textarea></label>
      <label>Corrected public rationale<textarea name="rationale" required placeholder="Replacement public rationale for the corrected event"></textarea></label>
      <div class="form-row">
        <label>Correction time<input name="occurredAt" type="datetime-local" aria-describedby="correctionTimeHint"></label>
        <label>Implementation deadline<input id="correctionDeadline" name="implementationDeadline" type="datetime-local" aria-describedby="correctionTimeHint"></label>
      </div>
      <p class="form-hint" id="correctionTimeHint">Correction time is entered in local time. Deadline availability depends on the corrected event status.</p>
      <label>Cost estimate<input name="costEstimate" placeholder="Optional corrected public cost estimate"></label>
      <label>Modification summary<input id="correctionModification" name="modificationSummary" placeholder="Required when correcting a modified event"></label>
      <p class="form-hint" id="correctionEvidenceHint">Evidence is required when correcting budgeted, implemented, or evaluated claims.</p>
      <div class="form-row">
        <label>Evidence label<input id="correctionEvidenceLabel" name="evidenceLabel" aria-describedby="correctionEvidenceHint" placeholder="Council minutes, budget line, evaluation"></label>
        <label>Evidence URL<input id="correctionEvidenceUrl" name="evidenceUrl" type="url" aria-describedby="correctionEvidenceHint" placeholder="https://"></label>
      </div>
      <button type="submit">Record correction</button>
    </form>
  </div>

  <div class="operation-panel" id="panel-proposal" role="tabpanel" aria-labelledby="tab-proposal" data-panel="proposal" hidden>
    {{if not .Registry.Actors}}<p class="setup-hint">Add an accountable actor before registering proposals.</p>{{end}}
    <form method="post" action="/proposals">
      <label>Title<input name="title" required maxlength="160" placeholder="Short public title"></label>
      <label>Summary<textarea name="summary" required placeholder="Plain-language description of the proposal"></textarea></label>
      <label>Registering actor<select name="actorId" required>{{range .Registry.Actors}}<option value="{{.ID}}">{{.Name}} · {{.Role}}</option>{{end}}</select></label>
      <div class="form-row">
        <label>Submission time<input name="submittedAt" type="datetime-local" aria-describedby="proposalTimeHint"></label>
        <label>Source process<input name="sourceProcess" required placeholder="Participatory budgeting, citizens assembly"></label>
      </div>
      <p class="form-hint" id="proposalTimeHint">Submission time is entered in local time and publicly displayed in UTC.</p>
      <label>Topics<input name="topics" placeholder="transport, housing, care"></label>
      <button type="submit">Create proposal</button>
    </form>
  </div>

  <div class="operation-panel" id="panel-actor" role="tabpanel" aria-labelledby="tab-actor" data-panel="actor" hidden>
    <form method="post" action="/actors">
      <div class="form-row">
        <label>Name<input name="name" required maxlength="120" placeholder="Office, department, or authorized body"></label>
        <label>Role<input name="role" required maxlength="120" placeholder="Registry steward, implementation authority"></label>
      </div>
      <label>Public contact<input name="publicContact" type="email" placeholder="Optional public contact"></label>
      <button type="submit">Add actor</button>
    </form>
  </div>

  <div class="operation-panel" id="panel-import" role="tabpanel" aria-labelledby="tab-import" data-panel="import" hidden>
    <form method="post" action="/import-events" enctype="multipart/form-data">
      <label>Lifecycle events JSON<input name="eventsFile" type="file" accept="application/json,.json" aria-describedby="importHint" required></label>
      <p class="form-hint" id="importHint">Upload a chronological array of lifecycle events. The import is validated and rejected atomically if any transition is invalid.</p>
      <button type="submit">Import events</button>
    </form>
  </div>

  <div class="operation-panel" id="panel-settings" role="tabpanel" aria-labelledby="tab-settings" data-panel="settings" hidden>
    <form method="post" action="/settings">
      <div class="form-row">
        <label>Jurisdiction<input name="jurisdiction" required maxlength="160" value="{{.Registry.Jurisdiction}}"></label>
        <label>Public body<input name="publicBody" required maxlength="160" value="{{.Registry.PublicBody}}"></label>
      </div>
      <button type="submit">Save settings</button>
    </form>
  </div>
  </div>

  <aside class="operations-context" aria-label="Current registry actors">
    <h3>Accountable actors</h3>
    {{if .Registry.Actors}}
    <ul>
    {{range .Registry.Actors}}
      <li><strong>{{.Name}}</strong><span>{{.Role}}</span>{{if .PublicContact}}<span>{{.PublicContact}}</span>{{end}}</li>
    {{end}}
    </ul>
    {{else}}
    <p>No actors are registered yet. Add a steward or implementation authority before creating records.</p>
    {{end}}
  </aside>
  </div>
</section>
{{end}}

{{if eq .Mode "dashboard"}}
{{if .Proposals}}
<div id="proposals">
{{range .Proposals}}
<section class="proposal" id="proposal-{{.Proposal.ID}}" data-status="{{.State.Status}}" data-overdue="{{.State.Overdue}}" data-completed-late="{{.State.CompletedLate}}" data-search="{{.Proposal.Title}} {{.Proposal.Summary}} {{.Proposal.SourceProcess}} {{joinStrings .Proposal.Topics}}">
  <div class="proposal-top">
    <h2>{{.Proposal.Title}}</h2>
    <span class="status{{if .State.Overdue}} overdue{{end}}">{{statusLabel .State.Status}}{{if .State.Overdue}} · overdue{{end}}{{if .State.CompletedLate}} · completed late{{end}}</span>
  </div>
  <p class="summary-text">{{.Proposal.Summary}}</p>
  <p class="meta">{{.Proposal.SourceProcess}}{{if .Proposal.Topics}} · {{joinStrings .Proposal.Topics}}{{end}} · <a href="#proposal-{{.Proposal.ID}}">Permalink</a></p>
  {{if .Proposal.EvidenceRefs}}<div class="evidence proposal-evidence">{{range .Proposal.EvidenceRefs}}<a href="{{.URL}}">{{.Label}}</a>{{end}}</div>{{end}}
  <ol class="timeline">
  {{range .Events}}
    <li class="event" id="event-{{.ID}}">
      <div class="event-date"><time datetime="{{.OccurredAt}}">{{eventDate .OccurredAt}}</time><span>{{eventTime .OccurredAt}}</span></div>
      <div>
        <p class="event-status">{{if .CorrectsEventID}}Correction{{else}}{{statusLabel .Status}}{{end}}{{with correctionFor .ID}} · <a href="#event-{{.}}">corrected</a>{{end}}</p>
        {{if .CorrectsEventID}}<p class="details">Corrects <a href="#event-{{.CorrectsEventID}}">{{.CorrectsEventID}}</a></p><p class="details">Correction: {{.CorrectionSummary}}</p><p class="details">Corrected rationale</p>{{end}}
        <p>{{.Rationale}}</p>
        <p class="details">Recorded by {{actorName .ActorID}}</p>
        {{if .ModificationSummary}}<p class="details">Modification: {{.ModificationSummary}}</p>{{end}}
        {{if .ImplementationDeadline}}<p class="details">Deadline: <time datetime="{{.ImplementationDeadline}}">{{eventDate .ImplementationDeadline}}</time></p>{{end}}
        {{if .CostEstimate}}<p class="details">Cost: {{.CostEstimate}}</p>{{end}}
        {{if .EvidenceRefs}}<div class="evidence">{{range .EvidenceRefs}}<a href="{{.URL}}">{{.Label}}</a>{{end}}</div>{{end}}
        <details><summary>Integrity hash</summary><code>{{.Hash}}</code></details>
      </div>
    </li>
  {{end}}
  </ol>
</section>
{{end}}
</div>
{{else}}
<div class="empty">No proposals are currently registered.</div>
{{end}}
{{end}}

</main>
<footer class="site-footer" id="about">
<div class="footer-inner">
  <div class="footer-grid">
    <div>
      <strong>Assembly</strong>
      <p>A public accountability record for participatory proposals, official responses, implementation commitments, and outcome evidence.</p>
    </div>
    <div>
      <span>Record</span>
      <div class="footer-links">
        <a href="/#overview">Overview</a>
        <a href="/#proposals">Proposals</a>
        <a href="/registry.json">Registry JSON</a>
      </div>
    </div>
    <div>
      <span>Project</span>
      <div class="footer-links">
        <a href="https://github.com/Circuitism/assembly">Source</a>
        <a href="https://github.com/Circuitism/aligned">Aligned projects</a>
      </div>
    </div>
  </div>
  <p class="generated">Generated {{.Generated}}</p>
</div>
</footer>
<script>
const notice = document.getElementById('notice');
const saved = new URLSearchParams(location.search).get('saved');
const savedMessages = {
  actor: 'Actor added to the registry.',
  proposal: 'Proposal registered with a proposed genesis event.',
  event: 'Lifecycle event recorded and hash-linked.',
  import: 'Lifecycle events imported and hash-linked.',
  correction: 'Correction recorded and hash-linked.',
  settings: 'Registry settings saved.'
};
if (saved && savedMessages[saved]) {
  notice.textContent = saved === 'import' ? savedMessages[saved] + ' (' + (new URLSearchParams(location.search).get('count') || 0) + ' events)' : savedMessages[saved];
  notice.hidden = false;
  history.replaceState(null, '', location.pathname + location.hash);
}
const root = document.documentElement;
const savedTheme = localStorage.getItem('assembly-theme');
if (savedTheme) root.dataset.theme = savedTheme;
const themeToggle = document.getElementById('themeToggle');
function syncThemeToggle() {
  const currentlyDark = root.dataset.theme === 'dark' || (!root.dataset.theme && matchMedia('(prefers-color-scheme: dark)').matches);
  themeToggle.setAttribute('aria-pressed', String(currentlyDark));
  themeToggle.textContent = currentlyDark ? 'Use light theme' : 'Use dark theme';
}
syncThemeToggle();
themeToggle.addEventListener('click', () => {
  const currentlyDark = root.dataset.theme === 'dark' || (!root.dataset.theme && matchMedia('(prefers-color-scheme: dark)').matches);
  root.dataset.theme = currentlyDark ? 'light' : 'dark';
  localStorage.setItem('assembly-theme', root.dataset.theme);
  syncThemeToggle();
});
const menuToggle = document.getElementById('menuToggle');
const navLinks = document.getElementById('navLinks');
menuToggle.addEventListener('click', () => {
  const open = navLinks.classList.toggle('open');
  menuToggle.setAttribute('aria-expanded', String(open));
});
navLinks.addEventListener('click', (event) => {
  if (event.target.tagName === 'A') {
    navLinks.classList.remove('open');
    menuToggle.setAttribute('aria-expanded', 'false');
  }
});
const statusFilter = document.getElementById('statusFilter');
const search = document.getElementById('search');
const proposals = [...document.querySelectorAll('.proposal')];
if (statusFilter && search) {
  function applyFilters() {
    const status = statusFilter.value;
    const query = search.value.trim().toLowerCase();
    let visibleCount = 0;
    proposals.forEach((proposal) => {
      const statusMatches = status === 'all' ||
        (status === 'overdue' && proposal.dataset.overdue === 'true') ||
        (status === 'completed-late' && proposal.dataset.completedLate === 'true') ||
        proposal.dataset.status === status;
      const searchMatches = query === '' || proposal.dataset.search.toLowerCase().includes(query);
      proposal.hidden = !statusMatches || !searchMatches;
      if (!proposal.hidden) visibleCount += 1;
    });
    const noResults = document.getElementById('noFilterResults');
    if (noResults) noResults.hidden = visibleCount !== 0;
    const resultCount = document.getElementById('resultCount');
    if (resultCount) resultCount.textContent = visibleCount + ' of ' + proposals.length + ' proposals';
  }
  statusFilter.addEventListener('change', applyFilters);
  search.addEventListener('input', applyFilters);
  applyFilters();
}
const operationTabs = [...document.querySelectorAll('.operation-tab')];
const operationPanels = [...document.querySelectorAll('.operation-panel')];
operationTabs.forEach((tab, index) => {
  tab.addEventListener('keydown', (event) => {
    let next = null;
    if (event.key === 'ArrowRight') next = operationTabs[(index + 1) % operationTabs.length];
    if (event.key === 'ArrowLeft') next = operationTabs[(index - 1 + operationTabs.length) % operationTabs.length];
    if (event.key === 'Home') next = operationTabs[0];
    if (event.key === 'End') next = operationTabs[operationTabs.length - 1];
    if (!next) return;
    event.preventDefault();
    next.focus();
    next.click();
  });
  tab.addEventListener('click', () => {
    operationTabs.forEach((item) => {
      item.classList.toggle('active', item === tab);
      item.setAttribute('aria-selected', String(item === tab));
      item.tabIndex = item === tab ? 0 : -1;
    });
    operationPanels.forEach((panel) => { panel.hidden = panel.dataset.panel !== tab.dataset.operation; });
  });
});
const correctionTarget = document.getElementById('correctionTarget');
if (correctionTarget) {
  const correctionDeadline = document.getElementById('correctionDeadline');
  const correctionModification = document.getElementById('correctionModification');
  const correctionEvidenceLabel = document.getElementById('correctionEvidenceLabel');
  const correctionEvidenceUrl = document.getElementById('correctionEvidenceUrl');
  const correctionTargetHint = document.getElementById('correctionTargetHint');
  function updateCorrectionFields() {
    const selected = correctionTarget.selectedOptions[0];
    const status = selected ? selected.dataset.status : '';
    const evidenceRequired = ['budgeted', 'implemented', 'evaluated'].includes(status);
    correctionEvidenceLabel.required = evidenceRequired;
    correctionEvidenceUrl.required = evidenceRequired;
    const modified = status === 'modified';
    correctionModification.disabled = !modified;
    correctionModification.required = modified;
    const deadlineAllowed = ['accepted', 'modified', 'budgeted', 'implementation_started', 'stalled'].includes(status);
    correctionDeadline.disabled = !deadlineAllowed;
    correctionTargetHint.textContent = status ? 'This correction preserves status ' + status.replaceAll('_', ' ') + ' and does not advance the lifecycle.' : 'Corrections preserve the original event and do not advance the lifecycle.';
  }
  correctionTarget.addEventListener('change', updateCorrectionFields);
  updateCorrectionFields();
}
const eventProposal = document.getElementById('eventProposal');
const eventStatus = document.getElementById('eventStatus');
const eventSubmit = document.getElementById('eventSubmit');
const eventActor = document.querySelector('select[name="actorId"]');
if (eventProposal && eventStatus && eventSubmit) {
  function updateAllowedStatuses() {
    const selected = eventProposal.selectedOptions[0];
    const allowed = selected ? selected.dataset.allowed.split(',').filter(Boolean) : [];
    const transitionHint = document.getElementById('transitionHint');
    if (!selected) {
      transitionHint.textContent = 'No proposals are registered. Add a proposal before recording lifecycle events.';
    } else {
      transitionHint.textContent = allowed.length === 0 ? 'This proposal is in a terminal state. No further lifecycle transitions are available.' : '';
    }
    let firstAllowed = null;
    [...eventStatus.options].forEach((option) => {
      const isAllowed = allowed.includes(option.value);
      option.hidden = !isAllowed;
      option.disabled = !isAllowed;
      if (isAllowed && !firstAllowed) firstAllowed = option;
    });
    if (firstAllowed) eventStatus.value = firstAllowed.value;
    eventSubmit.disabled = allowed.length === 0 || !eventActor || eventActor.options.length === 0;
  }
  eventProposal.addEventListener('change', updateAllowedStatuses);
  const evidenceLabelInput = document.getElementById('evidenceLabel');
  const evidenceUrlInput = document.getElementById('evidenceUrl');
  const modificationInput = document.querySelector('input[name="modificationSummary"]');
  const deadlineInput = document.querySelector('input[name="implementationDeadline"]');
  function updateStatusFields() {
    const evidenceRequired = ['budgeted', 'implemented', 'evaluated'].includes(eventStatus.value);
    evidenceLabelInput.required = evidenceRequired;
    evidenceUrlInput.required = evidenceRequired;
    const modified = eventStatus.value === 'modified';
    modificationInput.disabled = !modified;
    modificationInput.required = modified;
    const deadlineAllowed = ['accepted', 'modified', 'budgeted', 'implementation_started', 'stalled'].includes(eventStatus.value);
    deadlineInput.disabled = !deadlineAllowed;
  }
  eventStatus.addEventListener('change', updateStatusFields);
  updateAllowedStatuses();
  updateStatusFields();
}
</script>
</body>
</html>`

func renderPage(r lifecycle.Registry, now time.Time, mode string) ([]byte, error) {
	views := make([]proposalView, 0)
	for _, proposal := range r.Proposals {
		current := lifecycle.CurrentStatus(r, proposal.ID)
		views = append(views, proposalView{
			Proposal: proposal,
			State:    lifecycle.DeriveState(r, proposal.ID, now),
			Events:   lifecycle.ProposalEvents(r, proposal.ID),
			Allowed:  statusCSV(lifecycle.AllowedTransitions(current)),
		})
	}
	functions := template.FuncMap{
		"statusLabel": statusLabel,
		"eventDate":   eventDate,
		"eventTime":   eventTime,
		"joinStrings": joinStrings,
		"correctionFor": func(id string) string {
			for _, event := range r.Events {
				if event.CorrectsEventID == id {
					return event.ID
				}
			}
			return ""
		},
		"actorName": func(id string) string {
			for _, actor := range r.Actors {
				if actor.ID == id {
					return actor.Name
				}
			}
			return "Unknown actor"
		},
	}
	tpl, err := template.New("page").Funcs(functions).Parse(pageTemplate)
	if err != nil {
		return nil, err
	}
	summary := lifecycle.Summarize(r, now)
	var out bytes.Buffer
	err = tpl.Execute(&out, page{
		Mode:      mode,
		Registry:  r,
		Summary:   summary,
		Percent:   int(summary.ImplementationRate*100 + 0.5),
		Generated: now.Format("2 Jan 2006 15:04 UTC"),
		Proposals: views,
	})
	return out.Bytes(), err
}

func Dashboard(r lifecycle.Registry, now time.Time) ([]byte, error) {
	return renderPage(r, now, "dashboard")
}

func Operations(r lifecycle.Registry, now time.Time) ([]byte, error) {
	return renderPage(r, now, "operations")
}
