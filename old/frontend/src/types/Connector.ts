// An outside service automations can be triggered by, such as GitHub. Its id is the kind of its triggers.
export interface Connector {
  id: string
  title: string
  // Whose token is saved, empty when the connector is not connected.
  account: string
  // Why the connection no longer works, left out while it does.
  problem?: string
}
