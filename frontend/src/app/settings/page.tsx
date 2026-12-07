import { SettingsView } from '@/components/settings/SettingsView'

export default async function SettingsPage({ searchParams }: { searchParams: Promise<{ section?: string }> }) {
  const { section } = await searchParams
  return <SettingsView section={section ?? null} />
}
