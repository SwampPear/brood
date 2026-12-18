'use client'

import { useState } from 'react'
import { ToolButton } from '@/components/core/ToolButton'
import { DeleteConfirm } from '@/components/dialog/DeleteConfirm'
import { EditableTitle } from '@/components/form/EditableTitle'
import { Failure } from '@/components/form/Failure'
import { TextArea } from '@/components/form/TextArea'
import { useAgents } from '@/hooks/agents/useAgents'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useNamedFile } from '@/hooks/doc/useNamedFile'
import { useTabs } from '@/hooks/tabs/useTabs'
import { readAgentText } from '@/utils/agents/AgentFile'
import { AGENT_FILES, runSummary } from '@/utils/agents/Agents'
import { InstructionsField } from './InstructionsField'

interface AgentViewProps {
  project: string
  name: string
  shown: boolean
}

// An agent's page: its file drawn as a form and saved as any file is, with running it and how its last run went.
export function AgentView({ project, name, shown }: AgentViewProps) {
  const file = useNamedFile(AGENT_FILES, name, shown)
  const { path, doc } = file
  const { agents, runs, error, run, stop } = useAgents(project)
  const tabs = useTabs()
  const work = useAttempt()
  const [asText, setAsText] = useState(false)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const agent = agents.find((one) => one.name === name)
  const last = runs.find((one) => one.agent === name)
  const going = last?.outcome === 'running' ? last : null
  const read = doc.text === null ? null : readAgentText(doc.text)
  const runnable = agent?.problem === null && read !== null && read.instructions.trim() !== ''

  async function rename(to: string) {
    if (going) throw new Error('Stop it before renaming it: its run is kept under its name.')
    await file.rename(to)
  }

  async function remove() {
    if (going) await stop(going)
    await file.remove()
  }

  return (
    <section className="min-h-0 flex-1 overflow-auto px-6 pt-12 pb-24 text-xs text-fg" aria-label={`Agent ${name}`}>
      <div className="mx-auto flex w-full max-w-xl flex-col gap-5">
        <div className="flex items-start gap-4">
          <EditableTitle value={file.title} label="Agent name" onRename={rename} />
          <div className="ml-auto flex items-center gap-2">
            {going ? (
              <>
                <ToolButton icon="terminal" label="Open terminal" onClick={() => tabs.watchShell(going.session, name)} />
                <ToolButton icon="stop" label="Stop" onClick={() => stop(going)} />
              </>
            ) : read?.isDecision ? (
              <span className="text-fg-faint">Runs as a step of an automation</span>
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
            <ToolButton icon="file-text" label="Show as text" pressed={asText} onClick={() => setAsText(!asText)} />
            <ToolButton icon="trash" label="Delete Agent" onClick={() => setConfirmingDelete(true)} />
          </div>
        </div>
        <Failure message={doc.failure ?? work.failure ?? error ?? agent?.problem ?? null} />
        {doc.text !== null &&
          (asText ? (
            <TextArea tall mono label="File" value={doc.text} onChange={doc.change} placeholder="" />
          ) : (
            <InstructionsField text={doc.text} onChange={doc.change} />
          ))}
        {last && (
          <section className="flex flex-col gap-label" aria-label="Last run">
            <span className="text-fg-faint">{runSummary(last)}</span>
            <Failure message={last.error} />
            {last.note && <p className="m-0 whitespace-pre-wrap">{last.note}</p>}
          </section>
        )}
      </div>
      {confirmingDelete && (
        <DeleteConfirm
          name={name}
          description={going ? `Stops its run and deletes ${path}.` : `Deletes ${path}.`}
          confirmLabel="Delete Agent"
          onDelete={remove}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </section>
  )
}
