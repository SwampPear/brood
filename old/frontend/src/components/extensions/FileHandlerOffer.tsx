import { Button } from '@/components/core/form/Button'
import type { Extension } from '@/types/Extension'
import { PERMISSION_WORDS, sourceWordsOf } from './ExtensionGrant'

interface FileHandlerOfferProps {
  extension: Extension
  project: string
  onAllow: () => void
}

// Shown above the file as text, which is how it stays until the person allows the extension that would show it.
export function FileHandlerOffer({ extension, project, onAllow }: FileHandlerOfferProps) {
  return (
    <section className="flex items-start gap-3 border-b border-sand-300 px-3 py-2 text-xs text-ink" aria-label={`Allow ${extension.title}`}>
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <p className="m-0">
          <span className="font-semibold">{extension.title}</span> can show this file in place of the editor. {sourceWordsOf(extension, project)} It
          asks to:
        </p>
        <ul className="m-0 flex flex-col gap-1 pl-4" aria-label="Permissions">
          {extension.permissions.map((permission) => (
            <li key={permission}>{PERMISSION_WORDS[permission]}</li>
          ))}
        </ul>
      </div>
      <Button onClick={onAllow}>Allow</Button>
    </section>
  )
}
