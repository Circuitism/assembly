export type LifecycleStatus =
  | 'proposed'
  | 'acknowledged'
  | 'accepted'
  | 'modified'
  | 'rejected'
  | 'budgeted'
  | 'implementation_started'
  | 'stalled'
  | 'implemented'
  | 'evaluated'
  | 'withdrawn';

export interface Actor {
  readonly id: string;
  readonly name: string;
  readonly role: string;
  readonly publicContact?: string;
}

export interface EvidenceRef {
  readonly label: string;
  readonly url: string;
}

export interface Proposal {
  readonly id: string;
  readonly title: string;
  readonly summary: string;
  readonly sourceProcess: string;
  readonly submittedAt: string;
  readonly topics: readonly string[];
  readonly evidenceRefs: readonly EvidenceRef[];
}

export interface LifecycleEvent {
  readonly id: string;
  readonly proposalId: string;
  readonly status: LifecycleStatus;
  readonly occurredAt: string;
  readonly actorId: string;
  readonly rationale: string;
  readonly evidenceRefs: readonly EvidenceRef[];
  readonly implementationDeadline?: string | undefined;
  readonly costEstimate?: string;
  readonly modificationSummary?: string;
  readonly previousHash: string;
  readonly hash: string;
}

export interface Registry {
  readonly schemaVersion: '0.1.0';
  readonly jurisdiction: string;
  readonly publicBody: string;
  readonly actors: readonly Actor[];
  readonly proposals: readonly Proposal[];
  readonly events: readonly LifecycleEvent[];
}

export interface ProposalState {
  readonly proposalId: string;
  readonly status: LifecycleStatus;
  readonly lastEvent?: LifecycleEvent | undefined;
  readonly implementationDeadline?: string | undefined;
  readonly overdue: boolean;
}

export interface RegistrySummary {
  readonly totalProposals: number;
  readonly byStatus: Readonly<Record<string, number>>;
  readonly overdueCount: number;
  readonly implementationRate: number;
}
