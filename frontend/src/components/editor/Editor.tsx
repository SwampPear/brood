'use client'

import './Editor.css'
import type * as Monaco from 'monaco-editor'
import { useEffect, useRef } from 'react'
import { loadLanguage } from './monaco/Highlighter'
import { languageForPath } from './monaco/Languages'
import { loadMonaco, type MonacoApi } from './monaco/Monaco'
import { EDITOR_OPTIONS } from './monaco/Options'

interface EditorProps {
  text: string
  onChange: (text: string) => void
  // Decides the language.
  path: string
  themeId: string
}

export function Editor({ text, onChange, path, themeId }: EditorProps) {
  const host = useRef<HTMLDivElement>(null)
  const editor = useRef<Monaco.editor.IStandaloneCodeEditor | null>(null)
  const api = useRef<MonacoApi | null>(null)
  const emit = useRef(onChange)
  emit.current = onChange
  const emitted = useRef(text)
  const latest = useRef(text)
  latest.current = text
  const adopting = useRef(false)
  const opening = useRef({ path, themeId })
  opening.current = { path, themeId }

  useEffect(() => {
    let unmounted = false
    let created: Monaco.editor.IStandaloneCodeEditor | null = null

    void loadMonaco().then(async (monaco) => {
      const { path, themeId } = opening.current
      const language = languageForPath(monaco, path)
      await loadLanguage(monaco, language, themeId)
      if (unmounted || !host.current) return
      api.current = monaco

      emitted.current = latest.current
      const made = monaco.editor.create(host.current, { ...EDITOR_OPTIONS, value: emitted.current, language, theme: themeId })
      created = made
      editor.current = made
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
    const language = languageForPath(monaco, path)
    if (language === model.getLanguageId()) return
    monaco.editor.setModelLanguage(model, language)
    void loadLanguage(monaco, language, opening.current.themeId)
  }, [path])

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
    <div className="monaco-host relative h-full min-h-0">
      <div className="h-full" ref={host} />
    </div>
  )
}
