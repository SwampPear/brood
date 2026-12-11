export type ExtensionSource = 'user' | 'project'

export type ExtensionPermission = 'docs:read' | 'docs:write' | 'tabs' | 'events'

export interface ExtensionView {
  id: string
  title: string
  icon: string
  entry: string
  serves: 'project' | 'checkout'
}

export interface Extension {
  source: ExtensionSource
  name: string
  title: string
  permissions: ExtensionPermission[]
  views: ExtensionView[]
  baseUrl: string
  error?: string
}
