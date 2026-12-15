import { Button } from '@/components/core/form/Button'
import type { Extension, ExtensionPermission } from '@/types/Extension'

export const PERMISSION_WORDS: Record<ExtensionPermission, string> = {
  'docs:read': 'Read every document in this project and its repos, apart from hidden files, and send what it reads anywhere.',
  'docs:write': "Change any document in this project and its repos, apart from hidden files and brood's agents, automations and extensions.",
  tabs: 'Open documents in tabs.',
  events: 'Know when files change.',
  file: 'Show each file of its kind you open in place of the editor, change it, read the images beside it, and send what it reads anywhere.',
  decide: 'Send what it chooses to a decision model, through the key you set in brood, at your cost.',
  generate: 'Send what it chooses to a reasoning model, which writes an answer, through the key you set in brood, at your cost.',
}

export const sourceWordsOf = (extension: Extension, project: string) =>
  extension.source === 'user' ? 'One of your own extensions.' : `An extension of the project ${project}.`

interface ExtensionGrantProps {
  extension: Extension
  project: string
  onAllow: () => void
}

export function ExtensionGrant({ extension, project, onAllow }: ExtensionGrantProps) {
  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-auto px-6 pt-12 pb-24 text-xs text-ink">
      <section className="mx-auto flex w-full max-w-[36rem] flex-col gap-4" aria-label={`Allow ${extension.title}`}>
        <h1 className="m-0 text-base font-semibold">{extension.title}</h1>
        <p className="m-0 text-ink-soft">{sourceWordsOf(extension, project)} It asks to:</p>
        <ul className="m-0 flex flex-col gap-1 pl-4" aria-label="Permissions">
          {extension.permissions.map((permission) => (
            <li key={permission}>{PERMISSION_WORDS[permission]}</li>
          ))}
        </ul>
        <Button onClick={onAllow}>Allow</Button>
      </section>
    </div>
  )
}
