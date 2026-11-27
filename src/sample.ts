import { appendLifecycleEvent, createInitialEvent } from './protocol.js';
import type { Registry } from './types.js';

const requireValue = <T>({ result }: { readonly result: { readonly ok: true; readonly value: T } | { readonly ok: false } }): T => {
  if (!result.ok) throw new Error('sample registry construction failed');
  return result.value;
};

export const createSampleRegistry = (): Registry => {
  const base: Registry = {
    schemaVersion: '0.1.0',
    jurisdiction: 'Example City',
    publicBody: 'Example City Council',
    actors: [
      { id: 'clerk-001', name: 'Office of the City Clerk', role: 'registry steward' },
      { id: 'mayor-001', name: 'Office of the Mayor', role: 'executive authority' },
      { id: 'pw-001', name: 'Department of Public Works', role: 'implementation authority' },
    ],
    proposals: [
      {
        id: 'pb-2026-001',
        title: 'Protected crossings near elementary schools',
        summary: 'Install raised crossings, lighting, and curb extensions near the three highest-risk elementary school routes.',
        sourceProcess: '2026 Participatory Budget',
        submittedAt: '2026-03-15T00:00:00.000Z',
        topics: ['transport', 'safety', 'children'],
        evidenceRefs: [
          { label: 'Participatory proposal record', url: 'https://example.org/proposals/pb-2026-001' },
        ],
      },
    ],
    events: [],
  };
  const proposed = requireValue({ result: createInitialEvent({ input: {
    id: 'evt-001',
    proposalId: 'pb-2026-001',
    status: 'proposed',
    occurredAt: '2026-03-15T00:00:00.000Z',
    actorId: 'clerk-001',
    rationale: 'Proposal was submitted through the participatory budgeting process.',
    evidenceRefs: [{ label: 'Submission record', url: 'https://example.org/proposals/pb-2026-001' }],
  } }) });
  const withProposed = { ...base, events: [proposed] };
  const acknowledged = requireValue({ result: appendLifecycleEvent({ registry: withProposed, input: {
    id: 'evt-002',
    proposalId: 'pb-2026-001',
    status: 'acknowledged',
    occurredAt: '2026-03-29T00:00:00.000Z',
    actorId: 'mayor-001',
    rationale: 'The executive authority publicly acknowledged receipt and assigned feasibility review.',
    evidenceRefs: [{ label: 'Mayoral response', url: 'https://example.org/responses/pb-2026-001' }],
  } }) });
  const withAcknowledged = { ...base, events: [proposed, acknowledged] };
  const accepted = requireValue({ result: appendLifecycleEvent({ registry: withAcknowledged, input: {
    id: 'evt-003',
    proposalId: 'pb-2026-001',
    status: 'accepted',
    occurredAt: '2026-05-10T00:00:00.000Z',
    actorId: 'mayor-001',
    rationale: 'The executive authority accepted the proposal subject to final engineering design.',
    implementationDeadline: '2027-05-10T00:00:00.000Z',
    costEstimate: '$420,000 planning estimate',
    evidenceRefs: [{ label: 'Acceptance resolution', url: 'https://example.org/resolutions/2026-44' }],
  } }) });
  return { ...base, events: [proposed, acknowledged, accepted] };
};
