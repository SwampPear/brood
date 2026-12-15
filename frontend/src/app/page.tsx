import { Container } from '@/components/core/Container'

export default function IndexPage() {
  return (
    <>
      <Container className="w-72 shrink-0 p-inset">
        <span className="font-display text-accent">brood</span>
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
