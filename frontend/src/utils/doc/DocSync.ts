import { messageOf } from '@/utils/core/Errors'

const SAVE_DELAY_MS = 500

export interface DocSyncOptions {
  read: () => Promise<string>
  write: (text: string, keepalive: boolean) => Promise<void>
  onText: (text: string) => void
  onFailure: (message: string | null) => void
  delayMs?: number
}

// One document's text kept with the file: typing is written a moment after it stops, one write at a time so an older text never lands after a newer one, and the file is re-read on `follow` so a write from an agent or a shell appears. Typing not yet on disk always wins over what is there.
export class DocSync {
  private unsaved: string | null = null
  private writing: Promise<void> | null = null
  private reading = false
  private edits = 0
  private timer: ReturnType<typeof setTimeout> | null = null
  private ended = false

  constructor(private options: DocSyncOptions) {}

  change(text: string) {
    this.edits += 1
    this.unsaved = text
    if (this.timer) clearTimeout(this.timer)
    this.timer = setTimeout(() => this.save(), this.options.delayMs ?? SAVE_DELAY_MS)
  }

  // Writes what waits at once; with `keepalive` a write that outlives the page is allowed to be in flight.
  save(keepalive = false) {
    if (this.timer) clearTimeout(this.timer)
    this.timer = null
    if (this.unsaved === null || (this.writing && !keepalive)) return
    const text = this.unsaved
    this.unsaved = null
    this.writing = this.options.write(text, keepalive).then(
      () => {
        this.writing = null
        if (this.unsaved !== null) return this.save()
        if (!this.ended) this.options.onFailure(null)
      },
      (error) => {
        this.writing = null
        this.unsaved ??= text
        if (!this.ended) this.options.onFailure(messageOf(error))
      },
    )
  }

  // Writes what waits and is done once it is on disk, for work that needs the file as it is shown.
  async flush() {
    this.save()
    while (this.writing) await this.writing
    if (this.unsaved !== null) throw new Error('The latest changes could not be saved.')
  }

  // Re-reads the file unless a write or a read is under way. Text waiting to be written is written again instead (a refused write is retried here), never read over.
  follow() {
    if (this.ended || this.writing || this.reading) return
    if (this.unsaved !== null) {
      if (this.timer === null) this.save()
      return
    }
    const editsBefore = this.edits
    this.reading = true
    this.options.read().then(
      (text) => {
        this.reading = false
        if (this.ended || this.edits !== editsBefore || this.unsaved !== null || this.writing) return
        this.options.onText(text)
        this.options.onFailure(null)
      },
      (error) => {
        this.reading = false
        if (!this.ended) this.options.onFailure(messageOf(error))
      },
    )
  }

  // Writes what waits, then goes quiet.
  end(keepalive = false) {
    this.save(keepalive)
    this.ended = true
  }
}
