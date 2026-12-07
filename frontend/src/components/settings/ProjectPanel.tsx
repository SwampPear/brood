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

  const path = workspace.projects.find((project) => project.name === name)?.path
  return (
    <Panel>
      <RenameForm name={name} placeholder="handbook" onRename={(to) => workspace.renameProject(name, to)} />

      {path && (
        <Caption name="Folder">
          <span className="font-normal break-all text-ink-soft [font-family:ui-monospace,monospace]">{path}</span>
        </Caption>
      )}

      <Group legend="Danger zone" danger>
        <Hint>The project&rsquo;s folder is deleted from disk, with every repo in it.</Hint>
        <Button danger onClick={() => setConfirmingDelete(true)}>
          Delete Project
        </Button>
      </Group>

      {confirmingDelete && (
        <Confirm
          title={`Delete ${name}?`}
          description={`${name}'s folder is deleted from disk, with every repo in it.`}
          confirmLabel="Delete Project"
          onConfirm={() => workspace.removeProject(name)}
          onClose={() => setConfirmingDelete(false)}
        >
          This cannot be undone.
        </Confirm>
      )}
    </Panel>
  )
}
