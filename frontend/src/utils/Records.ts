export const isRecord = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null && !Array.isArray(value)

export function withoutKey<Value>(record: Record<string, Value>, key: string): Record<string, Value> {
  const { [key]: _dropped, ...rest } = record
  return rest
}

export const withKeyRenamed = <Value>(record: Record<string, Value>, from: string, to: string): Record<string, Value> =>
  from in record ? { ...withoutKey(record, from), [to]: record[from]! } : record
