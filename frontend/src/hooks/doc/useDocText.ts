'use client'

import { useEffect, useRef, useState } from 'react'
import { broodApi, refusalOf } from '@/api/BroodApi'
import type { Refusal } from '@/types/Refusal'
import { forgetUnsavedText, stashUnsavedText, unsavedTextOf, type DocPlace } from '@/utils/UnsavedDocs'

const SAVE_DELAY_MS = 500
const FOLLOW_EVERY_MS = 1000

// A document's text, written back a moment after typing stops and re-read while it is shown, so a write from an agent or a shell appears.
// Saves go to wherever the document is now, so a rename while an edit is pending moves the edit with it. Typing not yet on disk always wins over what is there.
export function useDocText(place: DocPlace, shown: boolean) {
  const [text, setText] = useState<string | null>(null)
  const [refusal, setRefusal] = useState<Refusal>(null)
  const where = useRef(place)
  where.current = place
  const unsaved = useRef<string | null>(null)
  const stashedAt = useRef<DocPlace | null>(null)
  const saving = useRef(false)
  const reading = useRef(false)
  const edits = useRef(0)
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)

  const failureOf = (work: Promise<unknown>) => refusalOf(work).catch((error: Error) => error.message)

  function stash() {
    if (unsaved.current === null) return
    if (stashedAt.current) forgetUnsavedText(stashedAt.current)
    stashedAt.current = where.current
    stashUnsavedText(where.current, unsaved.current)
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
      setRefusal(failure)
      if (failure !== null) {
        unsaved.current ??= next
        return stash()
      }
      if (unsaved.current !== null) return save()
      if (stashedAt.current) forgetUnsavedText(stashedAt.current)
      stashedAt.current = null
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
        if (edits.current === editsBefore && unsaved.current === null && !saving.current) setText(disk)
      }),
    ).then((failure) => {
      reading.current = false
      setRefusal(failure)
    })
  }

  useEffect(() => {
    const restored = unsavedTextOf(place)
    if (restored === null) follow()
    else {
      stashedAt.current = place
      setText(restored)
      unsaved.current = restored
      save()
    }
    const onPageHide = () => {
      stash()
      save(true)
    }
    window.addEventListener('pagehide', onPageHide)
    return () => {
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
