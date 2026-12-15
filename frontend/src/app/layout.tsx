import type { ReactNode } from 'react'
import { Outfit } from 'next/font/google'
import './globals.css'

const outfit = Outfit({ weight: '500', subsets: ['latin'], variable: '--font-outfit' })

export const metadata = { title: 'brood', icons: { icon: '/icon.png' } }

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en" className={`h-full scheme-dark ${outfit.variable}`}>
      <body className="h-full bg-surface font-sans text-fg antialiased">
        <div className="flex h-full gap-gutter p-gutter">{children}</div>
      </body>
    </html>
  )
}
