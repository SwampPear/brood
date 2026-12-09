export type DisputeState = 'open' | 'escalated' | 'ruled'

// A dispute between agents, kept as a markdown file among the project's own notes.
export interface Dispute {
  id: string
  path: string
  title: string
  state: DisputeState
  raisedBy: string
  parties: string[]
  about: string[]
  ruledBy?: string
}

export const isUnsettled = (dispute: Dispute) => dispute.state !== 'ruled'
