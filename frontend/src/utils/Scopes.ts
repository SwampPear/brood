// Tabs and panels belong to a project as one profile knows it, `profile/project`, since two profiles may give one name to different folders. A profile's name alone is the scope of all its projects. Neither name can hold a slash.
export const scopeOf = (profile: string, project: string) => `${profile}/${project}`

export const projectOfScope = (scope: string) => scope.slice(scope.indexOf('/') + 1)

const isWithin = (key: string, scope: string) => key === scope || key.startsWith(`${scope}/`)

export const keysWithin = (record: Record<string, unknown>, scopes: string[]) =>
  Object.keys(record).filter((key) => scopes.some((scope) => isWithin(key, scope)))

export const withScopeKeysRenamed = <Value>(record: Record<string, Value>, from: string, to: string): Record<string, Value> =>
  Object.fromEntries(Object.entries(record).map(([key, value]) => [isWithin(key, from) ? `${to}${key.slice(from.length)}` : key, value]))

export const withoutScopes = <Value>(record: Record<string, Value>, scopes: string[]): Record<string, Value> =>
  Object.fromEntries(Object.entries(record).filter(([key]) => !scopes.some((scope) => isWithin(key, scope))))

export const onlyWithin = <Value>(record: Record<string, Value>, profile: string | null): Record<string, Value> =>
  Object.fromEntries(Object.entries(record).filter(([key]) => profile !== null && isWithin(key, profile)))
