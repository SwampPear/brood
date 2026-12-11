import Link from 'next/link'
import { Icon } from '@/components/core/icon/Icon'
import { ICON_BUTTON } from '@/components/core/surface/IconButton'
import { cx } from '@/utils/core/Cx'

export function BackButton() {
  return (
    <Link href="/" aria-label="Back" title="Back" className={cx(ICON_BUTTON, 'ml-0! size-row')}>
      <Icon name="chevron-left" size={14} />
    </Link>
  )
}
