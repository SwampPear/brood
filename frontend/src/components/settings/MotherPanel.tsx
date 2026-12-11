'use client'

import { useState } from 'react'
import { Modal } from '@/components/core/dialog/Modal'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Button } from '@/components/core/form/Button'
import { CopyField } from '@/components/core/form/CopyField'
import { Failure } from '@/components/core/form/Failure'
import { Select } from '@/components/core/menu/Select'
import { terminalAgentLookOf } from '@/components/terminal/TerminalAgentLooks'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { newPassphrase } from '@/utils/Passphrase'
import { Caption, Group, Hint, Panel } from './Layout'

const DEFAULT_MOTHER_TERMINAL_AGENT = 'claude'

// Shown once, since brood keeps only its hash.
function PassphraseShown({ passphrase, onClose }: { passphrase: string; onClose: () => void }) {
  return (
    <Modal
      title="Mother's Passphrase"
      description="Save it now. It won't be shown again."
      size="small"
      onClose={onClose}
      footer={<Button onClick={onClose}>Done</Button>}
    >
      <CopyField label="Passphrase" value={passphrase} mono />
    </Modal>
  )
}

export function MotherPanel() {
  const workspace = useWorkspace()
  const [shown, setShown] = useState<string | null>(null)
  const [prompting, setPrompting] = useState<'own' | 'unlock' | null>(null)
  const saving = useRefusableSubmit()

  const profile = workspace.profile
  if (!profile) return null
  const mother = profile.mother

  const generate = () =>
    saving.run(async () => {
      const passphrase = newPassphrase()
      const refusal = await workspace.updateProfile({ mother: { agent: mother?.agent ?? DEFAULT_MOTHER_TERMINAL_AGENT, passphrase } })
      if (refusal === null) setShown(passphrase)
      return refusal
    })

  return (
    <Panel>
      <Caption name="Mother" hint="Watches your terminal agents and settles their disputes.">
        {mother ? (
          <div className="max-w-80 font-normal">
            <Select
              label="Mother's terminal agent"
              value={mother.agent}
              options={workspace.terminalAgents.map(({ id }) => ({ value: id, label: terminalAgentLookOf(id).label }))}
              onChange={(terminalAgent) => void saving.run(() => workspace.updateProfile({ mother: { agent: terminalAgent } }))}
            />
          </div>
        ) : (
          <Hint>Not set up.</Hint>
        )}
      </Caption>

      <Group legend="Passphrase">
        {mother && <Hint>{mother.unlocked ? 'Unlocked.' : 'Locked since brood restarted.'}</Hint>}
        <div className="flex flex-wrap gap-2">
          <Button onClick={() => void generate()} disabled={saving.busy}>
            {mother ? 'Generate a New Passphrase' : 'Set Up Mother'}
          </Button>
          <Button onClick={() => setPrompting('own')}>Use My Own…</Button>
          {mother && !mother.unlocked && <Button onClick={() => setPrompting('unlock')}>Unlock…</Button>}
        </div>
      </Group>
      <Failure message={saving.refusal} />

      {shown && <PassphraseShown passphrase={shown} onClose={() => setShown(null)} />}
      {prompting === 'own' && (
        <NamePrompt
          title="Mother's Passphrase"
          confirmLabel="Save"
          description="At least 12 characters."
          fieldLabel="Passphrase"
          placeholder="a passphrase of your own"
          mono
          onSubmit={(passphrase) => workspace.updateProfile({ mother: { agent: mother?.agent ?? DEFAULT_MOTHER_TERMINAL_AGENT, passphrase } })}
          onClose={() => setPrompting(null)}
        />
      )}
      {prompting === 'unlock' && (
        <NamePrompt
          title="Unlock Mother"
          confirmLabel="Unlock"
          fieldLabel="Passphrase"
          placeholder="Mother's passphrase"
          mono
          onSubmit={(passphrase) => workspace.unlockMother(passphrase)}
          onClose={() => setPrompting(null)}
        />
      )}
    </Panel>
  )
}
