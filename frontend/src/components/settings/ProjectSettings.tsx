'use client'

import { useState } from 'react'
import { DeleteConfirm } from '@/components/dialog/DeleteConfirm'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { Field } from '@/components/form/Field'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useProjects } from '@/hooks/explorer/useProjects'
import { useTabs } from '@/hooks/tabs/useTabs'
import { usePanels } from '@/hooks/terminal/usePanels'
import type { Project } from '@/types/Project'
import { NoSettings, SettingsPage } from './SettingsPage'

function RenameForm({ project }: { project: Project }) {
  const projects = useProjects()
  const tabs = useTabs()
  const panels = usePanels()
  const rename = useAttempt()
  const [draft, setDraft] = useState(project.name)
  const name = draft.trim()

  return (
    <form
      id="rename-project"
      className="flex max-w-80 flex-col gap-5"
      onSubmit={(event) => {
        event.preventDefault()
        void rename.attempt(async () => {
          const renamed = await projects.renameProject(project.folder, name)
          // The tabs and the bottom terminal are kept under the folder, which the rename changed.
          if (renamed.open !== null && renamed.open !== project.folder) {
            tabs.projectMoved(project.folder, renamed.open)
            panels.projectMoved(project.folder, renamed.open)
          }
        })
      }}
    >
      <TextField
        label="Name"
        value={draft}
        onChange={(next) => {
          rename.clear()
          setDraft(next)
        }}
        placeholder="handbook"
        autoFocus={false}
      />
      <Failure message={rename.failure} />
      <Button form="rename-project" disabled={!name || name === project.name || rename.busy}>
        Rename
      </Button>
    </form>
  )
}

function DeleteDialog({ project, onClose }: { project: Project; onClose: () => void }) {
  const projects = useProjects()
  const tabs = useTabs()
  const panels = usePanels()
  return (
    <DeleteConfirm
      name={project.name}
      description="This permanently deletes the project folder from disk, with all its notes and every repo in it. It can’t be undone."
      confirmLabel="Delete Project"
      onDelete={async () => {
        await projects.deleteProject(project.folder)
        tabs.projectMoved(project.folder, null)
        panels.projectMoved(project.folder, null)
      }}
      onClose={onClose}
    />
  )
}

function DangerZone({ project }: { project: Project }) {
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  return (
    <div className="flex flex-col items-start gap-3 rounded-sm border border-danger/40 bg-danger/5 p-4">
      <p className="m-0 text-fg/60">Permanently delete the project folder from disk, with all its notes and every repo in it.</p>
      <Button danger onClick={() => setConfirmingDelete(true)}>
        Delete Project…
      </Button>
      {confirmingDelete && <DeleteDialog project={project} onClose={() => setConfirmingDelete(false)} />}
    </div>
  )
}

// The open project's settings: what it is called, where it is, and the one thing that cannot be undone.
export function ProjectSettings() {
  const { open, projects } = useProjects()
  const project = projects.find((one) => one.folder === open)
  if (!project) return <NoSettings>No project is open.</NoSettings>

  const general = (
    <>
      {/* Keyed by the folder, so a draft made for one project is not carried to the next. */}
      <RenameForm key={project.folder} project={project} />
      <Field label="Folder">
        <span className="font-mono break-all text-fg/70">{project.folder}</span>
      </Field>
    </>
  )

  return (
    <SettingsPage
      label="Project Settings"
      groups={[
        {
          label: 'Project',
          sections: [
            { id: 'general', label: 'General', icon: 'book', panel: general },
            { id: 'danger-zone', label: 'Danger Zone', icon: 'trash', panel: <DangerZone project={project} /> },
          ],
        },
      ]}
    />
  )
}
