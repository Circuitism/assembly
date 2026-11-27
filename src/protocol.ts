import { hashObject } from './hash.js';
import { fail, succeed, type Result } from './result.js';
import type { LifecycleEvent, LifecycleStatus, Registry, RegistrySummary, ProposalState } from './types.js';

const transitions: Readonly<Record<LifecycleStatus, readonly LifecycleStatus[]>> = {
  proposed: ['acknowledged', 'withdrawn'],
  acknowledged: ['accepted', 'modified', 'rejected', 'withdrawn'],
  accepted: ['budgeted', 'implementation_started', 'stalled', 'withdrawn'],
  modified: ['accepted', 'budgeted', 'implementation_started', 'stalled', 'withdrawn'],
  rejected: [],
  budgeted: ['implementation_started', 'stalled', 'withdrawn'],
  implementation_started: ['implemented', 'stalled'],
  stalled: ['implementation_started', 'rejected', 'withdrawn'],
  implemented: ['evaluated'],
  evaluated: [],
  withdrawn: [],
};

const activeStatuses: readonly LifecycleStatus[] = [
  'accepted',
  'modified',
  'budgeted',
  'implementation_started',
  'stalled',
];

const isIsoDate = ({ value }: { readonly value: string }): boolean =>
  !Number.isNaN(Date.parse(value));

export const eventPayload = ({ event }: { readonly event: Omit<LifecycleEvent, 'hash'> }): object => ({
  actorId: event.actorId,
  costEstimate: event.costEstimate,
  evidenceRefs: event.evidenceRefs,
  id: event.id,
  implementationDeadline: event.implementationDeadline,
  modificationSummary: event.modificationSummary,
  occurredAt: event.occurredAt,
  previousHash: event.previousHash,
  proposalId: event.proposalId,
  rationale: event.rationale,
  status: event.status,
});

export const proposalEvents = ({ registry, proposalId }: {
  readonly registry: Registry;
  readonly proposalId: string;
}): readonly LifecycleEvent[] =>
  registry.events
    .filter((event) => event.proposalId === proposalId)
    .sort((left, right) => left.occurredAt.localeCompare(right.occurredAt));

export const deriveProposalState = ({ registry, proposalId, now }: {
  readonly registry: Registry;
  readonly proposalId: string;
  readonly now: string;
}): ProposalState => {
  const events = proposalEvents({ registry, proposalId });
  const lastEvent = events[events.length - 1];
  const deadlineEvent = [...events].reverse().find((event) => event.implementationDeadline);
  const deadline = deadlineEvent?.implementationDeadline;
  const overdue = Boolean(
    lastEvent &&
    activeStatuses.includes(lastEvent.status) &&
    deadline &&
    Date.parse(deadline) < Date.parse(now),
  );
  return {
    proposalId,
    status: lastEvent?.status ?? 'proposed',
    lastEvent,
    implementationDeadline: deadline,
    overdue,
  };
};

export const createInitialEvent = ({ input }: {
  readonly input: Omit<LifecycleEvent, 'previousHash' | 'hash' | 'status'> & { readonly status: 'proposed' };
}): Result<LifecycleEvent> => {
  if (!isIsoDate({ value: input.occurredAt })) {
    return fail({ code: 'INVALID_DATE', message: 'Initial event occurredAt must be a valid ISO date.' });
  }
  const unsigned = { ...input, previousHash: 'GENESIS' };
  return succeed({ value: { ...unsigned, hash: hashObject({ value: eventPayload({ event: unsigned }) }) } });
};

export const appendLifecycleEvent = ({ registry, input }: {
  readonly registry: Registry;
  readonly input: Omit<LifecycleEvent, 'previousHash' | 'hash'>;
}): Result<LifecycleEvent> => {
  const events = proposalEvents({ registry, proposalId: input.proposalId });
  const lastEvent = events[events.length - 1];
  const currentStatus = lastEvent?.status ?? 'proposed';
  const allowed = transitions[currentStatus];
  if (!allowed.includes(input.status)) {
    return fail({
      code: 'INVALID_TRANSITION',
      message: `Cannot move proposal ${input.proposalId} from ${currentStatus} to ${input.status}.`,
      details: [`Allowed next statuses: ${allowed.join(', ') || 'none'}`],
    });
  }
  if (!isIsoDate({ value: input.occurredAt })) {
    return fail({ code: 'INVALID_DATE', message: 'Event occurredAt must be a valid ISO date.' });
  }
  if (input.implementationDeadline && !isIsoDate({ value: input.implementationDeadline })) {
    return fail({ code: 'INVALID_DEADLINE', message: 'implementationDeadline must be a valid ISO date.' });
  }
  if (!registry.actors.some((actor) => actor.id === input.actorId)) {
    return fail({ code: 'UNKNOWN_ACTOR', message: `Unknown actor: ${input.actorId}` });
  }
  const unsigned = { ...input, previousHash: lastEvent?.hash ?? 'GENESIS' };
  return succeed({ value: { ...unsigned, hash: hashObject({ value: eventPayload({ event: unsigned }) }) } });
};

export const summarizeRegistry = ({ registry, now }: {
  readonly registry: Registry;
  readonly now: string;
}): RegistrySummary => {
  const states = registry.proposals.map((proposal) => deriveProposalState({ registry, proposalId: proposal.id, now }));
  const byStatus = states.reduce<Record<string, number>>((accumulator, state) => ({
    ...accumulator,
    [state.status]: (accumulator[state.status] ?? 0) + 1,
  }), {});
  const completed = states.filter((state) => state.status === 'implemented' || state.status === 'evaluated').length;
  return {
    totalProposals: states.length,
    byStatus,
    overdueCount: states.filter((state) => state.overdue).length,
    implementationRate: states.length === 0 ? 0 : completed / states.length,
  };
};
