'use client'

import { useState } from 'react'
import { Modal } from '@/components/dialog/Modal'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { Field } from '@/components/form/Field'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useProjects } from '@/hooks/explorer/useProjects'
import { useTabs } from '@/hooks/tabs/useTabs'
import { usePanels } from '@/hooks/terminal/usePanels'
import type { Project } from '@/types/Project'
import { SettingsPage } from './SettingsPage'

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
  const removal = useAttempt()
  const [typed, setTyped] = useState('')
  const matches = typed === project.name

  const remove = async () => {
    const removed = await removal.attempt(async () => {
      await projects.deleteProject(project.folder)
      tabs.projectMoved(project.folder, null)
      panels.projectMoved(project.folder, null)
    })
    if (removed) onClose()
  }

  return (
    <Modal
      title={`Delete ${project.name}?`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button danger disabled={!matches || removal.busy} onClick={() => void remove()}>
            Delete Project
          </Button>
        </>
      }
    >
      <form
        className="flex flex-col gap-inset"
        onSubmit={(event) => {
          event.preventDefault()
          if (matches) void remove()
        }}
      >
        <p className="m-0 text-fg/60">Deletes the project folder and every repo in it.</p>
        <TextField label={`Type ${project.name} to confirm`} value={typed} onChange={setTyped} placeholder={project.name} mono />
        <Failure message={removal.failure} />
      </form>
    </Modal>
  )
}

// The open project's settings: what it is called, where it is, and the one thing that cannot be undone.
export function ProjectSettings() {
  const { open, projects } = useProjects()
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const project = projects.find((one) => one.folder === open)
  if (!project) return <SettingsPage missing="No project is open." />

  return (
    <SettingsPage>
      {/* Keyed by the folder, so a draft made for one project is not carried to the next. */}
      <RenameForm key={project.folder} project={project} />
      <Field label="Folder">
        <span className="font-mono break-all text-fg/70">{project.folder}</span>
      </Field>
      <fieldset className="m-0 flex flex-col items-start gap-3 rounded-sm border border-danger/40 bg-danger/5 px-4 pt-2 pb-4">
        <legend className="px-2 font-semibold text-danger">Danger Zone</legend>
        <p className="m-0 text-fg/60">Deletes the project folder and every repo in it.</p>
        <Button danger onClick={() => setConfirmingDelete(true)}>
          Delete Project…
        </Button>
      </fieldset>
      {confirmingDelete && <DeleteDialog project={project} onClose={() => setConfirmingDelete(false)} />}
    </SettingsPage>
  )
}
