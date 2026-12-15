// What the daemon tells a page: a root's files changed, a shell opened, ended or is doing something else, or anything may have, so read everything.
export type DaemonEvent = { type: 'tree'; root: string } | { type: 'terminals' } | { type: 'resync' }
