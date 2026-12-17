'use client'

import { useState } from 'react'
import { Button } from '@/components/core/form/Button'
import { Caption } from '@/components/core/form/Caption'
import { Failure } from '@/components/core/form/Failure'
import { FormColumn } from '@/components/core/form/FormColumn'
import { useConnectors } from '@/hooks/connectors/useConnectors'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Connector } from '@/types/Connector'
import type { Refusal } from '@/types/Refusal'
import { PanelRow, PanelTable } from './PanelTable'

const TOKEN_FIELD = 'w-56 rounded-sm bg-ink/6 px-[0.4rem] py-[0.25rem] font-medium text-ink outline-none placeholder:text-ink/30 focus:bg-ink/9'

interface TokenFormProps {
  connector: Connector
  busy: boolean
  onConnect: (token: string) => void
}

function TokenForm({ connector, busy, onConnect }: TokenFormProps) {
  const [token, setToken] = useState('')
  return (
    <form
      className="flex items-center gap-[0.5rem]"
      onSubmit={(event) => {
        event.preventDefault()
        onConnect(token)
      }}
    >
      <input
        className={TOKEN_FIELD}
        type="password"
        autoComplete="off"
        aria-label={`${connector.title} token`}
        placeholder="Token"
        value={token}
        onChange={(event) => setToken(event.target.value)}
      />
      <Button submit disabled={busy || token.trim() === ''}>
        Connect
      </Button>
    </form>
  )
}

export function ConnectorsPanel() {
  const workspace = useWorkspace()
  const { connectors, failure, connect, disconnect } = useConnectors(workspace.automationsHeard)
  const form = useRefusableSubmit()
  const run = (work: () => Promise<Refusal>) => {
    form.refuse(null)
    void form.run(work)
  }

  return (
    <FormColumn>
      <Caption name="Connectors" hint="Services that can start an automation. Tokens are kept on this machine, for every profile.">
        <PanelTable>
          {connectors.map((connector) => (
            <PanelRow
              key={connector.id}
              label={connector.title}
              hint={connector.account || 'Not connected'}
              actions={
                <>
                  {(!connector.account || connector.problem) && (
                    <TokenForm connector={connector} busy={form.busy} onConnect={(token) => run(() => connect(connector.id, token))} />
                  )}
                  {connector.account && (
                    <Button disabled={form.busy} onClick={() => run(() => disconnect(connector.id))}>
                      Disconnect
                    </Button>
                  )}
                </>
              }
            />
          ))}
        </PanelTable>
        {connectors.map((connector) => connector.problem && <Failure key={connector.id} message={connector.problem} />)}
        <Failure message={failure ?? form.refusal} />
      </Caption>
    </FormColumn>
  )
}
