'use client'

import { useState } from 'react'
import type { Refusal } from '@/types/Refusal'
import { useAutosave } from './useAutosave'

interface FileDraftOptions<File> {
  file: File
  comparable: (file: File) => string
  onSave: (file: File) => Promise<Refusal>
  busy: boolean
  run: (work: () => Promise<Refusal>) => Promise<void>
}

// A draft of a named file, saved a pause after each change. The name is renamed apart from the draft, at once, so the draft takes whatever it is now.
export function useFileDraft<File extends { name: string }>({ file, comparable, onSave, busy, run }: FileDraftOptions<File>) {
  const [drafted, setDraft] = useState(file)
  // The saved file the draft began from, so a change to it made elsewhere can be told from one made here.
  const [base, setBase] = useState(file)
  const [changedElsewhere, setChangedElsewhere] = useState(false)
  // The draft last sent to be saved, so one refused is not sent again as it stands, and the file changing to it is not taken for a change made elsewhere.
  const [sent, setSent] = useState<string | null>(null)
  const draft: File = { ...drafted, name: file.name }
  const edited = comparable(draft) !== comparable(file)
  const save = () => {
    setSent(comparable(draft))
    return onSave(draft)
  }
  const autosave = useAutosave(edited && !busy && comparable(draft) !== sent ? comparable(draft) : null, () => void run(save))

  // A file changed elsewhere, by hand or by an agent, is taken into a draft with nothing unsaved; a draft with changes of its own keeps them and is warned that its next save writes over the file.
  if (comparable(file) !== comparable(base)) {
    setBase(file)
    const adopt = comparable(drafted) === comparable(base) || comparable(drafted) === comparable(file)
    if (adopt) setDraft(file)
    setChangedElsewhere(!adopt && comparable(file) !== sent)
  }

  return {
    draft,
    setDraft,
    edited,
    save,
    cancelAutosave: autosave.cancel,
    changedElsewhere,
    dismissChangedElsewhere: () => setChangedElsewhere(false),
  }
}
