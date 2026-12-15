// What the daemon tells a page: a root's files changed, or anything may have, so read everything.
export type DaemonEvent = { type: 'tree'; root: string } | { type: 'resync' }
