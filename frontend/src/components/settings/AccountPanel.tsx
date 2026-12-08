'use client'

import { useRouter } from 'next/navigation'
import { useState } from 'react'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { Button } from '@/components/core/form/Button'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { Group, Hint, Panel } from './Layout'
import { RenameForm } from './RenameForm'

export function AccountPanel() {
  const workspace = useWorkspace()
  const router = useRouter()
  const [confirmingWipe, setConfirmingWipe] = useState(false)
  if (!workspace.profile) return null

  return (
    <Panel>
      <RenameForm name={workspace.profile.name} placeholder="you" onRename={(name) => workspace.updateProfile({ name })} />

      <Group legend="Danger zone" danger>
        <Hint>Every project, repo and profile brood holds is deleted from disk, leaving brood the way it was before you first opened it.</Hint>
        <Button danger onClick={() => setConfirmingWipe(true)}>
          Delete All Data…
        </Button>
      </Group>

      {confirmingWipe && (
        <DeleteConfirm
          title="Delete all data?"
          description="Remove everything from this device."
          confirmLabel="Delete All Data"
          phraseToType="delete all data"
          onConfirm={async () => {
            if (await workspace.deleteAllData()) router.push('/')
          }}
          onClose={() => setConfirmingWipe(false)}
        />
      )}
    </Panel>
  )
}
