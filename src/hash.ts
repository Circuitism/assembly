import { createHash } from 'node:crypto';

type JsonValue = string | number | boolean | null | readonly JsonValue[] | { readonly [key: string]: JsonValue };

const sortValue = (value: JsonValue): JsonValue => {
  if (Array.isArray(value)) return (value as readonly JsonValue[]).map(sortValue);
  if (value === null || typeof value !== 'object') return value;
  const record = value as { readonly [key: string]: JsonValue };
  return Object.fromEntries(
    Object.keys(record)
      .sort()
      .map((key) => [key, sortValue(record[key] as JsonValue)]),
  );
};

export const canonicalJson = ({ value }: { readonly value: object }): string =>
  JSON.stringify(sortValue(value as JsonValue));

export const sha256 = ({ value }: { readonly value: string }): string =>
  createHash('sha256').update(value, 'utf8').digest('hex');

export const hashObject = ({ value }: { readonly value: object }): string =>
  sha256({ value: canonicalJson({ value }) });
