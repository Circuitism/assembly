import { hashObject } from './hash.js';
import { eventPayload, proposalEvents } from './protocol.js';
import { fail, succeed, type Result } from './result.js';
import type { Actor, LifecycleEvent, LifecycleStatus, Proposal, Registry } from './types.js';

const lifecycleStatuses: readonly LifecycleStatus[] = [
  'proposed', 'acknowledged', 'accepted', 'modified', 'rejected', 'budgeted',
  'implementation_started', 'stalled', 'implemented', 'evaluated', 'withdrawn',
];

const readString = ({ record, key }: {
  readonly record: object;
  readonly key: string;
}): string | undefined => {
  const value = (record as { readonly [key: string]: string | number | boolean | object | null | undefined })[key];
  return typeof value === 'string' ? value : undefined;
};

const duplicateIds = ({ ids }: { readonly ids: readonly string[] }): readonly string[] =>
  ids.filter((id, index) => ids.indexOf(id) !== index);

const validateActor = ({ actor }: { readonly actor: Actor }): readonly string[] =>
  [
    actor.id ? '' : 'Actor missing id.',
    actor.name ? '' : `Actor ${actor.id} missing name.`,
    actor.role ? '' : `Actor ${actor.id} missing role.`,
  ].filter((message) => message.length > 0);

const validateProposal = ({ proposal }: { readonly proposal: Proposal }): readonly string[] =>
  [
    proposal.id ? '' : 'Proposal missing id.',
    proposal.title ? '' : `Proposal ${proposal.id} missing title.`,
    proposal.summary ? '' : `Proposal ${proposal.id} missing summary.`,
    proposal.sourceProcess ? '' : `Proposal ${proposal.id} missing sourceProcess.`,
    Number.isNaN(Date.parse(proposal.submittedAt)) ? `Proposal ${proposal.id} has invalid submittedAt.` : '',
  ].filter((message) => message.length > 0);

const validateEventShape = ({ event }: { readonly event: LifecycleEvent }): readonly string[] =>
  [
    event.id ? '' : 'Event missing id.',
    event.proposalId ? '' : `Event ${event.id} missing proposalId.`,
    event.actorId ? '' : `Event ${event.id} missing actorId.`,
    lifecycleStatuses.includes(event.status) ? '' : `Event ${event.id} has invalid status.`,
    Number.isNaN(Date.parse(event.occurredAt)) ? `Event ${event.id} has invalid occurredAt.` : '',
    event.rationale ? '' : `Event ${event.id} missing public rationale.`,
    event.previousHash ? '' : `Event ${event.id} missing previousHash.`,
    event.hash ? '' : `Event ${event.id} missing hash.`,
  ].filter((message) => message.length > 0);

const validateEventHash = ({ event }: { readonly event: LifecycleEvent }): readonly string[] => {
  const unsigned = { ...event };
  const { hash: _hash, ...payloadEvent } = unsigned;
  const expected = hashObject({ value: eventPayload({ event: payloadEvent }) });
  return expected === event.hash ? [] : [`Event ${event.id} hash does not match canonical payload.`];
};

const validateProposalChain = ({ registry, proposalId }: {
  readonly registry: Registry;
  readonly proposalId: string;
}): readonly string[] => {
  const events = proposalEvents({ registry, proposalId });
  return events.flatMap((event, index) => {
    const expectedPrevious = index === 0 ? 'GENESIS' : events[index - 1]?.hash;
    return event.previousHash === expectedPrevious
      ? []
      : [`Event ${event.id} previousHash does not match the proposal chain.`];
  });
};

export const validateRegistry = ({ registry }: {
  readonly registry: Registry;
}): Result<Registry> => {
  const details = [
    registry.schemaVersion === '0.1.0' ? '' : 'schemaVersion must be 0.1.0.',
    registry.jurisdiction ? '' : 'Registry missing jurisdiction.',
    registry.publicBody ? '' : 'Registry missing publicBody.',
    ...duplicateIds({ ids: registry.actors.map((actor) => actor.id) }).map((id) => `Duplicate actor id: ${id}`),
    ...duplicateIds({ ids: registry.proposals.map((proposal) => proposal.id) }).map((id) => `Duplicate proposal id: ${id}`),
    ...duplicateIds({ ids: registry.events.map((event) => event.id) }).map((id) => `Duplicate event id: ${id}`),
    ...registry.actors.flatMap((actor) => validateActor({ actor })),
    ...registry.proposals.flatMap((proposal) => validateProposal({ proposal })),
    ...registry.events.flatMap((event) => validateEventShape({ event })),
    ...registry.events.flatMap((event) => validateEventHash({ event })),
    ...registry.proposals.flatMap((proposal) => validateProposalChain({ registry, proposalId: proposal.id })),
    ...registry.events
      .filter((event) => !registry.proposals.some((proposal) => proposal.id === event.proposalId))
      .map((event) => `Event ${event.id} references unknown proposal ${event.proposalId}.`),
    ...registry.events
      .filter((event) => !registry.actors.some((actor) => actor.id === event.actorId))
      .map((event) => `Event ${event.id} references unknown actor ${event.actorId}.`),
  ].filter((message) => message.length > 0);
  if (details.length > 0) {
    return fail({ code: 'INVALID_REGISTRY', message: 'Registry failed structural validation.', details });
  }
  return succeed({ value: registry });
}

export const parseRegistry = ({ text }: { readonly text: string }): Result<Registry> => {
  try {
    const parsed = JSON.parse(text) as Registry;
    return validateRegistry({ registry: parsed });
  } catch {
    return fail({ code: 'INVALID_JSON', message: 'Registry file is not valid JSON.' });
  }
};

export const requireStringField = ({ record, key }: {
  readonly record: object;
  readonly key: string;
}): Result<string> => {
  const value = readString({ record, key });
  return value
    ? succeed({ value })
    : fail({ code: 'MISSING_FIELD', message: `Missing required string field: ${key}` });
};
