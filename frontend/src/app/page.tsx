import { Container } from '@/components/core/Container'
import { Icon } from '@/components/core/Icon'

export default function IndexPage() {
  return (
    <>
      <Container className="w-72 shrink-0 p-inset">
        <span className="flex items-center gap-inset font-display text-accent">
          <Icon name="brood" />
          brood
        </span>
      </Container>
      <div className="flex min-w-0 flex-1 flex-col gap-gutter">
        <Container bg={false} className="h-8 shrink-0 px-inset">
          tabs
        </Container>
        <Container className="flex-1 p-inset">main</Container>
      </div>
    </>
  )
}
