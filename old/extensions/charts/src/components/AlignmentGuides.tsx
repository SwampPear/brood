import { useViewport } from '@xyflow/react'
import type { Guide } from '@/utils/Guides'

// The lines a dragged shape meets on the other shapes' edges and centres, drawn across the whole view.
export function AlignmentGuides({ guides }: { guides: Guide[] }) {
  const { x, y, zoom } = useViewport()
  if (guides.length === 0) return null
  return (
    <svg className="alignment-guides" aria-hidden="true">
      {guides.map((guide) =>
        guide.axis === 'x' ? (
          <line key={`x ${guide.at}`} x1={guide.at * zoom + x} x2={guide.at * zoom + x} y1="0" y2="100%" />
        ) : (
          <line key={`y ${guide.at}`} y1={guide.at * zoom + y} y2={guide.at * zoom + y} x1="0" x2="100%" />
        ),
      )}
    </svg>
  )
}
