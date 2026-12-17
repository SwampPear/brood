'use client'

interface RepoFieldProps {
  on: string
  repo: string
  onChange: (repo: string) => void
}

export const CARD_INPUT = 'min-w-0 rounded-sm bg-fg/6 px-pad py-[0.2rem] font-medium text-fg outline-none placeholder:text-fg/30 focus:bg-fg/9'

const WORDS: Record<string, string> = { pull_request: 'New PR in', issue: 'New issue in' }

// The repo a GitHub trigger watches. It is taken once the field is left or Enter is pressed, so a name half typed is never polled.
export function RepoField({ on, repo, onChange }: RepoFieldProps) {
  return (
    <>
      <span className="shrink-0 text-fg-faint">{WORDS[on] ?? on}</span>
      <input
        key={repo}
        className={`${CARD_INPUT} w-32`}
        aria-label="Repo"
        placeholder="owner/name"
        spellCheck={false}
        defaultValue={repo}
        onBlur={(event) => event.target.value.trim() !== repo && onChange(event.target.value.trim())}
        onKeyDown={(event) => event.key === 'Enter' && event.currentTarget.blur()}
      />
    </>
  )
}
