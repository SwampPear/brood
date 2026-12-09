'use client'

import { useState } from 'react'
import { Modal } from '@/components/core/dialog/Modal'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Button } from '@/components/core/form/Button'
import { Failure } from '@/components/core/form/Failure'
import { Select } from '@/components/core/menu/Select'
import { agentLookOf } from '@/components/terminal/AgentLooks'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { newPassphrase } from '@/utils/Passphrase'
import { Caption, Group, Hint, Panel } from './Layout'

const DEFAULT_MOTHER_AGENT = 'claude'

// Shown once, since brood keeps only its hash.
function PassphraseShown({ passphrase, onClose }: { passphrase: string; onClose: () => void }) {
  const [copied, setCopied] = useState(false)
  return (
    <Modal
      title="Mother's Passphrase"
      description="Brood keeps only its hash, so this is the only time it is shown. Keep it somewhere safe: brood asks for it again after it restarts."
      size="small"
      onClose={onClose}
      footer={<Button onClick={onClose}>Done</Button>}
    >
      <div className="flex flex-col items-start gap-3">
        <code className="font-mono text-sm break-all text-ink select-all" aria-label="Passphrase">
          {passphrase}
        </code>
        <Button onClick={() => void navigator.clipboard.writeText(passphrase).then(() => setCopied(true))}>{copied ? 'Copied' : 'Copy'}</Button>
      </div>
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
      const refusal = await workspace.updateProfile({ mother: { agent: mother?.agent ?? DEFAULT_MOTHER_AGENT, passphrase } })
      if (refusal === null) setShown(passphrase)
      return refusal
    })

  return (
    <Panel>
      <Caption
        name="Mother"
        hint="The agent that sees every message between the agents in a project and settles their disputes. Open it from + in the tab strip; a project has one."
      >
        {mother ? (
          <div className="max-w-80 font-normal">
            <Select
              label="Mother's agent"
              value={mother.agent}
              options={workspace.agents.map(({ id }) => ({ value: id, label: agentLookOf(id).label }))}
              onChange={(agent) => void saving.run(() => workspace.updateProfile({ mother: { agent } }))}
            />
          </div>
        ) : (
          <Hint>Mother is not set up. Setting it up makes a passphrase it proves its role with.</Hint>
        )}
      </Caption>

      <Group legend="Passphrase">
        {mother && (
          <Hint>
            {mother.unlocked
              ? 'Brood holds the passphrase until it stops, and hands it to mother alone.'
              : 'Locked: brood has restarted since it was given the passphrase. Unlock it to open mother.'}
          </Hint>
        )}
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
          description="At least 12 characters. Brood keeps only its hash, and asks for it again after it restarts."
          fieldLabel="Passphrase"
          placeholder="a passphrase of your own"
          mono
          onSubmit={(passphrase) => workspace.updateProfile({ mother: { agent: mother?.agent ?? DEFAULT_MOTHER_AGENT, passphrase } })}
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
