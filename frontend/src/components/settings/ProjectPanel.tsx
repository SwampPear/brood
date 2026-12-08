'use client'

import { useState } from 'react'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { Button } from '@/components/core/form/Button'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { Caption, Group, Hint, Panel } from './Layout'
import { RenameForm } from './RenameForm'

export function ProjectPanel() {
  const workspace = useWorkspace()
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  if (!workspace.active) return null
  const { name } = workspace.active

  const path = workspace.projects.find((known) => known.name === name)?.path
  return (
    <Panel>
      <RenameForm name={name} placeholder="handbook" onRename={(to) => workspace.renameProject(name, to)} />

      {path && (
        <Caption name="Folder">
          <span className="font-normal break-all text-ink-soft [font-family:ui-monospace,monospace]">{path}</span>
        </Caption>
      )}

      <Group legend="Danger zone" danger>
        <Hint>The project’s folder is deleted from disk, with every repo in it.</Hint>
        <Button danger onClick={() => setConfirmingDelete(true)}>
          Delete Project
        </Button>
      </Group>

      {confirmingDelete && (
        <DeleteConfirm
          title={`Delete ${name}?`}
          confirmLabel="Delete Project"
          phraseToType={name}
          onConfirm={() => workspace.removeProject(name)}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </Panel>
  )
}
