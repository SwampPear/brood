'use client'

import { useState } from 'react'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { Button } from '@/components/core/form/Button'
import { Caption, Hint } from '@/components/core/form/Caption'
import { FormColumn } from '@/components/core/form/FormColumn'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { Group } from './Layout'
import { RenameForm } from './RenameForm'

export function ProjectPanel() {
  const workspace = useWorkspace()
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  if (!workspace.active) return null
  const { name } = workspace.active

  const path = workspace.projects.find((known) => known.name === name)?.path
  return (
    <FormColumn>
      <RenameForm name={name} placeholder="handbook" onRename={(to) => workspace.renameProject(name, to)} />

      {path && (
        <Caption name="Folder">
          <span className="font-normal break-all text-ink-soft [font-family:ui-monospace,monospace]">{path}</span>
        </Caption>
      )}

      <Group legend="Danger Zone" danger>
        <Hint>Deletes the project folder and every repo in it.</Hint>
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
    </FormColumn>
  )
}
