export const isRecord = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null && !Array.isArray(value)

export function withoutKey<Value>(record: Record<string, Value>, key: string): Record<string, Value> {
  const { [key]: _dropped, ...rest } = record
  return rest
}
