'use client'

import { useProfiles } from '@/hooks/profile/useProfiles'
import { ExtensionsPanel } from './ExtensionsPanel'
import { ModelsPanel } from './ModelsPanel'
import { ProfileForm } from './ProfileForm'
import { NoSettings, SettingsPage } from './SettingsPage'
import { TerminalAgentsPanel } from './TerminalAgentsPanel'

// The open profile's settings: how it looks and how its agents are opened. The models and extensions beside them are the same in every profile.
export function ProfileSettings() {
  const { profile } = useProfiles()
  if (!profile) return <NoSettings>No profile is open.</NoSettings>

  // The profile's form is keyed by it, so a draft made for one is not carried to the next.
  return (
    <SettingsPage
      label="Profile Settings"
      groups={[
        {
          label: 'General',
          sections: [{ id: 'profile', label: 'Profile', icon: 'user', panel: <ProfileForm key={profile.name} profile={profile} /> }],
        },
        {
          label: 'Workflow',
          sections: [
            {
              id: 'terminal-agents',
              label: 'Terminal Agents',
              icon: 'bot',
              panel: <TerminalAgentsPanel profile={profile} />,
            },
            { id: 'models', label: 'Models', icon: 'chip', panel: <ModelsPanel /> },
          ],
        },
        {
          label: 'Extensions',
          sections: [{ id: 'extensions', label: 'Extensions', icon: 'puzzle', panel: <ExtensionsPanel /> }],
        },
      ]}
    />
  )
}
