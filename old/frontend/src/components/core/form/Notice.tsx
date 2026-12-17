import { IconButton } from '@/components/core/surface/IconButton'
import { cx } from '@/utils/core/Cx'

export function Notice({ message, onDismiss, className }: { message: string | null; onDismiss: () => void; className?: string }) {
  return (
    message && (
      <p className={cx('m-0 flex items-start gap-[0.35rem] text-ink/60', className)} role="status">
        <span className="min-w-0 flex-1">{message}</span>
        <IconButton icon="close" label="Dismiss" onClick={onDismiss} />
      </p>
    )
  )
}
