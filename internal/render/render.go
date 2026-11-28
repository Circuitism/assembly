package render

import (
	"bytes"
	"html/template"
	"strings"
	"time"

	"github.com/Circuitism/assembly/internal/lifecycle"
)

type page struct {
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
}

func statusLabel(status lifecycle.Status) string {
	return strings.ReplaceAll(string(status), "_", " ")
}

func eventDate(value string) string {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return value
	}
	return parsed.Format("2 Jan 2006")
}

func eventTime(value string) string {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return ""
	}
	return parsed.Format("15:04 UTC")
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
  --background: #f5f5f4;
  --surface: #ffffff;
  --surface-soft: #ececea;
  --text: #181818;
  --muted: #6f6f6c;
  --faint: #a6a6a2;
  --inverse: #f8f8f7;
  --inverse-text: #171717;
  --focus: #555553;
}
[data-theme="dark"] {
  --background: #111111;
  --surface: #1b1b1b;
  --surface-soft: #282828;
  --text: #efefed;
  --muted: #a3a3a0;
  --faint: #686866;
  --inverse: #eeeeec;
  --inverse-text: #141414;
  --focus: #b9b9b5;
}
@media (prefers-color-scheme: dark) {
  :root:not([data-theme="light"]) {
    --background: #111111;
    --surface: #1b1b1b;
    --surface-soft: #282828;
    --text: #efefed;
    --muted: #a3a3a0;
    --faint: #686866;
    --inverse: #eeeeec;
    --inverse-text: #141414;
    --focus: #b9b9b5;
  }
}
* { box-sizing: border-box; }
html { min-height: 100%; background: var(--background); }
body {
  margin: 0;
  min-height: 100vh;
  display: flex;
  justify-content: center;
  background: var(--background);
  color: var(--text);
  font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  font-size: 16px;
  line-height: 1.55;
  text-rendering: optimizeLegibility;
}
main { width: min(1080px, 100%); padding: 18px 20px 72px; }
.nav {
  position: sticky;
  top: 10px;
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 28px;
  padding: 10px 12px;
  background: var(--surface);
  border-radius: 5%;
}
.brand {
  padding: 8px 10px;
  color: var(--text);
  font-weight: 650;
  text-decoration: none;
}
.nav-links {
  display: flex;
  align-items: center;
  gap: 4px;
}
.nav-links a, .nav-links button {
  padding: 8px 11px;
  border-radius: 5%;
  color: var(--muted);
  font-size: 0.92rem;
  text-decoration: none;
  background: transparent;
}
.nav-links a:hover, .nav-links button:hover {
  color: var(--text);
  background: var(--surface-soft);
}
.menu-button { display: none; }
a { color: inherit; text-decoration-thickness: 1px; text-underline-offset: 3px; }
a:hover { color: var(--muted); }
button, input, select {
  font: inherit;
  color: var(--text);
  background: var(--surface-soft);
  border: 0;
  border-radius: 5%;
  padding: 10px 15px;
  outline: none;
}
button { cursor: pointer; }
button:hover, select:hover { filter: brightness(0.96); }
input { min-width: min(320px, 100%); }
button:focus-visible, input:focus-visible, select:focus-visible, a:focus-visible {
  outline: 2px solid var(--focus);
  outline-offset: 3px;
}
.header {
  min-height: 31vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: 12px;
  margin-bottom: 32px;
}
.eyebrow {
  margin: 0;
  color: var(--muted);
  font-size: 0.82rem;
  font-weight: 600;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}
h1 {
  max-width: 820px;
  margin: 0;
  font-size: clamp(2.1rem, 6vw, 4.4rem);
  line-height: 0.98;
  letter-spacing: -0.055em;
  font-weight: 650;
}
.subtitle {
  max-width: 660px;
  margin: 0;
  color: var(--muted);
  font-size: clamp(1rem, 2vw, 1.15rem);
}
.controls {
  display: flex;
  justify-content: center;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 28px;
}
.metrics {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
  margin-bottom: 34px;
}
.metric {
  padding: 22px 18px;
  background: var(--surface);
  border-radius: 5%;
  text-align: center;
}
.metric strong {
  display: block;
  margin-bottom: 4px;
  font-size: clamp(1.8rem, 4vw, 3rem);
  line-height: 1;
  letter-spacing: -0.04em;
  font-weight: 620;
}
.metric span { color: var(--muted); font-size: 0.92rem; }
.proposal {
  margin-bottom: 16px;
  padding: clamp(22px, 4vw, 36px);
  background: var(--surface);
  border-radius: 5%;
}
.proposal-top {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: start;
  gap: 20px;
  margin-bottom: 14px;
}
h2 {
  margin: 0;
  font-size: clamp(1.25rem, 3vw, 1.75rem);
  line-height: 1.15;
  letter-spacing: -0.025em;
  font-weight: 620;
}
.status {
  padding: 7px 11px;
  border-radius: 5%;
  background: var(--surface-soft);
  color: var(--muted);
  font-size: 0.82rem;
  white-space: nowrap;
}
.status.overdue {
  background: var(--inverse-text);
  color: var(--inverse);
}
.summary-text { max-width: 760px; margin: 0 0 8px; color: var(--text); }
.meta { margin: 0 0 24px; color: var(--muted); font-size: 0.92rem; }
.timeline { margin: 0; padding: 0; list-style: none; }
.event {
  display: grid;
  grid-template-columns: 108px minmax(0, 1fr);
  gap: 22px;
  padding: 18px 0;
}
.event + .event { border-top: 1px solid var(--surface-soft); }
.event-date { color: var(--muted); font-size: 0.9rem; }
.event-date span { display: block; color: var(--faint); font-size: 0.78rem; }
.event-status {
  margin: 0 0 4px;
  font-size: 0.82rem;
  font-weight: 650;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
.event p { margin: 0 0 7px; }
.event .details { color: var(--muted); font-size: 0.92rem; }
.evidence { display: flex; flex-wrap: wrap; gap: 8px 14px; margin-top: 8px; font-size: 0.92rem; }
details { margin-top: 8px; color: var(--faint); font-size: 0.82rem; }
summary { cursor: pointer; }
code { display: block; margin-top: 7px; word-break: break-all; font-size: 0.72rem; }
.empty { padding: 40px; background: var(--surface); border-radius: 5%; text-align: center; color: var(--muted); }
.site-footer {
  margin-top: 44px;
  padding: 28px;
  background: var(--surface);
  border-radius: 5%;
  color: var(--muted);
}
.footer-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) repeat(2, minmax(130px, 0.6fr));
  gap: 24px;
}
.site-footer strong { display: block; margin-bottom: 6px; color: var(--text); }
.site-footer span { display: block; margin-bottom: 6px; color: var(--faint); font-size: 0.82rem; text-transform: uppercase; letter-spacing: 0.08em; }
.site-footer p { margin: 0; font-size: 0.92rem; }
.footer-links { display: grid; gap: 5px; }
.footer-links a { color: var(--muted); text-decoration: none; }
.footer-links a:hover { color: var(--text); }
.generated { margin-top: 22px; color: var(--faint); font-size: 0.82rem; }
@media (max-width: 680px) {
  .nav { align-items: flex-start; border-radius: 5%; }
  .menu-button { display: block; }
  .nav-links {
    position: absolute;
    top: calc(100% + 6px);
    right: 20px;
    display: none;
    flex-direction: column;
    align-items: stretch;
    min-width: 180px;
    padding: 8px;
    background: var(--surface);
    border-radius: 5%;
  }
  .nav-links.open { display: flex; }
  .nav-links a, .nav-links button { text-align: left; }
  main { padding: 24px 12px 48px; }
  .header { min-height: 24vh; }
  .metrics { grid-template-columns: 1fr; }
  .proposal-top { grid-template-columns: 1fr; }
  .status { justify-self: start; }
  .event { grid-template-columns: 1fr; gap: 5px; }
  .footer-grid { grid-template-columns: 1fr; }
  input { width: 100%; }
}
</style>
</head>
<body>
<main id="top">
<nav class="nav" aria-label="Primary navigation">
  <a class="brand" href="#top">Assembly · {{.Registry.PublicBody}}</a>
  <button class="menu-button" id="menuToggle" type="button" aria-expanded="false" aria-controls="navLinks">Menu</button>
  <div class="nav-links" id="navLinks">
    <a href="#overview">Overview</a>
    <a href="#proposals">Proposals</a>
    <a href="/registry.json">Registry</a>
    <a href="#about">About</a>
    <button id="themeToggle" type="button">Switch theme</button>
  </div>
</nav>
<header class="header">
  <p class="eyebrow">Public implementation record</p>
  <h1>{{.Registry.Jurisdiction}}</h1>
  <p class="subtitle">Track what was proposed, what was accepted, what changed, what was funded, and what was actually implemented.</p>
</header>

<div class="controls" id="overview" aria-label="Dashboard controls">
  <input id="search" type="search" placeholder="Search proposals" aria-label="Search proposals">
  <select id="statusFilter" aria-label="Filter by status">
    <option value="all">All statuses</option>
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
</div>

<section class="metrics" aria-label="Registry summary">
  <div class="metric"><strong>{{.Summary.TotalProposals}}</strong><span>proposals</span></div>
  <div class="metric"><strong>{{.Summary.OverdueCount}}</strong><span>overdue</span></div>
  <div class="metric"><strong>{{.Percent}}%</strong><span>implemented</span></div>
</section>

{{if .Proposals}}
<div id="proposals">
{{range .Proposals}}
<section class="proposal" data-status="{{.State.Status}}" data-search="{{.Proposal.Title}} {{.Proposal.Summary}} {{.Proposal.SourceProcess}}">
  <div class="proposal-top">
    <h2>{{.Proposal.Title}}</h2>
    <span class="status{{if .State.Overdue}} overdue{{end}}">{{statusLabel .State.Status}}{{if .State.Overdue}} · overdue{{end}}</span>
  </div>
  <p class="summary-text">{{.Proposal.Summary}}</p>
  <p class="meta">{{.Proposal.SourceProcess}}</p>
  <ol class="timeline">
  {{range .Events}}
    <li class="event">
      <div class="event-date">{{eventDate .OccurredAt}}<span>{{eventTime .OccurredAt}}</span></div>
      <div>
        <p class="event-status">{{statusLabel .Status}}</p>
        <p>{{.Rationale}}</p>
        {{if .ModificationSummary}}<p class="details">Modification: {{.ModificationSummary}}</p>{{end}}
        {{if .ImplementationDeadline}}<p class="details">Deadline: {{eventDate .ImplementationDeadline}}</p>{{end}}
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

<footer class="site-footer" id="about">
  <div class="footer-grid">
    <div>
      <strong>Assembly</strong>
      <p>A public accountability record for participatory proposals, official responses, implementation commitments, and outcome evidence.</p>
    </div>
    <div>
      <span>Record</span>
      <div class="footer-links">
        <a href="#overview">Overview</a>
        <a href="#proposals">Proposals</a>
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
</footer>
</main>
<script>
const root = document.documentElement;
const savedTheme = localStorage.getItem('assembly-theme');
if (savedTheme) root.dataset.theme = savedTheme;
document.getElementById('themeToggle').addEventListener('click', () => {
  const currentlyDark = root.dataset.theme === 'dark' || (!root.dataset.theme && matchMedia('(prefers-color-scheme: dark)').matches);
  root.dataset.theme = currentlyDark ? 'light' : 'dark';
  localStorage.setItem('assembly-theme', root.dataset.theme);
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
function applyFilters() {
  const status = statusFilter.value;
  const query = search.value.trim().toLowerCase();
  proposals.forEach((proposal) => {
    const statusMatches = status === 'all' || proposal.dataset.status === status;
    const searchMatches = query === '' || proposal.dataset.search.toLowerCase().includes(query);
    proposal.hidden = !statusMatches || !searchMatches;
  });
}
statusFilter.addEventListener('change', applyFilters);
search.addEventListener('input', applyFilters);
</script>
</body>
</html>`

func Dashboard(r lifecycle.Registry, now time.Time) ([]byte, error) {
	views := make([]proposalView, 0)
	for _, proposal := range r.Proposals {
		views = append(views, proposalView{
			Proposal: proposal,
			State:    lifecycle.DeriveState(r, proposal.ID, now),
			Events:   lifecycle.ProposalEvents(r, proposal.ID),
		})
	}
	functions := template.FuncMap{
		"statusLabel": statusLabel,
		"eventDate":   eventDate,
		"eventTime":   eventTime,
	}
	tpl, err := template.New("page").Funcs(functions).Parse(pageTemplate)
	if err != nil {
		return nil, err
	}
	summary := lifecycle.Summarize(r, now)
	var out bytes.Buffer
	err = tpl.Execute(&out, page{
		Registry:  r,
		Summary:   summary,
		Percent:   int(summary.ImplementationRate*100 + 0.5),
		Generated: now.Format("2 Jan 2006 15:04 UTC"),
		Proposals: views,
	})
	return out.Bytes(), err
}
