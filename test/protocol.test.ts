import assert from 'node:assert/strict';
import test from 'node:test';
import { appendLifecycleEvent, deriveProposalState, summarizeRegistry } from '../src/protocol.js';
import { createSampleRegistry } from '../src/sample.js';
import { validateRegistry } from '../src/validate.js';

test('sample registry passes structural validation', () => {
  const registry = createSampleRegistry();
  const result = validateRegistry({ registry });
  assert.equal(result.ok, true);
});

test('acceptance to implementation follows the lifecycle', () => {
  const registry = createSampleRegistry();
  const event = appendLifecycleEvent({ registry, input: {
    id: 'evt-004',
    proposalId: 'pb-2026-001',
    status: 'budgeted',
    occurredAt: '2026-06-01T00:00:00.000Z',
    actorId: 'pw-001',
    rationale: 'Council approved the capital budget allocation.',
    implementationDeadline: '2027-05-10T00:00:00.000Z',
    evidenceRefs: [{ label: 'Budget ordinance', url: 'https://example.org/budget/2026' }],
  } });
  assert.equal(event.ok, true);
});

test('invalid transition is rejected', () => {
  const registry = createSampleRegistry();
  const event = appendLifecycleEvent({ registry, input: {
    id: 'evt-004',
    proposalId: 'pb-2026-001',
    status: 'implemented',
    occurredAt: '2026-06-01T00:00:00.000Z',
    actorId: 'pw-001',
    rationale: 'Skipped implementation states.',
    evidenceRefs: [],
  } });
  assert.equal(event.ok, false);
});

test('overdue state is derived from active status and deadline', () => {
  const registry = createSampleRegistry();
  const state = deriveProposalState({ registry, proposalId: 'pb-2026-001', now: '2027-06-01T00:00:00.000Z' });
  assert.equal(state.overdue, true);
});

test('summary reports implementation rate and overdue count', () => {
  const registry = createSampleRegistry();
  const summary = summarizeRegistry({ registry, now: '2027-06-01T00:00:00.000Z' });
  assert.equal(summary.totalProposals, 1);
  assert.equal(summary.overdueCount, 1);
  assert.equal(summary.implementationRate, 0);
});
