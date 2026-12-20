'use client'

import { useState, type ReactNode } from 'react'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { TextArea } from '@/components/form/TextArea'
import { useAttempt } from '@/hooks/core/useAttempt'
import type { AgentRun } from '@/types/Agent'
import type { Question } from '@/types/Inbox'

function Item({ name, children }: { name: string; children: ReactNode }) {
  return (
    <li className="flex flex-col gap-2 rounded-sm border border-fg/10 p-3" aria-label={name}>
      <span className="font-semibold">{name}</span>
      {children}
    </li>
  )
}

interface QuestionItemProps {
  question: Question
  onAnswer: (answer: string) => Promise<unknown>
  onDismiss: () => Promise<unknown>
  onOpen: () => void
}

export function QuestionItem({ question, onAnswer, onDismiss, onOpen }: QuestionItemProps) {
  const [answer, setAnswer] = useState('')
  const { failure, busy, attempt } = useAttempt()
  return (
    <Item name={question.asker}>
      <p className="m-0 whitespace-pre-wrap">{question.question}</p>
      <TextArea label={`Answer ${question.asker}`} value={answer} onChange={setAnswer} placeholder="Your answer" />
      <Failure message={failure} />
      <div className="flex gap-2">
        <Button disabled={busy || answer.trim() === ''} onClick={() => void attempt(() => onAnswer(answer))}>
          Send
        </Button>
        <Button disabled={busy} onClick={() => void attempt(onDismiss)}>
          Dismiss
        </Button>
        <Button onClick={onOpen}>Open terminal</Button>
      </div>
    </Item>
  )
}

export function StuckItem({ run, onOpen }: { run: AgentRun; onOpen: () => void }) {
  return (
    <Item name={run.agent}>
      <p className="m-0">Its run is waiting on you in its terminal, as at a login or a question about trusting the folder.</p>
      <div>
        <Button onClick={onOpen}>Open terminal</Button>
      </div>
    </Item>
  )
}
