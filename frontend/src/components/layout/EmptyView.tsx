import { Icon } from '@/components/icon/Icon'

// What the main area shows with no tab open: the logo, large and alone.
export function EmptyView() {
  return (
    <div role="img" aria-label="brood" className="m-auto text-fg select-none">
      <Icon name="brood" size={80} />
    </div>
  )
}
