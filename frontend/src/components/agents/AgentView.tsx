'use client'

import { useState } from 'react'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { DeleteConfirm } from '@/components/dialog/DeleteConfirm'
import { EditableTitle } from '@/components/form/EditableTitle'
import { Failure } from '@/components/form/Failure'
import { TextArea } from '@/components/form/TextArea'
import { Icon, type IconName } from '@/components/icon/Icon'
import { useAgents } from '@/hooks/agents/useAgents'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useDocText } from '@/hooks/doc/useDocText'
import { useTabs } from '@/hooks/tabs/useTabs'
import { PROJECT_ROOT } from '@/types/Tree'
import { readAgentText } from '@/utils/agents/AgentFile'
import { agentPathOf, runSummary } from '@/utils/agents/Agents'
import { deleteDoc, moveDoc } from '@/utils/doc/Docs'
import { docTab } from '@/utils/tabs/Tabs'
import { InstructionsField } from './InstructionsField'

interface AgentViewProps {
  project: string
  name: string
  shown: boolean
}

interface ToolProps {
  icon: IconName
  label: string
  onClick: () => void
  disabled?: boolean
  pressed?: boolean
}

function Tool({ icon, label, onClick, disabled, pressed }: ToolProps) {
  return (
    <button
      type="button"
      className={`${ICON_BUTTON} disabled:opacity-40 aria-pressed:bg-fg/6 aria-pressed:text-fg`}
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      disabled={disabled}
      onClick={onClick}
    >
      <Icon name={icon} size={14} />
    </button>
  )
}

// An agent's page: its file drawn as a form and saved as any file is, with running it and how its last run went.
export function AgentView({ project, name, shown }: AgentViewProps) {
  const path = agentPathOf(name)
  const doc = useDocText(PROJECT_ROOT, path, shown)
  const { agents, runs, error, run, stop } = useAgents(project)
  const tabs = useTabs()
  const work = useAttempt()
  const [asText, setAsText] = useState(false)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const agent = agents.find((one) => one.name === name)
  const last = runs.find((one) => one.agent === name)
  const going = last?.outcome === 'running' ? last : null
  const runnable = agent?.problem === null && doc.text !== null && readAgentText(doc.text).instructions.trim() !== ''

  async function rename(to: string) {
    const target = agentPathOf(to)
    if (going) throw new Error('Stop it before renaming it: its run is kept under its name.')
    await doc.flush()
    await moveDoc(PROJECT_ROOT, path, target)
    tabs.fileMoved(PROJECT_ROOT, path, target)
  }

  async function remove() {
    if (going) stop(going)
    await doc.flush()
    await deleteDoc(PROJECT_ROOT, path)
    tabs.close([docTab(PROJECT_ROOT, path)])
  }

  return (
    <section className="min-h-0 flex-1 overflow-auto px-6 pt-12 pb-24 text-xs text-fg" aria-label={`Agent ${name}`}>
      <div className="mx-auto flex w-full max-w-xl flex-col gap-5">
        <div className="flex items-start gap-4">
          <EditableTitle value={name} label="Agent name" onRename={rename} />
          <div className="ml-auto flex items-center gap-2">
            {going ? (
              <>
                <Tool icon="terminal" label="Open terminal" onClick={() => tabs.watchShell(going.session, name)} />
                <Tool icon="stop" label="Stop" onClick={() => stop(going)} />
              </>
            ) : (
              <Tool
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
            <Tool icon="file-text" label="Show as text" pressed={asText} onClick={() => setAsText(!asText)} />
            <Tool icon="trash" label="Delete Agent" onClick={() => setConfirmingDelete(true)} />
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
