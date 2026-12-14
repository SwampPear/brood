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

const [theme, file, settings] = await Promise.all([brood.context(), brood.file.read(), brood.settings.read()])
paintPage(theme)
createRoot(document.getElementById('chart') as HTMLElement).render(<OpenChart openedAs={file.text} settings={settings} />)
