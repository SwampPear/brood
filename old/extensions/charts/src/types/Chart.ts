// The .chart format, version 1. Shapes are listed back to front. Styles name theme slots, never hex values, so a chart follows light and dark.

export type ShapeKind = 'process' | 'terminator' | 'decision' | 'data' | 'database' | 'document' | 'text' | 'note'
export type Side = 'top' | 'right' | 'bottom' | 'left'
export type LineKind = 'orthogonal' | 'straight' | 'curved'
export type Arrows = 'none' | 'end' | 'both'

export interface ShapeStyle {
  fill?: string
  stroke?: string
  dashed?: boolean
  textSize?: number
}

export interface Shape {
  id: string
  kind: ShapeKind
  x: number
  y: number
  width: number
  height: number
  text: string
  style: ShapeStyle
}

export interface LineEnd {
  shape: string
  side: Side
}

export interface Line {
  id: string
  from: LineEnd
  to: LineEnd
  kind: LineKind
  arrows: Arrows
  text: string
  style: ShapeStyle
}

export interface Chart {
  version: 1
  shapes: Shape[]
  lines: Line[]
}
