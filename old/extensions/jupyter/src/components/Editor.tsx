import { useEffect, useRef } from 'react'
import type { Theme } from '@/types/Theme'
import { loadLanguage, monaco, optionsOf } from '@/utils/Monaco'
import { THEME_NAME } from '@/utils/Theme'

interface EditorProps {
  text: string
  onChange: (text: string) => void
  language: string
  theme: Theme
  // A notebook cell: as tall as its text, and focused as it opens.
  cell?: boolean
}

export function Editor({ text, onChange, language, theme, cell = false }: EditorProps) {
  const host = useRef<HTMLDivElement>(null)
  const editor = useRef<monaco.editor.IStandaloneCodeEditor | null>(null)
  const emit = useRef(onChange)
  emit.current = onChange
  const emitted = useRef(text)
  const latest = useRef(text)
  latest.current = text
  const adopting = useRef(false)
  const opening = useRef({ language, theme, cell })
  opening.current = { language, theme, cell }

  useEffect(() => {
    let unmounted = false
    let created: monaco.editor.IStandaloneCodeEditor | null = null

    void loadLanguage(opening.current.language, opening.current.theme).then(() => {
      if (unmounted || !host.current) return
      const { language, cell } = opening.current
      emitted.current = latest.current
      const made = monaco.editor.create(host.current, { ...optionsOf(cell), value: emitted.current, language, theme: THEME_NAME })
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
    const model = editor.current?.getModel()
    if (!model || language === model.getLanguageId()) return
    void loadLanguage(language, opening.current.theme).then(() => monaco.editor.setModelLanguage(model, language))
  }, [language])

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
    <div className={cell ? 'monaco-host' : 'monaco-host monaco-host-full'}>
      <div ref={host} />
    </div>
  )
}
