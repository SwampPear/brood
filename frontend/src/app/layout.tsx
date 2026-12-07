import type { ReactNode } from 'react'
import { Outfit } from 'next/font/google'
import { TabsProvider } from '@/components/tabs/TabsProvider'
import { TerminalsProvider } from '@/components/terminal/TerminalsProvider'
import { ProfileGate } from '@/components/workspace/ProfileGate'
import { WorkspaceProvider } from '@/components/workspace/WorkspaceProvider'
import './globals.css'

const outfit = Outfit({ weight: '500', subsets: ['latin'], variable: '--font-outfit' })

export const metadata = { title: 'brood' }

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en" className={`h-full scheme-light ${outfit.variable}`}>
      <body className="h-full bg-ground font-sans text-ink antialiased">
        <WorkspaceProvider>
          {/* Radix rewrites the body's padding while a menu or dialog locks scrolling, so the layout lives one level in. */}
          <div className="flex h-full gap-gutter p-gutter">
            <ProfileGate>
              {/* Above every route, so the tabs follow a project renamed or deleted from the settings page. */}
              <TabsProvider>
                <TerminalsProvider>{children}</TerminalsProvider>
              </TabsProvider>
            </ProfileGate>
          </div>
        </WorkspaceProvider>
      </body>
    </html>
  )
}
