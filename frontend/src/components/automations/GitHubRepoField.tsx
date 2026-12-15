'use client'

import { useEffect, useState } from 'react'
import { GITHUB_TRIGGERS } from '@/utils/automations/GitHubTrigger'

interface GitHubRepoFieldProps {
  repo: string
  on: string
  onChange: (repo: string) => void
}

// The repo is taken once the field is left or Enter is pressed, so a name half typed is never polled.
export function GitHubRepoField({ repo, on, onChange }: GitHubRepoFieldProps) {
  const [typedRepo, setTypedRepo] = useState(repo)
  useEffect(() => setTypedRepo(repo), [repo])

  return (
    <>
      <span className="shrink-0">{GITHUB_TRIGGERS.find((trigger) => trigger.on === on)?.nodeLabel ?? 'In'}</span>
      <input
        className="min-w-0 flex-1 rounded-sm bg-ink/6 px-[0.4rem] py-[0.2rem] font-medium text-ink outline-none placeholder:text-ink/30 focus:bg-ink/9"
        aria-label="Repo"
        placeholder="owner/name"
        spellCheck={false}
        value={typedRepo}
        onChange={(event) => setTypedRepo(event.target.value)}
        onBlur={() => typedRepo.trim() !== repo && onChange(typedRepo.trim())}
        onKeyDown={(event) => event.key === 'Enter' && event.currentTarget.blur()}
      />
    </>
  )
}
