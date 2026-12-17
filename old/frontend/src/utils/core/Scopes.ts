import { withoutKey } from '@/utils/core/Records'

// Tabs and panels belong to a project, filed under its name; projects belong to no profile, so opening another profile keeps them.
export const keysWithin = (record: Record<string, unknown>, scopes: string[]) => scopes.filter((scope) => scope in record)

export const withScopeKeysRenamed = <Value>(record: Record<string, Value>, from: string, to: string): Record<string, Value> =>
  from in record ? { ...withoutKey(record, from), [to]: record[from]! } : record

export const withoutScopes = <Value>(record: Record<string, Value>, scopes: string[]): Record<string, Value> => scopes.reduce(withoutKey, record)

// A project's name holds no slash, so a key that does was saved as profile/project, when projects belonged to a profile, and is dropped.
export const isProjectScope = (key: string) => !key.includes('/')
