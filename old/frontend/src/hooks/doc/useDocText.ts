'use client'

import { useEffect, useRef, useState } from 'react'
import { ApiRefusal, broodApi } from '@/api/BroodApi'
import type { Refusal } from '@/types/Refusal'
import { forgetUnsavedText, stashUnsavedText, unsavedTextOf, type DocPlace } from '@/utils/doc/UnsavedDocs'

const SAVE_DELAY_MS = 500
const FOLLOW_EVERY_MS = 1000

const NOT_RESTORED = 'Typing from before this note was last closed was not put back: the file has changed on disk since.'
const NOT_KEPT = 'It could not be kept for later either, so it is lost if this tab closes.'

interface Failure {
  message: string
  // The server turned it down, so trying the same thing again cannot succeed.
  refused: boolean
}

const failureOf = (work: Promise<unknown>): Promise<Failure | null> =>
  work.then(
    () => null,
    (error: Error) => ({ message: error.message, refused: error instanceof ApiRefusal }),
  )

// A document's text, written back a moment after typing stops and re-read while it is shown, so a write from an agent or a shell appears.
// Saves go to wherever the document is now, so a rename while an edit is pending moves the edit with it. Typing not yet on disk always wins over what is there.
export function useDocText(place: DocPlace, shown: boolean) {
  const [text, setText] = useState<string | null>(null)
  const [refusal, setRefusal] = useState<Refusal>(null)
  const where = useRef(place)
  where.current = place
  const mounted = useRef(true)
  const onDisk = useRef<string | null>(null)
  const unsaved = useRef<string | null>(null)
  const stashedAt = useRef<DocPlace | null>(null)
  const saving = useRef(false)
  const reading = useRef(false)
  const edits = useRef(0)
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)

  function forgetStash() {
    if (stashedAt.current) forgetUnsavedText(stashedAt.current)
    stashedAt.current = null
  }

  function stash(): boolean {
    if (unsaved.current === null || onDisk.current === null) return true
    forgetStash()
    stashedAt.current = where.current
    return stashUnsavedText(where.current, { text: unsaved.current, typedOver: onDisk.current })
  }

  // One save at a time, so an older text can never land after a newer one; typing that arrives meanwhile goes in the next. Only a closing page cannot wait.
  function save(asPageCloses = false) {
    if (timer.current) clearTimeout(timer.current)
    timer.current = null
    if (unsaved.current === null || (saving.current && !asPageCloses)) return
    const next = unsaved.current
    unsaved.current = null
    saving.current = true
    const { project, root, path } = where.current
    void failureOf(broodApi.writeDoc(project, root, path, next, asPageCloses)).then((failure) => {
      saving.current = false
      if (failure === null) {
        onDisk.current = next
        setRefusal(null)
        if (unsaved.current !== null) return save()
        return forgetStash()
      }
      unsaved.current ??= next
      // A closed tab whose save was turned down, its file deleted or moved away, has nowhere left to go.
      if (!mounted.current && failure.refused) return forgetStash()
      const kept = stash()
      setRefusal(kept ? failure.message : `${failure.message} ${NOT_KEPT}`)
    })
  }

  function follow() {
    if (saving.current || reading.current) return
    if (unsaved.current !== null) return timer.current === null && save()
    const editsBefore = edits.current
    const { project, root, path } = where.current
    reading.current = true
    void failureOf(
      broodApi.readDoc(project, root, path).then((disk) => {
        onDisk.current = disk
        if (edits.current === editsBefore && unsaved.current === null && !saving.current) setText(disk)
      }),
    ).then((failure) => {
      reading.current = false
      setRefusal(failure?.message ?? null)
    })
  }

  // Typing stashed when this note last closed goes back only over the text it was typed over: if that is what is on disk it is saved now, and if the file has moved on the file wins.
  function restore() {
    const stashedText = unsavedTextOf(place)
    if (stashedText === null) return follow()
    stashedAt.current = place
    reading.current = true
    void failureOf(
      broodApi.readDoc(place.project, place.root, place.path).then((disk) => {
        onDisk.current = disk
        if (disk === stashedText.typedOver && disk !== stashedText.text) {
          setText(stashedText.text)
          unsaved.current = stashedText.text
          return save()
        }
        forgetStash()
        setText(disk)
        if (disk !== stashedText.text) setRefusal(NOT_RESTORED)
      }),
    ).then((failure) => {
      reading.current = false
      if (failure === null) return
      if (failure.refused) forgetStash()
      setRefusal(failure.message)
    })
  }

  useEffect(() => {
    mounted.current = true
    restore()
    const onPageHide = () => {
      stash()
      save(true)
    }
    window.addEventListener('pagehide', onPageHide)
    return () => {
      mounted.current = false
      window.removeEventListener('pagehide', onPageHide)
      save()
    }
  }, [])

  useEffect(() => {
    if (!shown) return
    const followWhileVisible = () => document.visibilityState === 'visible' && follow()
    followWhileVisible()
    const every = setInterval(followWhileVisible, FOLLOW_EVERY_MS)
    window.addEventListener('focus', followWhileVisible)
    return () => {
      clearInterval(every)
      window.removeEventListener('focus', followWhileVisible)
    }
  }, [shown])

  return {
    text,
    refusal,
    change(next: string) {
      edits.current += 1
      setText(next)
      unsaved.current = next
      if (timer.current) clearTimeout(timer.current)
      timer.current = setTimeout(save, SAVE_DELAY_MS)
    },
  }
}
