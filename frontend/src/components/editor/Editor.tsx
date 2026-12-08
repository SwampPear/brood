'use client'

import 'katex/dist/katex.min.css'
import './Editor.css'
import type * as Monaco from 'monaco-editor'
import { useEffect, useRef, useState } from 'react'
import { ITEM, SURFACE } from '@/components/core/menu/Menu'
import { cx } from '@/utils/Cx'
import { toggleWrap, triggerAt, type Command, type Trigger } from './Commands'
import { IN_MARKDOWN, installLists } from './lists/MonacoLists'
import { loadLanguage } from './monaco/Highlighter'
import { languageForPath } from './monaco/Languages'
import { loadMonaco, type MonacoApi } from './monaco/Monaco'
import { CODE, PROSE } from './monaco/Options'
import { LivePreview } from './preview/LivePreview'

interface EditorProps {
  text: string
  onChange: (text: string) => void
  // Decides the language, and with it whether the file is prose or code.
  path: string
  themeId: string
}

interface OpenTrigger extends Trigger {
  index: number
}

interface CommandMenu {
  trigger: OpenTrigger
  top: number
  left: number
}

// The sizes globals give each heading level, so the caret on a heading is as tall as its text.
const HEADING_SCALE = [1.6, 1.32, 1.15, 1.04, 1, 1]

function caretScale(line: string) {
  const heading = /^(#{1,6})\s/.exec(line)
  return heading ? HEADING_SCALE[heading[1].length - 1] : 1
}

const isProse = (language: string) => language === 'markdown'

const optionsFor = (language: string) => (isProse(language) ? PROSE : CODE)

export function Editor({ text, onChange, path, themeId }: EditorProps) {
  const host = useRef<HTMLDivElement>(null)
  const editor = useRef<Monaco.editor.IStandaloneCodeEditor | null>(null)
  const preview = useRef<LivePreview | null>(null)
  const api = useRef<MonacoApi | null>(null)
  const emit = useRef(onChange)
  emit.current = onChange
  const emitted = useRef(text)
  const latest = useRef(text)
  latest.current = text
  const adopting = useRef(false)
  const trigger = useRef<OpenTrigger | null>(null)
  const [menu, setMenu] = useState<CommandMenu | null>(null)
  const [prose, setProse] = useState(true)
  const opening = useRef({ path, themeId })
  opening.current = { path, themeId }

  useEffect(() => {
    let unmounted = false
    let created: Monaco.editor.IStandaloneCodeEditor | null = null
    const keys: Monaco.IDisposable[] = []

    void loadMonaco().then(async (monaco) => {
      const { path, themeId } = opening.current
      const language = languageForPath(monaco, path)
      await loadLanguage(monaco, language, themeId)
      if (unmounted || !host.current) return
      api.current = monaco

      emitted.current = latest.current
      const made = monaco.editor.create(host.current, { ...optionsFor(language), value: emitted.current, language, theme: themeId })
      created = made
      editor.current = made
      setProse(isProse(language))
      preview.current = new LivePreview(made, monaco)
      preview.current.setEnabled(isProse(language))

      const wrap = (id: string, label: string, keyCode: number, marker: string) =>
        made.addAction({
          id,
          label,
          keybindings: [monaco.KeyMod.CtrlCmd | keyCode],
          keybindingContext: IN_MARKDOWN,
          run: () => toggleWrap(made, marker),
        })
      keys.push(
        wrap('brood.bold', 'Bold', monaco.KeyCode.KeyB, '**'),
        wrap('brood.italic', 'Italic', monaco.KeyCode.KeyI, '*'),
        ...installLists(made, monaco, () => adopting.current),
      )

      const close = () => {
        trigger.current = null
        setMenu(null)
      }

      const sizeCaret = () => {
        const model = made.getModel()
        if (!model || !host.current) return
        const line = made.getPosition()?.lineNumber ?? 1
        host.current.style.setProperty('--caret-scale', String(caretScale(model.getLineContent(line))))
      }

      const updateMenu = () => {
        const model = made.getModel()
        const selection = made.getSelection()
        if (!model || !selection || !selection.isEmpty() || !isProse(model.getLanguageId())) return close()
        const found = triggerAt(model.getValue(), model.getOffsetAt(selection.getPosition()))
        if (!found) return close()
        const index = trigger.current?.from === found.from ? trigger.current.index : 0
        trigger.current = { ...found, index: Math.min(index, found.items.length - 1) }
        const at = made.getScrolledVisiblePosition(model.getPositionAt(found.from))
        const box = host.current?.getBoundingClientRect()
        setMenu(at && box ? { trigger: trigger.current, top: box.top + at.top + at.height, left: box.left + at.left } : null)
      }

      made.onDidChangeModelContent(() => {
        if (adopting.current) return
        emitted.current = made.getValue()
        emit.current(emitted.current)
        updateMenu()
        sizeCaret()
      })
      made.onDidChangeCursorSelection(updateMenu)
      made.onDidChangeCursorPosition(sizeCaret)
      made.onDidBlurEditorText(close)
      sizeCaret()
    })

    return () => {
      unmounted = true
      keys.forEach((key) => key.dispose())
      preview.current?.dispose()
      preview.current = null
      created?.dispose()
      editor.current = null
    }
  }, [])

  // The menu takes the arrow keys only while it is open; listening on capture gets to them before Monaco's own bindings.
  useEffect(() => {
    if (!menu) return
    const onKeyDown = (event: KeyboardEvent) => {
      const current = trigger.current
      if (!current) return
      const move = (step: number) => {
        event.preventDefault()
        event.stopPropagation()
        const index = (current.index + step + current.items.length) % current.items.length
        trigger.current = { ...current, index }
        setMenu((was) => was && { ...was, trigger: trigger.current! })
      }
      if (event.key === 'ArrowDown') return move(1)
      if (event.key === 'ArrowUp') return move(-1)
      if (event.key === 'Escape') {
        event.preventDefault()
        trigger.current = null
        return setMenu(null)
      }
      if (event.key === 'Enter') {
        event.preventDefault()
        event.stopPropagation()
        run(current.items[current.index], current)
      }
    }
    window.addEventListener('keydown', onKeyDown, true)
    return () => window.removeEventListener('keydown', onKeyDown, true)
  }, [menu])

  function run(command: Command, current: Trigger) {
    if (!editor.current) return
    trigger.current = null
    setMenu(null)
    command.run(editor.current, current.from, current.to)
  }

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
    editor.current?.updateOptions(optionsFor(language))
    setProse(isProse(language))
    preview.current?.setEnabled(isProse(language))
    void loadLanguage(monaco, language, opening.current.themeId).then(() => preview.current?.refresh())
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
    <div className={cx('monaco-host relative h-full min-h-0', prose && 'prose')}>
      <div className="monaco-mount h-full" ref={host} />
      {menu && (
        <ul className={cx(SURFACE, 'fixed m-0 mt-1 list-none')} role="listbox" aria-label="Commands" style={{ top: menu.top, left: menu.left }}>
          {menu.trigger.items.map((command, index) => (
            <li
              key={command.title}
              className={cx(ITEM, 'gap-3')}
              role="option"
              aria-selected={index === menu.trigger.index}
              data-highlighted={index === menu.trigger.index ? '' : undefined}
              onMouseDown={(event) => {
                event.preventDefault()
                run(command, menu.trigger)
              }}
            >
              <span>{command.title}</span>
              <span className="ml-auto text-[0.7rem] text-ink/40">{command.hint}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
