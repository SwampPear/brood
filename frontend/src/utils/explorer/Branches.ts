import type { Branch } from '@/types/Branch'

function marksOf(branch: Branch): string[] {
  return [branch.detached && 'detached', branch.locked && 'locked', branch.outside && 'outside', branch.prunable && 'missing'].filter(
    (mark): mark is string => Boolean(mark),
  )
}

export const branchLabelOf = (branch: Branch) => [branch.name, ...marksOf(branch)].join(' · ')

export const isWorktree = (branch: Branch) => branch.checkedOut && !branch.primary && !branch.outside
