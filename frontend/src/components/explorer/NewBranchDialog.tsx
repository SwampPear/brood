import { TextPrompt } from '@/components/dialog/TextPrompt'

interface NewBranchDialogProps {
  onSubmit: (name: string) => Promise<unknown>
  onClose: () => void
}

export function NewBranchDialog({ onSubmit, onClose }: NewBranchDialogProps) {
  return <TextPrompt title="New Branch" confirmLabel="Create Branch" placeholder="feature/login" onSubmit={onSubmit} onClose={onClose} />
}
