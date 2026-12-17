'use client'

import { useEffect, useState } from 'react'
import { Failure } from '@/components/form/Failure'
import { basename } from '@/utils/core/Path'
import { docImageUrl } from '@/utils/doc/Docs'

// Loaded afresh each time the tab is shown, so an image rewritten on disk, such as a plot an agent made again, is current.
export function ImageView({ root, path, shown }: { root: string; path: string; shown: boolean }) {
  const [shownAt, setShownAt] = useState<number | null>(null)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    if (!shown) return
    setShownAt(Date.now())
    setFailed(false)
  }, [shown])

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <Failure message={failed ? `${basename(path)} could not be shown.` : null} className="px-3 py-1 text-xs" />
      <div className="grid min-h-0 flex-1 place-items-center overflow-auto p-8">
        {!failed && shownAt !== null && (
          <img
            src={`${docImageUrl(root, path)}&shown=${shownAt}`}
            alt={basename(path)}
            onError={() => setFailed(true)}
            className="max-h-full max-w-full object-contain"
          />
        )}
      </div>
    </div>
  )
}
