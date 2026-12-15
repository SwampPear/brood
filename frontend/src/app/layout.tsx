import type { ReactNode } from 'react'
import './globals.css'

export const metadata = { title: 'brood', icons: { icon: '/icon.png' } }

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en" className="h-full">
      <body className="h-full antialiased">{children}</body>
    </html>
  )
}
