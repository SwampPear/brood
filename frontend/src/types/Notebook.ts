// nbformat 4 (https://nbformat.readthedocs.io/en/latest/format_description.html). Fields brood does not use are kept as read.

export type MultilineText = string | string[]

export type CellType = 'code' | 'markdown' | 'raw'

// By name, each a bundle of base64 data by MIME type.
export type CellAttachments = Record<string, Record<string, MultilineText>>

export interface NotebookCell {
  cell_type: CellType
  id?: string
  metadata: Record<string, unknown>
  source: MultilineText
  outputs?: NotebookOutput[]
  execution_count?: number | null
  attachments?: CellAttachments
  [field: string]: unknown
}

export interface NotebookOutput {
  output_type: 'stream' | 'display_data' | 'execute_result' | 'error'
  name?: string
  text?: MultilineText
  data?: Record<string, MultilineText | unknown>
  ename?: string
  evalue?: string
  traceback?: string[]
  [field: string]: unknown
}

export interface Notebook {
  nbformat: number
  nbformat_minor: number
  metadata: Record<string, unknown>
  cells: NotebookCell[]
  [field: string]: unknown
}
