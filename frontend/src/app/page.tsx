'use client'

import { Container } from '@/components/core/Container'
import { Tree } from '@/components/explorer/Tree'
import { ProjectSwitcher } from '@/components/project/ProjectSwitcher'
import { ProfileMenu } from '@/components/profile/ProfileMenu'

const PROFILES = [
  { name: 'Personal', color: '#818cf8' },
  { name: 'Work', color: '#34d399' },
]

export default function IndexPage() {
  return (
    <>
      <Container className="flex w-72 shrink-0 flex-col gap-inset p-inset">
        <ProjectSwitcher />
        <Tree />
      </Container>
      <div className="flex min-w-0 flex-1 flex-col gap-gutter">
        <Container bg={false} className="flex h-row shrink-0 justify-end">
          <ProfileMenu profile={PROFILES[0]} profiles={PROFILES} onSelect={() => {}} onAdd={() => {}} onSettings={() => {}} />
        </Container>
        <Container className="flex-1 p-inset">main</Container>
      </div>
    </>
  )
}
