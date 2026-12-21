'use client'

import './Editor.css'
import type * as Monaco from 'monaco-editor'
import { useEffect, useRef } from 'react'
import type { Theme } from '@/types/Theme'
import { languageForPath } from '@/utils/editor/Languages'
import { defineTheme, loadMonaco, type MonacoApi } from '@/utils/editor/Monaco'
import { EDITOR_OPTIONS } from '@/utils/editor/Options'

interface EditorProps {
  text: string
  onChange: (text: string) => void
  path: string // Decides the language.
  theme: Theme
}

export function Editor({ text, onChange, path, theme }: EditorProps) {
  const host = useRef<HTMLDivElement>(null)
  const editor = useRef<Monaco.editor.IStandaloneCodeEditor | null>(null)
  const api = useRef<MonacoApi | null>(null)
  const emit = useRef(onChange)
  emit.current = onChange
  const emitted = useRef(text) // The text the editor holds that it has also told the page of.
  const latest = useRef({ text, path, theme })
  latest.current = { text, path, theme }
  const adopting = useRef(false)

  useEffect(() => {
    let unmounted = false
    let created: Monaco.editor.IStandaloneCodeEditor | null = null

    void loadMonaco().then((monaco) => {
      if (unmounted || !host.current) return
      api.current = monaco
      const { text, path, theme } = latest.current
      emitted.current = text
      const made = monaco.editor.create(host.current, {
        ...EDITOR_OPTIONS,
        value: text,
        language: languageForPath(monaco, path),
        theme: defineTheme(monaco, theme),
      })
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
    if (api.current) api.current.editor.setTheme(defineTheme(api.current, theme))
  }, [theme])

  useEffect(() => {
    const monaco = api.current
    const model = editor.current?.getModel()
    if (monaco && model) monaco.editor.setModelLanguage(model, languageForPath(monaco, path))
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
