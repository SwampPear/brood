import { useEffect, useMemo, useRef, useState } from 'react'
import { commit, type History, historyOf, redo, replace, undo } from './History'

// How a canvas changes its document: a frame of a gesture, a finished step, or a move through the history.
export interface CanvasEdits<Document> {
  present: () => Document
  frame: (next: Document) => void
  step: (next: Document) => void
  undo: () => void
  redo: () => void
}

interface CanvasHistoryProps<Document> {
  text: string // The file's, as it stands.
  parse: (text: string) => Document // Throws why a text is no document.
  serialize: (document: Document) => string
  empty: Document
  onChange: (text: string) => void
}

type Parsed<Document> = { document: Document; failure: null } | { document: null; failure: string }

// A file's document and its undo history. Each finished step is written back as text. A file that does not parse is answered as its failure and never written over.
export function useCanvasHistory<Document>({ text, parse, serialize, empty, onChange }: CanvasHistoryProps<Document>) {
  const parsed = useMemo((): Parsed<Document> => {
    try {
      return { document: parse(text), failure: null }
    } catch (error) {
      return { document: null, failure: (error as Error).message }
    }
  }, [text])
  const [history, setHistory] = useState(() => historyOf(parsed.document ?? empty))
  const historyNow = useRef(history)
  const gestureBase = useRef<Document | null>(null)
  const lastWritten = useRef(text)
  // The document as it stands on disk, in the form it would be written, so an unchanged one is never written, an empty file included.
  const onDisk = useRef(serialize(parsed.document ?? empty))

  function show(next: History<Document>) {
    historyNow.current = next
    setHistory(next)
  }

  // A write from outside starts a fresh history, since undoing past it would bring back what the other writer removed. Our own write coming back is not one.
  useEffect(() => {
    if (text === lastWritten.current || parsed.document === null) return
    lastWritten.current = text
    gestureBase.current = null
    onDisk.current = serialize(parsed.document)
    show(historyOf(parsed.document))
  }, [text, parsed])

  function save(document: Document) {
    const serialized = serialize(document)
    if (serialized === onDisk.current) return
    onDisk.current = serialized
    lastWritten.current = serialized
    onChange(serialized)
  }

  function travel(move: (history: History<Document>) => History<Document>) {
    if (gestureBase.current !== null) return
    show(move(historyNow.current))
    save(historyNow.current.present)
  }

  const edits: CanvasEdits<Document> = {
    present: () => historyNow.current.present,
    frame: (next) => {
      gestureBase.current ??= historyNow.current.present
      show(replace(historyNow.current, next))
    },
    step: (next) => {
      const base = gestureBase.current ?? historyNow.current.present
      gestureBase.current = null
      const unchanged = serialize(next) === serialize(base)
      show(unchanged ? replace(historyNow.current, next) : commit(replace(historyNow.current, base), next))
      save(next)
    },
    undo: () => travel(undo),
    redo: () => travel(redo),
  }

  return { document: history.present, failure: parsed.failure, edits }
}
