import type { RunningShell, ShellState } from '@/types/Terminal'

const BY_URGENCY: ShellState[] = ['waiting', 'working', 'idle']

// The state of these shells that most needs the person, or none when none of them is running.
export const mostUrgentOf = (shells: RunningShell[], sessions: string[]) =>
  BY_URGENCY.find((state) => shells.some((shell) => shell.state === state && sessions.includes(shell.session)))
