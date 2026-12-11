'use client'

import { useState } from 'react'
import { Button } from '@/components/core/form/Button'
import { Failure } from '@/components/core/form/Failure'
import { TextArea } from '@/components/core/form/TextArea'
import { useInbox } from '@/hooks/inbox/useInbox'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Refusal } from '@/types/Refusal'
import { messageOf } from '@/utils/core/Errors'
import type { InboxItem } from '@/utils/inbox/Inbox'

// The server answers for the project open, so a tab kept for another project shows nothing until its project is open again, and then mounts afresh.
export function InboxView({ project }: { project: string }) {
  const workspace = useWorkspace()
  if (workspace.active?.name !== project) return null
  return <ProjectInbox key={project} project={project} />
}

function ProjectInbox({ project }: { project: string }) {
  const inbox = useInbox(project)

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-6 pt-6 pb-6 text-xs text-ink">
      <Failure message={inbox.failure} />
      {inbox.loaded && inbox.items.length === 0 && <p className="m-auto text-ink-faint">No terminal agent is waiting on you.</p>}
      <ul className="m-0 flex list-none flex-col gap-3 p-0" aria-label="Waiting on you">
        {inbox.items.map((item) => (
          <WaitingTerminalAgent
            key={item.session}
            item={item}
            onAnswer={(answer) => inbox.answer(item.automation, item.node, item.question ?? '', answer)}
          />
        ))}
      </ul>
    </div>
  )
}

interface WaitingTerminalAgentProps {
  item: InboxItem
  onAnswer: (answer: string) => Promise<Refusal>
}

function WaitingTerminalAgent({ item, onAnswer }: WaitingTerminalAgentProps) {
  const tabs = useTabs()
  const [answer, setAnswer] = useState('')
  const [refusal, setRefusal] = useState<Refusal>(null)
  const [sending, setSending] = useState(false)
  const name = `${item.automation} · ${item.node}`

  const send = async () => {
    setSending(true)
    try {
      const refused = await onAnswer(answer)
      setRefusal(refused)
      if (refused === null) setAnswer('')
    } catch (error) {
      setRefusal(messageOf(error))
    } finally {
      setSending(false)
    }
  }

  return (
    <li className="flex flex-col gap-2 rounded-sm border border-ink/10 p-3" aria-label={name}>
      <button
        type="button"
        className="w-fit cursor-pointer font-semibold text-ink/78 hover:text-ink"
        aria-label={`Open ${item.automation}`}
        onClick={() => tabs.openAutomation(item.automation)}
      >
        {name}
      </button>
      <p className="m-0 whitespace-pre-wrap">
        {item.question ?? 'Its terminal agent stopped and is waiting on you. Open the automation to see what it said.'}
      </p>
      <TextArea
        label={`Answer ${item.node}`}
        labelHidden
        value={answer}
        onChange={setAnswer}
        placeholder="Your answer"
        refusal={refusal}
        footer={
          <Button onClick={() => void send()} disabled={sending || answer.trim() === ''}>
            Send
          </Button>
        }
      />
    </li>
  )
}
