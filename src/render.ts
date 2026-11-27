import { deriveProposalState, proposalEvents, summarizeRegistry } from './protocol.js';
import type { LifecycleEvent, Registry } from './types.js';

const escapeHtml = ({ value }: { readonly value: string }): string =>
  value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;');

const evidenceLinks = ({ event }: { readonly event: LifecycleEvent }): string =>
  event.evidenceRefs.map((ref) => `<a href="${escapeHtml({ value: ref.url })}">${escapeHtml({ value: ref.label })}</a>`).join(' ');

const renderEvent = ({ event }: { readonly event: LifecycleEvent }): string => `
<li>
<div class="event-meta"><span>${escapeHtml({ value: event.occurredAt.slice(0, 10) })}</span><span>${escapeHtml({ value: event.status.replaceAll('_', ' ') })}</span></div>
<p>${escapeHtml({ value: event.rationale })}</p>
${event.modificationSummary ? `<p class="muted">Modification: ${escapeHtml({ value: event.modificationSummary })}</p>` : ''}
${event.implementationDeadline ? `<p class="muted">Deadline: ${escapeHtml({ value: event.implementationDeadline.slice(0, 10) })}</p>` : ''}
${event.costEstimate ? `<p class="muted">Cost: ${escapeHtml({ value: event.costEstimate })}</p>` : ''}
${event.evidenceRefs.length > 0 ? `<p>${evidenceLinks({ event })}</p>` : ''}
<details><summary>integrity hash</summary><code>${escapeHtml({ value: event.hash })}</code></details>
</li>`;

const renderProposal = ({ registry, proposalId, now }: {
  readonly registry: Registry;
  readonly proposalId: string;
  readonly now: string;
}): string => {
  const proposal = registry.proposals.find((item) => item.id === proposalId);
  if (!proposal) return '';
  const state = deriveProposalState({ registry, proposalId, now });
  const events = proposalEvents({ registry, proposalId });
  return `<section class="proposal" data-status="${escapeHtml({ value: state.status })}">
<div class="proposal-heading"><h2>${escapeHtml({ value: proposal.title })}</h2><span class="status">${escapeHtml({ value: state.status.replaceAll('_', ' ') })}${state.overdue ? ' · overdue' : ''}</span></div>
<p>${escapeHtml({ value: proposal.summary })}</p>
<p class="muted">${escapeHtml({ value: proposal.sourceProcess })}</p>
<ol>${events.map((event) => renderEvent({ event })).join('')}</ol>
</section>`;
};

export const renderDashboard = ({ registry, now }: {
  readonly registry: Registry;
  readonly now: string;
}): string => {
  const summary = summarizeRegistry({ registry, now });
  const proposals = registry.proposals.map((proposal) => renderProposal({ registry, proposalId: proposal.id, now })).join('\n');
  return `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>${escapeHtml({ value: registry.publicBody })} implementation tracker</title>
<style>
:root{color-scheme:light dark;--bg:#f4f4f4;--panel:#e9e9e9;--text:#171717;--muted:#666;--soft:#d6d6d6}
@media(prefers-color-scheme:dark){:root{--bg:#111;--panel:#1d1d1d;--text:#eee;--muted:#aaa;--soft:#333}}
[data-theme=light]{--bg:#f4f4f4;--panel:#e9e9e9;--text:#171717;--muted:#666;--soft:#d6d6d6}
[data-theme=dark]{--bg:#111;--panel:#1d1d1d;--text:#eee;--muted:#aaa;--soft:#333}
*{box-sizing:border-box}body{margin:0;min-height:100vh;display:flex;justify-content:center;align-items:flex-start;background:var(--bg);color:var(--text);font:16px/1.55 system-ui,-apple-system,Segoe UI,sans-serif}
main{width:min(920px,100%);padding:3rem 1rem}header{text-align:center;margin-bottom:2rem}h1,h2,p{margin-top:0}h1{font-size:1.7rem}h2{font-size:1.15rem;margin-bottom:.35rem}a{color:inherit}button,select{font:inherit;color:inherit;background:var(--panel);border:0;border-radius:6px;padding:.45rem .7rem}button{cursor:pointer}.controls{display:flex;justify-content:center;gap:.6rem;margin-bottom:2rem}.metrics{display:grid;grid-template-columns:repeat(3,1fr);gap:.7rem;margin-bottom:2rem}.metric,.proposal{background:var(--panel);border-radius:8px}.metric{padding:1rem;text-align:center}.metric strong{display:block;font-size:1.35rem}.proposal{padding:1.2rem;margin-bottom:1rem}.proposal-heading{display:flex;justify-content:space-between;gap:1rem;align-items:start}.status,.muted{color:var(--muted)}ol{padding-left:1.3rem}li{margin:1rem 0}.event-meta{display:flex;justify-content:space-between;color:var(--muted);font-size:.9rem}details{color:var(--muted)}code{font-size:.75rem;word-break:break-all}@media(max-width:640px){.metrics{grid-template-columns:1fr}.proposal-heading{display:block}}
</style></head><body><main>
<header><h1>${escapeHtml({ value: registry.publicBody })}</h1><p class="muted">${escapeHtml({ value: registry.jurisdiction })} implementation tracker</p></header>
<div class="controls"><select id="statusFilter" aria-label="Filter by status"><option value="all">all statuses</option><option value="accepted">accepted</option><option value="budgeted">budgeted</option><option value="implementation_started">implementation started</option><option value="implemented">implemented</option><option value="evaluated">evaluated</option><option value="rejected">rejected</option></select><button id="themeToggle" type="button">switch theme</button></div>
<div class="metrics"><div class="metric"><strong>${summary.totalProposals}</strong>proposals</div><div class="metric"><strong>${summary.overdueCount}</strong>overdue</div><div class="metric"><strong>${Math.round(summary.implementationRate * 100)}%</strong>implemented</div></div>
<div id="proposals">${proposals}</div>
<script>
const root=document.documentElement;const saved=localStorage.getItem('theme');if(saved)root.dataset.theme=saved;document.getElementById('themeToggle').onclick=()=>{const dark=(root.dataset.theme==='dark')||(!root.dataset.theme&&matchMedia('(prefers-color-scheme: dark)').matches);root.dataset.theme=dark?'light':'dark';localStorage.setItem('theme',root.dataset.theme)};document.getElementById('statusFilter').onchange=(event)=>{const value=event.target.value;document.querySelectorAll('.proposal').forEach((item)=>{item.hidden=value!=='all'&&item.dataset.status!==value})};
</script>
</main></body></html>`;
};
