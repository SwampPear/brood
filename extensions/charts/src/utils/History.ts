export interface History<State> {
  past: State[]
  present: State
  future: State[]
}

const MOST_STEPS_KEPT = 200

export const historyOf = <State>(present: State): History<State> => ({ past: [], present, future: [] })

// One step per finished gesture: a drag or resize on its stop, typing when it ends. A drag's frames go through `replace`.
export function commit<State>(history: History<State>, next: State): History<State> {
  return { past: [...history.past, history.present].slice(-MOST_STEPS_KEPT), present: next, future: [] }
}

export function replace<State>(history: History<State>, next: State): History<State> {
  return { ...history, present: next }
}

export function undo<State>(history: History<State>): History<State> {
  if (history.past.length === 0) return history
  return { past: history.past.slice(0, -1), present: history.past[history.past.length - 1], future: [history.present, ...history.future] }
}

export function redo<State>(history: History<State>): History<State> {
  if (history.future.length === 0) return history
  return { past: [...history.past, history.present], present: history.future[0], future: history.future.slice(1) }
}
