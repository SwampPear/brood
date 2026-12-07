import type { ReactNode } from 'react'
import { Liter, Outfit } from 'next/font/google'
import { Sidebar } from '@/components/layout/Sidebar'
import { TopBar } from '@/components/layout/TopBar'
import './globals.css'

const liter = Liter({ weight: '400', subsets: ['latin'], variable: '--font-liter' })
const outfit = Outfit({ weight: '500', subsets: ['latin'], variable: '--font-outfit' })

export const metadata = { title: 'brood' }

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en" className={`h-full ${liter.variable} ${outfit.variable}`}>
      <body className="flex h-full gap-2 bg-black p-2 font-sans text-white antialiased">
        <Sidebar />
        <div className="flex min-w-0 flex-1 flex-col gap-2">
          <TopBar />
          {children}
        </div>
      </body>
    </html>
  )
}
