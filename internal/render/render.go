package render

import (
	"bytes"
	"html/template"
	"time"

	"github.com/Circuitism/assembly-implementation-tracker/internal/lifecycle"
)

type page struct {
	Registry  lifecycle.Registry
	Summary   lifecycle.Summary
	Percent   int
	Proposals []proposalView
}
type proposalView struct {
	Proposal lifecycle.Proposal
	State    lifecycle.State
	Events   []lifecycle.Event
}

const pageTemplate = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{{.Registry.PublicBody}}</title><style>
:root{color-scheme:light dark;--bg:#f4f4f4;--panel:#e9e9e9;--text:#171717;--muted:#666}[data-theme=light]{--bg:#f4f4f4;--panel:#e9e9e9;--text:#171717;--muted:#666}[data-theme=dark]{--bg:#111;--panel:#1d1d1d;--text:#eee;--muted:#aaa}@media(prefers-color-scheme:dark){:root{--bg:#111;--panel:#1d1d1d;--text:#eee;--muted:#aaa}}body{margin:0;min-height:100vh;display:flex;justify-content:center;background:var(--bg);color:var(--text);font:16px/1.55 system-ui,sans-serif}main{width:min(920px,100%);padding:3rem 1rem}header{text-align:center}.metrics{display:grid;grid-template-columns:repeat(3,1fr);gap:.7rem}.metric,.proposal{background:var(--panel);border-radius:8px;padding:1rem;margin-bottom:1rem}.metric{text-align:center}.muted{color:var(--muted)}button,select{font:inherit;color:inherit;background:var(--panel);border:0;border-radius:6px;padding:.45rem .7rem}.controls{display:flex;justify-content:center;gap:.6rem;margin-bottom:2rem}a{color:inherit}code{font-size:.75rem;word-break:break-all}
</style></head><body><main><header><h1>{{.Registry.PublicBody}}</h1><p class="muted">{{.Registry.Jurisdiction}} implementation tracker</p></header><div class="controls"><select id="statusFilter" aria-label="Filter by status"><option value="all">all statuses</option><option value="accepted">accepted</option><option value="budgeted">budgeted</option><option value="implementation_started">implementation started</option><option value="implemented">implemented</option><option value="evaluated">evaluated</option></select><button id="themeToggle" type="button">switch theme</button></div><div class="metrics"><div class="metric"><strong>{{.Summary.TotalProposals}}</strong><br>proposals</div><div class="metric"><strong>{{.Summary.OverdueCount}}</strong><br>overdue</div><div class="metric"><strong>{{.Percent}}%</strong><br>implementation rate ratio</div></div>{{range .Proposals}}<section class="proposal" data-status="{{.State.Status}}"><h2>{{.Proposal.Title}}</h2><p>{{.Proposal.Summary}}</p><p class="muted">{{.State.Status}}{{if .State.Overdue}} · overdue{{end}}</p><ol>{{range .Events}}<li><p class="muted">{{.OccurredAt}} · {{.Status}}</p><p>{{.Rationale}}</p>{{range .EvidenceRefs}}<a href="{{.URL}}">{{.Label}}</a>{{end}}<details><summary>integrity hash</summary><code>{{.Hash}}</code></details></li>{{end}}</ol></section>{{end}}<script>const root=document.documentElement,saved=localStorage.getItem("theme");if(saved)root.dataset.theme=saved;document.getElementById("themeToggle").onclick=()=>{const dark=(root.dataset.theme==="dark")||(!root.dataset.theme&&matchMedia("(prefers-color-scheme: dark)").matches);root.dataset.theme=dark?"light":"dark";localStorage.setItem("theme",root.dataset.theme)};document.getElementById("statusFilter").onchange=(event)=>{document.querySelectorAll(".proposal").forEach((item)=>{item.hidden=event.target.value!=="all"&&item.dataset.status!==event.target.value})};</script></main></body></html>`

func Dashboard(r lifecycle.Registry, now time.Time) ([]byte, error) {
	views := make([]proposalView, 0)
	for _, proposal := range r.Proposals {
		views = append(views, proposalView{Proposal: proposal, State: lifecycle.DeriveState(r, proposal.ID, now), Events: lifecycle.ProposalEvents(r, proposal.ID)})
	}
	tpl, err := template.New("page").Parse(pageTemplate)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	err = tpl.Execute(&out, page{Registry: r, Summary: lifecycle.Summarize(r, now), Percent: int(lifecycle.Summarize(r, now).ImplementationRate*100 + 0.5), Proposals: views})
	return out.Bytes(), err
}
