'use client'

import { Container } from '@/components/core/Container'
import { ProjectMenu } from '@/components/project/ProjectMenu'
import { ProfileMenu } from '@/components/profile/ProfileMenu'

const PROJECTS = [{ name: 'handbook' }, { name: 'notes' }]

const PROFILES = [
  { name: 'Personal', color: '#818cf8' },
  { name: 'Work', color: '#34d399' },
]

export default function IndexPage() {
  return (
    <>
      <Container className="w-72 shrink-0 p-inset">
        <ProjectMenu projects={PROJECTS} activeName={PROJECTS[0].name} onSelect={() => {}} onOpen={() => {}} onNew={() => {}} onSettings={() => {}} />
      </Container>
      <div className="flex min-w-0 flex-1 flex-col gap-gutter">
        <Container bg={false} className="h-8 shrink-0 px-inset">
          <div className="flex justify-end">
            <ProfileMenu profile={PROFILES[0]} profiles={PROFILES} onSelect={() => {}} onAdd={() => {}} onSettings={() => {}} />
          </div>
        </Container>
        <Container className="flex-1 p-inset">main</Container>
      </div>
    </>
  )
}
