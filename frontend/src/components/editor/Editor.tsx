'use client'

import './Editor.css'
import type * as Monaco from 'monaco-editor'
import { useEffect, useRef } from 'react'
import { loadLanguage } from './monaco/Highlighter'
import { languageForPath } from './monaco/Languages'
import { loadMonaco, type MonacoApi } from './monaco/Monaco'
import { CELL_OPTIONS, EDITOR_OPTIONS } from './monaco/Options'

interface EditorProps {
  text: string
  onChange: (text: string) => void
  // Decides the language, unless language is given.
  path: string
  themeId: string
  language?: string
  // A notebook cell: as tall as its text, and focused as it opens.
  cell?: boolean
}

export function Editor({ text, onChange, path, themeId, language, cell = false }: EditorProps) {
  const host = useRef<HTMLDivElement>(null)
  const editor = useRef<Monaco.editor.IStandaloneCodeEditor | null>(null)
  const api = useRef<MonacoApi | null>(null)
  const emit = useRef(onChange)
  emit.current = onChange
  const emitted = useRef(text)
  const latest = useRef(text)
  latest.current = text
  const adopting = useRef(false)
  const opening = useRef({ path, themeId, language, cell })
  opening.current = { path, themeId, language, cell }

  useEffect(() => {
    let unmounted = false
    let created: Monaco.editor.IStandaloneCodeEditor | null = null

    void loadMonaco().then(async (monaco) => {
      const { path, themeId, cell } = opening.current
      const language = opening.current.language ?? languageForPath(monaco, path)
      await loadLanguage(monaco, language, themeId)
      if (unmounted || !host.current) return
      api.current = monaco

      emitted.current = latest.current
      const options = cell ? CELL_OPTIONS : EDITOR_OPTIONS
      const made = monaco.editor.create(host.current, { ...options, value: emitted.current, language, theme: themeId })
      created = made
      editor.current = made
      if (cell) {
        const fit = () => {
          if (host.current) host.current.style.height = `${made.getContentHeight()}px`
        }
        made.onDidContentSizeChange(fit)
        fit()
        made.focus()
      }
      made.onDidChangeModelContent(() => {
        if (adopting.current) return
        emitted.current = made.getValue()
        emit.current(emitted.current)
      })
    })

    return () => {
      unmounted = true
      created?.dispose()
      editor.current = null
    }
  }, [])

  useEffect(() => {
    api.current?.editor.setTheme(themeId)
  }, [themeId])

  useEffect(() => {
    const monaco = api.current
    const model = editor.current?.getModel()
    if (!monaco || !model) return
    const next = language ?? languageForPath(monaco, path)
    if (next === model.getLanguageId()) return
    monaco.editor.setModelLanguage(model, next)
    void loadLanguage(monaco, next, opening.current.themeId)
  }, [path, language])

  // Text that did not come from this editor was written somewhere else. It goes in as an edit, so the undo stack and the caret survive it, and is not handed back as typing, which would save it over whatever is written next.
  useEffect(() => {
    const model = editor.current?.getModel()
    if (!editor.current || !model || text === emitted.current) return
    emitted.current = text
    const selections = editor.current.getSelections()
    adopting.current = true
    try {
      model.pushEditOperations(selections, [{ range: model.getFullModelRange(), text }], () => selections)
    } finally {
      adopting.current = false
    }
  }, [text])

  return (
    <div className={cell ? 'monaco-host relative' : 'monaco-host relative h-full min-h-0'}>
      <div className={cell ? undefined : 'h-full'} ref={host} />
    </div>
  )
}
