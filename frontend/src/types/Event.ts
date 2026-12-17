// What the daemon tells a page: a root's files changed, a shell opened, ended or is doing something else, a run of an agent or of an automation did, what is in the inbox changed, or anything may have, so read everything.
export type DaemonEvent =
  { type: 'tree'; root: string } | { type: 'terminals' } | { type: 'agents' } | { type: 'automations' } | { type: 'inbox' } | { type: 'resync' }
