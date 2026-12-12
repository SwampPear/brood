'use client'

import { NamedFileFolder } from '@/components/layout/NamedFileFolder'
import { useAutomations } from '@/hooks/automations/useAutomations'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'

export function AutomationsFolder({ project }: { project: string }) {
  const workspace = useWorkspace()
  const automations = useAutomations(project, workspace.automationsHeard)
  const files = automations.automations.map((one) => ({ name: one.name, inactive: !one.active }))
  return <NamedFileFolder label="Automations" newFileLabel="New Automation" icon="workflow" kind="automation" files={files} />
}
