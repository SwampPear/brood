'use client'

import { useRouter } from 'next/navigation'
import { useState } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { Failure } from '@/components/core/form/Failure'
import { Notice } from '@/components/core/form/Notice'
import { repoSectionId } from '@/components/settings/RepoPanel'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useTerminals } from '@/hooks/terminal/useTerminals'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { AGENTS_FOLDER } from '@/types/Agent'
import { AUTOMATIONS_FOLDER } from '@/types/Automation'
import { PROJECT_ROOT, type DocRef } from '@/types/Doc'
import type { TreeRoot } from '@/types/Tree'
import { repoOf } from '@/utils/doc/Roots'
import { panelKindsOf, panelSessionsOf } from '@/utils/terminal/PanelShells'
import { basename } from '@/utils/core/Path'
import { rootStatuses } from '@/utils/terminal/TerminalStates'
import { CreateRepoDialog } from './CreateRepoDialog'
import { Explorer, type TreeCommand } from './Explorer'

const FOLDERS_SHOWN_APART = [AGENTS_FOLDER, AUTOMATIONS_FOLDER]

// The project's agents and automations have folders of their own above the tree.
const withoutAgents = (tree: TreeRoot): TreeRoot =>
  tree.root === PROJECT_ROOT ? { ...tree, entries: tree.entries.filter((entry) => !FOLDERS_SHOWN_APART.includes(entry.path)) } : tree

export function WorkspaceTree() {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const terminals = useTerminals()
  const panelSessions =
    workspace.scope === null
      ? []
      : panelSessionsOf(terminals.panelShells, workspace.scope, panelKindsOf(workspace.terminalAgents.map((terminalAgent) => terminalAgent.id)))
  const shownTab = tabs.tabs.find((tab) => tab.id === tabs.activeId)
  const shownDoc = shownTab?.kind === 'doc' ? shownTab : null
  const router = useRouter()
  const [pendingDelete, setPendingDelete] = useState<DocRef | null>(null)
  const [creatingRepo, setCreatingRepo] = useState(false)

  function onCommand(command: TreeCommand, ref: DocRef) {
    if (command === 'rename') workspace.startRename(ref)
    else if (command === 'delete-worktree') workspace.deleteWorktree(ref.root)
    else if (command === 'repo-settings') router.push(`/settings?section=${repoSectionId(repoOf(ref.root))}`)
    else setPendingDelete(ref)
  }

  return (
    <>
      <Explorer
        key={workspace.active?.name}
        roots={workspace.roots.map(withoutAgents)}
        current={shownDoc}
        onOpen={tabs.openDoc}
        onSelectRoot={tabs.selectRoot}
        chosenRoot={tabs.chosen}
        onCreate={workspace.create}
        onCommand={onCommand}
        onCreateRepo={() => setCreatingRepo(true)}
        rootStatuses={rootStatuses(tabs.tabs, workspace.terminalStates, panelSessions)}
        onMove={workspace.move}
        isTaken={workspace.isTaken}
        pendingRename={workspace.renaming}
        onRename={workspace.rename}
      />
      <Failure message={workspace.failure} className="px-[0.4rem] text-xs" />
      <Notice message={workspace.notice} onDismiss={workspace.dismissNotice} className="px-[0.4rem] text-xs" />
      {creatingRepo && <CreateRepoDialog onSubmit={workspace.createRepo} onClose={() => setCreatingRepo(false)} />}
      {pendingDelete && (
        <Confirm
          title={`Delete ${basename(pendingDelete.path)}?`}
          description={`${pendingDelete.path} is removed.`}
          confirmLabel="Delete"
          onConfirm={() => workspace.remove(pendingDelete)}
          onClose={() => setPendingDelete(null)}
        >
          This deletes it from disk, and it cannot be brought back.
        </Confirm>
      )}
    </>
  )
}
