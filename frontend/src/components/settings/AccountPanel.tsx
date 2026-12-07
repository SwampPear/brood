'use client'

import { useRouter } from 'next/navigation'
import { useState } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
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
        <Confirm
          title="Delete all data?"
          description="Every project, every repo in them and every profile is removed from disk."
          confirmLabel="Delete All Data"
          onConfirm={async () => {
            if (await workspace.deleteAllData()) router.push('/')
          }}
          onClose={() => setConfirmingWipe(false)}
        >
          There is no undo. A repo you pushed is still on its remote; anything you never pushed goes with it.
        </Confirm>
      )}
    </Panel>
  )
}
