'use client'

import { useState } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { Button } from '@/components/core/form/Button'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { Caption, Group, Hint, Panel } from './Layout'
import { RenameForm } from './RenameForm'

export function ProjectPanel() {
  const workspace = useWorkspace()
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  if (!workspace.active) return null
  const { name } = workspace.active

  const project = workspace.projects.find((known) => known.name === name)
  const path = project?.path
  const removal = project?.linked
    ? {
        verb: 'Remove',
        hint: 'Brood forgets the project; its folder stays on disk.',
        description: `Brood forgets ${name}; its folder stays on disk.`,
        consequence: 'Open the folder again to bring it back.',
      }
    : {
        verb: 'Delete',
        hint: 'The project’s folder is deleted from disk, with every repo in it.',
        description: `${name}'s folder is deleted from disk, with every repo in it.`,
        consequence: 'This cannot be undone.',
      }
  return (
    <Panel>
      <RenameForm name={name} placeholder="handbook" onRename={(to) => workspace.renameProject(name, to)} />

      {path && (
        <Caption name="Folder">
          <span className="font-normal break-all text-ink-soft [font-family:ui-monospace,monospace]">{path}</span>
        </Caption>
      )}

      <Group legend="Danger zone" danger>
        <Hint>{removal.hint}</Hint>
        <Button danger onClick={() => setConfirmingDelete(true)}>
          {removal.verb} Project
        </Button>
      </Group>

      {confirmingDelete && (
        <Confirm
          title={`${removal.verb} ${name}?`}
          description={removal.description}
          confirmLabel={`${removal.verb} Project`}
          onConfirm={() => workspace.removeProject(name)}
          onClose={() => setConfirmingDelete(false)}
        >
          {removal.consequence}
        </Confirm>
      )}
    </Panel>
  )
}
