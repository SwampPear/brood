import type { ReactNode } from 'react'
import { MainColumn } from '@/components/layout/MainColumn'
import { BackButton } from '@/components/settings/BackButton'

export default function SettingsLayout({ children }: { children: ReactNode }) {
  return <MainColumn leading={<BackButton />}>{children}</MainColumn>
}
