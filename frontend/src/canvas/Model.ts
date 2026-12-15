export const GRID = 16 // What boxes snap to, and an arrow key moves one by.

export type Side = 'top' | 'right' | 'bottom' | 'left'

export interface Point {
  x: number
  y: number
}

export interface Box extends Point {
  width: number
  height: number
}

export interface CanvasBox extends Box {
  id: string
}

// Where a box was dragged to, or the size it was pulled to.
export interface Move extends Partial<Box> {
  id: string
}

export interface LinkEnd {
  id: string
  side: Side
}

export interface Insertion {
  kind: string // Which of the menu's.
  at: Point // Where it was dropped, or the middle of the view when it was picked.
  dropped: boolean
  selected: string | null // The one box selected as it was added.
}

// A document after a change, with the boxes and links the change leaves selected.
export interface Edited<Document> {
  document: Document
  selected: string[]
}

// What a canvas asks of the document it draws. Each change answers a new document, and one that cannot be made throws its reason, which the canvas shows.
export interface CanvasModel<Document, Copied> {
  boxesOf: (document: Document) => CanvasBox[]
  linkIdsOf: (document: Document) => string[]
  withMoves: (document: Document, moves: Move[]) => Document
  withInserted: (document: Document, insertion: Insertion) => Edited<Document>
  withLink: (document: Document, from: LinkEnd, to: LinkEnd) => Edited<Document>
  withText: (document: Document, id: string, text: string) => Edited<Document>
  without: (document: Document, ids: string[]) => Document
  copyOf: (document: Document, ids: string[]) => Copied
  withPasted: (document: Document, copied: Copied, offset: number) => Edited<Document>
}
