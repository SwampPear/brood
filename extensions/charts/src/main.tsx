import './chart.css'
import { useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { ChartView } from '@/components/ChartView'
import { brood } from '@/utils/Brood'
import type { ChartSettings } from '@/types/Settings'
import { paintPage } from '@/utils/Theme'

function OpenChart({ openedAs, settings }: { openedAs: string; settings: ChartSettings }) {
  const [text, setText] = useState(openedAs)

  useEffect(() => {
    const listening = brood.file.onChange((change) => setText(change.text))
    return () => void listening.then((stop) => stop())
  }, [])

  function change(next: string) {
    setText(next)
    void brood.file.write(next)
  }

  return <ChartView text={text} onChange={change} settings={settings} />
}

paintPage(await brood.context())
const root = createRoot(document.getElementById('chart') as HTMLElement)
try {
  const [file, settings] = await Promise.all([brood.file.read(), brood.settings.read()])
  root.render(<OpenChart openedAs={file.text} settings={settings} />)
} catch (error) {
  root.render(
    <p className="failure" role="alert">
      {(error as Error).message}
    </p>,
  )
}
