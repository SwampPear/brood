'use client'

import { Suspense } from 'react'
import { useSearchParams } from 'next/navigation'
import { SettingsView } from '@/components/settings/SettingsView'

function ProjectSettingsFromAddress() {
  return <SettingsView scope="project" section={useSearchParams().get('section')} />
}

export default function ProjectSettingsPage() {
  return (
    <Suspense>
      <ProjectSettingsFromAddress />
    </Suspense>
  )
}
