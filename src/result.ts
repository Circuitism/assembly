export interface TrackerError {
  readonly code: string;
  readonly message: string;
  readonly details: readonly string[];
}

export type Result<T> =
  | { readonly ok: true; readonly value: T }
  | { readonly ok: false; readonly error: TrackerError };

export const succeed = <T>({ value }: { readonly value: T }): Result<T> => ({
  ok: true,
  value,
});

export const fail = <T>({ code, message, details = [] }: {
  readonly code: string;
  readonly message: string;
  readonly details?: readonly string[];
}): Result<T> => ({
  ok: false,
  error: { code, message, details },
});

export const combineErrors = ({ errors }: { readonly errors: readonly TrackerError[] }): TrackerError => ({
  code: 'VALIDATION_FAILED',
  message: 'Registry validation failed.',
  details: errors.flatMap((error) => [error.message, ...error.details]),
});
