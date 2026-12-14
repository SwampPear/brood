import './notebook.css'
import { useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { NotebookView } from '@/components/NotebookView'
import type { Theme } from '@/types/Theme'
import { brood } from '@/utils/Brood'
import { applySettings } from '@/utils/Monaco'
import { paintPage } from '@/utils/Theme'

const imageUrls = new Map<string, Promise<string>>()

// Asked of brood once for each link, however often the markdown that holds it is rendered.
function fileImageUrl(link: string): Promise<string> {
  const asked = imageUrls.get(link) ?? brood.file.imageUrl(link)
  imageUrls.set(link, asked)
  return asked
}

function OpenNotebook({ openedAs, theme }: { openedAs: string; theme: Theme }) {
  const [text, setText] = useState(openedAs)

  useEffect(() => {
    const listening = brood.file.onChange((change) => setText(change.text))
    return () => void listening.then((stop) => stop())
  }, [])

  function change(next: string) {
    setText(next)
    void brood.file.write(next)
  }

  return <NotebookView text={text} onChange={change} theme={theme} fileImageUrl={fileImageUrl} />
}

const theme = await brood.context()
paintPage(theme)
const root = createRoot(document.getElementById('notebook') as HTMLElement)
try {
  const [file, settings] = await Promise.all([brood.file.read(), brood.settings.read()])
  applySettings(settings)
  root.render(<OpenNotebook openedAs={file.text} theme={theme} />)
} catch (error) {
  root.render(
    <p className="failure" role="alert">
      {(error as Error).message}
    </p>,
  )
}
