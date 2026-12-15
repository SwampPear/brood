'use client'

import { Suspense } from 'react'
import { useSearchParams } from 'next/navigation'
import { SettingsView } from '@/components/settings/SettingsView'

function SettingsFromAddress() {
  return <SettingsView scope="profile" section={useSearchParams().get('section')} />
}

export default function SettingsPage() {
  return (
    <Suspense>
      <SettingsFromAddress />
    </Suspense>
  )
}
