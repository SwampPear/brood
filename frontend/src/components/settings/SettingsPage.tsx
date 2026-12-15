import type { ReactNode } from 'react'

// The scrolling page a tab of settings is drawn on. `missing` is shown in its place when there is nothing to set.
export function SettingsPage({ missing, children }: { missing?: string; children?: ReactNode }) {
  if (missing) return <div className="p-inset text-xs text-fg/60">{missing}</div>
  return (
    <div className="min-h-0 flex-1 overflow-auto px-6 pt-12 pb-24 text-xs">
      <div className="mx-auto flex w-full max-w-xl flex-col gap-5">{children}</div>
    </div>
  )
}
