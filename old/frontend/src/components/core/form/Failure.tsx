import { cx } from '@/utils/core/Cx'

export function Failure({ message, className }: { message: string | null; className?: string }) {
  return (
    message && (
      <p className={cx('m-0 text-danger', className)} role="alert">
        {message}
      </p>
    )
  )
}
