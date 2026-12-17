'use client'

import { Failure } from '@/components/form/Failure'
import { useInbox } from '@/hooks/inbox/useInbox'
import { useTabs } from '@/hooks/tabs/useTabs'
import { QuestionItem, StuckItem } from './InboxItem'

// Where the agents waiting on the person are answered.
export function InboxView() {
  const { project } = useTabs()
  return project === null ? null : <ProjectInbox key={project} project={project} />
}

function ProjectInbox({ project }: { project: string }) {
  const { inbox, error, answer, dismiss } = useInbox(project)
  const tabs = useTabs()
  const isEmpty = inbox !== null && inbox.questions.length + inbox.stuck.length === 0
  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-6 pt-6 pb-6 text-xs text-fg">
      <Failure message={error} />
      {isEmpty && <p className="m-auto text-fg-faint">No terminal agent is waiting on you.</p>}
      {inbox !== null && !isEmpty && (
        <ul className="m-0 flex list-none flex-col gap-3 p-0" aria-label="Waiting on you">
          {inbox.questions.map((question) => (
            <QuestionItem
              key={question.id}
              question={question}
              onAnswer={(text) => answer(question.id, text)}
              onDismiss={() => dismiss(question.id)}
              onOpen={() => tabs.watchShell(question.session, question.asker)}
            />
          ))}
          {inbox.stuck.map((run) => (
            <StuckItem key={run.session} run={run} onOpen={() => tabs.watchShell(run.session, run.agent)} />
          ))}
        </ul>
      )}
    </div>
  )
}
