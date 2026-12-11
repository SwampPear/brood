'use client'

import type { ReactNode } from 'react'
import type { DocRoot } from '@/types/Doc'
import type { Extension, ExtensionView as View } from '@/types/Extension'

interface ExtensionViewProps {
  extension: Extension
  view: View
  project: string
  root?: DocRoot
  active: boolean
}

export function ExtensionView(_props: ExtensionViewProps): ReactNode {
  return null
}
