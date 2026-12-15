'use client'

import { useState } from 'react'
import { ToolButton } from '@/components/core/ToolButton'
import { DeleteConfirm } from '@/components/dialog/DeleteConfirm'
import { EditableTitle } from '@/components/form/EditableTitle'
import { Failure } from '@/components/form/Failure'
import { TextArea } from '@/components/form/TextArea'
import { useAgents } from '@/hooks/agents/useAgents'
import { useAutomations } from '@/hooks/automations/useAutomations'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useNamedFile } from '@/hooks/doc/useNamedFile'
import { isActive, readNodes, withActive } from '@/utils/automations/AutomationFile'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import { AutomationDiagram } from './AutomationDiagram'
import { LastRun } from './LastRun'

interface AutomationViewProps {
  project: string
  name: string
  shown: boolean
}

// An automation's page: its file drawn as a diagram and saved as any file is, with running it and how its last run went.
export function AutomationView({ project, name, shown }: AutomationViewProps) {
  const file = useNamedFile(AUTOMATION_FILES, name, shown)
  const { path, doc } = file
  const { automations, runs, error, run, stop } = useAutomations(project)
  const { agents } = useAgents(project)
  const work = useAttempt()
  const [askedForText, setAskedForText] = useState(false)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const automation = automations.find((one) => one.name === name)
  const last = runs.find((one) => one.automation === name)
  const going = last?.outcome === 'running'
  const nodes = doc.text === null ? null : readNodes(doc.text)
  const asText = askedForText || nodes === null
  const runnable = automation?.problem === null && nodes?.some((node) => node.agent !== null)

  async function rename(to: string) {
    if (going) throw new Error('Stop it before renaming it: its run is kept under its name.')
    await file.rename(to)
  }

  async function remove() {
    if (going) await stop(name)
    await file.remove()
  }

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-3 p-3 text-xs text-fg" aria-label={`Automation ${name}`}>
      <div className="flex items-start gap-4 px-3 pt-3">
        <EditableTitle value={name} label="Automation name" onRename={rename} />
        <div className="ml-auto flex items-center gap-2">
          {doc.text !== null && (
            <label className="flex items-center gap-2 text-fg/70" title="Its triggers start it while it is active">
              <input
                type="checkbox"
                className="m-0 accent-accent"
                checked={isActive(doc.text)}
                onChange={(event) => doc.text !== null && doc.change(withActive(doc.text, event.target.checked))}
              />
              Active
            </label>
          )}
          {going ? (
            <ToolButton icon="stop" label="Stop" disabled={work.busy} onClick={() => void work.attempt(() => stop(name))} />
          ) : (
            <ToolButton
              icon="play"
              label="Run"
              disabled={work.busy || !runnable}
              onClick={() =>
                void work.attempt(async () => {
                  await doc.flush()
                  await run(name)
                })
              }
            />
          )}
          <ToolButton icon="file-text" label="Show as text" pressed={asText} onClick={() => setAskedForText(!asText)} />
          <ToolButton icon="trash" label="Delete Automation" onClick={() => setConfirmingDelete(true)} />
        </div>
      </div>
      <Failure message={doc.failure ?? work.failure ?? error ?? automation?.problem ?? automation?.notice ?? null} />
      {doc.text !== null &&
        (asText ? (
          <TextArea tall mono label="File" value={doc.text} onChange={doc.change} placeholder="" />
        ) : (
          <AutomationDiagram text={doc.text} onChange={doc.change} steps={last?.steps ?? []} agents={agents.map((agent) => agent.name)} />
        ))}
      {last && (
        <div className="max-h-2/5 shrink-0 overflow-auto px-3 pb-3">
          <LastRun run={last} />
        </div>
      )}
      {confirmingDelete && (
        <DeleteConfirm
          name={name}
          description={going ? `Stops its run and deletes ${path}.` : `Deletes ${path}.`}
          confirmLabel="Delete Automation"
          onDelete={remove}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </section>
  )
}
