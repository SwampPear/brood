import { basename, joinPath, parentOf } from '@/utils/core/Path'

// Where a file goes when dropped in a folder, or null when it is there already.
export const movedPathOf = (path: string, folder: string): string | null => (parentOf(path) === folder ? null : joinPath(folder, basename(path)))
