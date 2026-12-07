import type { ReactNode } from 'react'
import { MainColumn } from '@/components/layout/MainColumn'
import { Sidebar } from '@/components/layout/Sidebar'

export default function WorkspaceLayout({ children }: { children: ReactNode }) {
  return (
    <>
      <Sidebar />
      <MainColumn>{children}</MainColumn>
    </>
  )
}
