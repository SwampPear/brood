'use client'

import * as Dropdown from '@radix-ui/react-dropdown-menu'
import fuzzysort from 'fuzzysort'
import { useEffect, useRef, useState, type CSSProperties, type KeyboardEvent, type MouseEvent, type ReactNode, type RefObject } from 'react'
import { Icon, type IconName } from './Icon'

export interface MenuBadge {
  text: string
  color: string
}

export interface MenuAction {
  id: string
  label: string
  icon?: IconName
  badge?: MenuBadge
  // Present at all makes the section a radio group; true draws the check.
  selected?: boolean
  dot?: { color: string; hollow?: boolean; label: string }
  danger?: boolean
  disabled?: boolean
  onSelect: () => void
  // Reached by right click or double click. A row that has one holds its select for the double-click window.
  onSecondClick?: () => void
}

export interface MenuBranch {
  id: string
  label: string
  icon?: IconName
  sub: MenuSection[]
}

export type MenuEntry = MenuAction | MenuBranch

export interface MenuSection {
  heading?: string
  search?: string
  actions: MenuEntry[]
}

const SURFACE =
  'z-50 min-w-48 max-w-80 origin-(--radix-dropdown-menu-content-transform-origin) rounded-sm border border-white/10 bg-neutral-900/90 p-1 text-white shadow-lg shadow-black/50 backdrop-blur-lg outline-none data-[state=open]:animate-menu-in'

const ITEM =
  'flex cursor-default select-none items-center gap-2 rounded-sm px-[0.45rem] py-[0.35rem] text-xs/[1.3] text-white/80 outline-none data-highlighted:bg-white/10 data-highlighted:text-white data-[state=open]:bg-white/10 data-[state=open]:text-white data-disabled:pointer-events-none data-disabled:text-white/30 data-danger:text-danger data-danger:data-highlighted:bg-danger/15 data-danger:data-highlighted:text-danger'

const ROW_ICON = 'shrink-0 text-white/30 in-data-highlighted:text-white/45 in-data-danger:text-current'

export function Badge({ badge }: { badge: MenuBadge }) {
  return (
    <span
      className="grid size-[1.05rem] shrink-0 place-items-center rounded-sm font-sans text-[0.58rem]/none font-bold text-neutral-900"
      style={{ background: badge.color }}
      aria-hidden
    >
      {badge.text}
    </span>
  )
}

function BranchRow({ branch }: { branch: MenuBranch }) {
  return (
    <>
      {branch.icon && <Icon name={branch.icon} size={14} className={ROW_ICON} />}
      <span className="min-w-0 truncate">{branch.label}</span>
      <span className="ml-auto flex shrink-0 pl-2" aria-hidden>
        <Icon name="caret-right" size={11} />
      </span>
    </>
  )
}

function MenuRow({ action }: { action: MenuAction }) {
  return (
    <>
      {action.badge ? <Badge badge={action.badge} /> : action.icon && <Icon name={action.icon} size={14} className={ROW_ICON} />}
      {action.dot && (
        <span
          className="box-border size-[7px] shrink-0 rounded-full bg-(--dot) data-hollow:border-[1.5px] data-hollow:border-(--dot) data-hollow:bg-transparent"
          data-hollow={action.dot.hollow || undefined}
          style={{ '--dot': action.dot.color } as CSSProperties}
          role="img"
          aria-label={action.dot.label}
        />
      )}
      <span className="min-w-0 truncate">{action.label}</span>
      {action.selected !== undefined && (
        <Dropdown.ItemIndicator className="ml-auto flex shrink-0 pl-2">
          <Icon name="check" size={14} className="text-violet-400" />
        </Dropdown.ItemIndicator>
      )}
    </>
  )
}

function useTimeout() {
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const stop = () => {
    if (timer.current) clearTimeout(timer.current)
    timer.current = null
  }
  const start = (run: () => void, delayMs: number) => {
    stop()
    timer.current = setTimeout(run, delayMs)
  }
  useEffect(() => stop, [])
  return { start, stop }
}

const DOUBLE_CLICK_MS = 200

function useTwoGestures(action: MenuAction) {
  const waiting = useTimeout()

  if (!action.onSecondClick) return { onSelect: action.onSelect }
  return {
    onSelect: (event: Event) => event.preventDefault(),
    onClick: (event: MouseEvent) => {
      waiting.stop()
      if (event.detail > 1) action.onSecondClick?.()
      else waiting.start(action.onSelect, DOUBLE_CLICK_MS)
    },
    // A right click is not a pick, so the waiting select is dropped, and the browser's own menu is refused so ours is not buried under it.
    onContextMenu: (event: MouseEvent) => {
      event.preventDefault()
      waiting.stop()
      action.onSecondClick?.()
    },
  }
}

function Item({ action, radio }: { action: MenuAction; radio: boolean }) {
  const shared = {
    className: ITEM,
    disabled: action.disabled,
    'data-danger': action.danger || undefined,
    ...useTwoGestures(action),
  }
  return radio ? (
    <Dropdown.RadioItem value={action.id} {...shared}>
      <MenuRow action={action} />
    </Dropdown.RadioItem>
  ) : (
    <Dropdown.Item {...shared}>
      <MenuRow action={action} />
    </Dropdown.Item>
  )
}

function matching(actions: MenuEntry[], query: string) {
  return fuzzysort.go(query, actions, { key: 'label', all: true }).map((found) => found.obj)
}

function Section({ section, field }: { section: MenuSection; field: RefObject<HTMLInputElement | null> }) {
  const [query, setQuery] = useState('')
  const list = useRef<HTMLDivElement>(null)

  const searching = section.search !== undefined
  const actions = searching ? matching(section.actions, query) : section.actions
  const single = section.actions.some((entry) => !('sub' in entry) && entry.selected !== undefined)
  const chosen = section.actions.find((entry) => !('sub' in entry) && entry.selected)?.id
  const rows = actions.map((entry) =>
    'sub' in entry ? <Branch key={entry.id} branch={entry} field={field} /> : <Item key={entry.id} action={entry} radio={single} />,
  )
  const body = single ? <Dropdown.RadioGroup value={chosen}>{rows}</Dropdown.RadioGroup> : rows

  const top = () => list.current?.querySelector<HTMLElement>('[role^="menuitem"]')

  // The surface reads printable keys as type-ahead over the rows and would take focus off the field, so they stop here.
  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key === 'Enter' || event.key === 'ArrowDown') {
      event.preventDefault()
      if (event.key === 'Enter') top()?.click()
      else top()?.focus()
    } else if (event.key.length === 1) event.stopPropagation()
  }

  return (
    <div className="[&+&]:mt-[0.35rem]">
      {section.heading && (
        <Dropdown.Label className="px-[0.45rem] pt-[0.3rem] pb-[0.35rem] text-[0.56rem] font-semibold tracking-[0.08em] text-white/30">
          {section.heading}
        </Dropdown.Label>
      )}
      {searching && (
        <input
          ref={field}
          className="mb-1 w-full rounded-sm border border-white/10 bg-transparent px-[0.45rem] py-1 text-[0.72rem] outline-none"
          value={query}
          placeholder={section.search}
          onChange={(event) => setQuery(event.target.value)}
          onKeyDown={onKeyDown}
        />
      )}
      {searching ? (
        <div className="max-h-56 overflow-y-auto overscroll-contain" ref={list}>
          {rows.length ? body : <p className="m-0 px-[0.45rem] py-[0.35rem] text-xs text-white/30">nothing by that name</p>}
        </div>
      ) : (
        body
      )}
    </div>
  )
}

function Branch({ branch, field }: { branch: MenuBranch; field: RefObject<HTMLInputElement | null> }) {
  return (
    <Dropdown.Sub>
      <Dropdown.SubTrigger className={ITEM}>
        <BranchRow branch={branch} />
      </Dropdown.SubTrigger>
      <Dropdown.Portal>
        <Dropdown.SubContent className={SURFACE} sideOffset={4} collisionPadding={8} loop>
          {branch.sub.map((section, index) => (
            <Section key={section.heading ?? index} section={section} field={field} />
          ))}
        </Dropdown.SubContent>
      </Dropdown.Portal>
    </Dropdown.Sub>
  )
}

// Long enough to cross the gap between a trigger and the surface under it, short enough that an abandoned menu does not linger.
const HOVER_GRACE_MS = 140

function useHoverOpen(enabled: boolean, tell: (open: boolean) => void) {
  const leaving = useTimeout()

  if (!enabled) return {}
  return {
    onPointerEnter: () => {
      leaving.stop()
      tell(true)
    },
    onPointerLeave: () => leaving.start(() => tell(false), HOVER_GRACE_MS),
  }
}

interface MenuProps {
  label: string
  sections: MenuSection[]
  align?: 'start' | 'end'
  anchorClass?: string
  // Needed where the trigger is an icon with no text of its own.
  anchorLabel?: string
  hover?: boolean
  open?: boolean
  onOpenChange?: (open: boolean) => void
  children: ReactNode
}

export function Menu({ label, sections, align = 'start', anchorClass, anchorLabel, hover = false, open, onOpenChange, children }: MenuProps) {
  const field = useRef<HTMLInputElement>(null)
  const anchor = useRef<HTMLButtonElement>(null)
  const searching = sections.some((section) => section.search !== undefined)
  const [hovered, setHovered] = useState(false)
  const tell = (next: boolean) => {
    if (hover) setHovered(next)
    onOpenChange?.(next)
  }
  const pointer = useHoverOpen(hover, tell)

  return (
    <Dropdown.Root open={open ?? (hover ? hovered : undefined)} onOpenChange={tell} modal={hover ? false : undefined}>
      {/* A hover menu is already open when its trigger is pressed, so the primitive's own toggle is refused here and the press-outside is refused on the surface below. It is refused on the Trigger rather than the button, because the primitive drops its handler when the one it was given called preventDefault. */}
      <Dropdown.Trigger asChild onPointerDown={hover ? (event) => event.preventDefault() : undefined}>
        <button ref={anchor} type="button" className={anchorClass} aria-label={anchorLabel} {...pointer}>
          {children}
        </button>
      </Dropdown.Trigger>

      <Dropdown.Portal>
        <Dropdown.Content
          {...pointer}
          onInteractOutside={
            hover
              ? (event) => {
                  const at = event.detail.originalEvent.target
                  if (at instanceof Node && anchor.current?.contains(at)) event.preventDefault()
                }
              : undefined
          }
          className={SURFACE}
          // The primitive names the surface after its trigger, which for a select is the current choice rather than what is on offer.
          aria-labelledby={undefined}
          aria-label={label}
          align={align}
          sideOffset={4}
          collisionPadding={8}
          onFocus={(event) => {
            if (searching && event.target === event.currentTarget) field.current?.focus()
          }}
          loop
        >
          {sections.map((section, index) => (
            <Section key={section.heading ?? index} section={section} field={field} />
          ))}
        </Dropdown.Content>
      </Dropdown.Portal>
    </Dropdown.Root>
  )
}
