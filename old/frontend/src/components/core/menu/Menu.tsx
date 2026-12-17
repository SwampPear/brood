'use client'

import * as Dropdown from '@radix-ui/react-dropdown-menu'
import { useRef, useState, type ReactNode } from 'react'
import { Avatar } from '@/components/core/icon/Avatar'
import { Icon, type IconName } from '@/components/core/icon/Icon'
import { FLOATING, PANEL } from '@/components/core/surface/Panel'
import { useHoverOpen } from '@/hooks/core/useHoverOpen'
import { useTwoGestures } from '@/hooks/core/useTwoGestures'
import { cx } from '@/utils/core/Cx'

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
  sections: MenuSection[]
}

export type MenuEntry = MenuAction | MenuBranch

export interface MenuSection<Entry extends MenuEntry = MenuEntry> {
  heading?: string
  actions: Entry[]
}

const isBranch = (entry: MenuEntry): entry is MenuBranch => 'sections' in entry

export const SURFACE = cx(
  PANEL,
  FLOATING,
  'z-50 flex min-w-40 max-w-80 origin-[var(--radix-dropdown-menu-content-transform-origin,var(--radix-context-menu-content-transform-origin))] flex-col gap-px p-inset text-xs text-ink outline-none data-[state=open]:animate-menu-in',
)

const SECTION = 'flex flex-col gap-px'

const HEADING = 'px-[0.35rem] pt-[0.25rem] pb-[0.1rem] text-[0.6rem] font-semibold tracking-[0.08em] text-ink/30'

const ITEM =
  'flex cursor-default select-none items-center gap-[0.35rem] rounded-sm px-[0.35rem] py-[0.2rem] font-medium text-ink/78 outline-none data-highlighted:bg-ink/6 data-highlighted:text-ink data-disabled:pointer-events-none data-disabled:text-ink/30 data-danger:text-danger data-danger:data-highlighted:bg-danger/12 data-danger:data-highlighted:text-danger'

function MenuRow({ action }: { action: Pick<MenuAction, 'label' | 'icon' | 'badge'> }) {
  return (
    <>
      {action.badge ? (
        <Avatar initials={action.badge.text} color={action.badge.color} size={14} />
      ) : (
        action.icon && <Icon name={action.icon} size={12} className="shrink-0" />
      )}
      <span className="min-w-0 truncate">{action.label}</span>
    </>
  )
}

// The pieces a dropdown and a context menu both build their rows from, so one renderer draws either.
type MenuParts = Pick<
  typeof Dropdown,
  'Item' | 'RadioItem' | 'RadioGroup' | 'ItemIndicator' | 'Label' | 'Sub' | 'SubTrigger' | 'SubContent' | 'Portal'
>

function Item({ parts, action, radio }: { parts: MenuParts; action: MenuAction; radio: boolean }) {
  const shared = {
    className: ITEM,
    disabled: action.disabled,
    'data-danger': action.danger || undefined,
    ...useTwoGestures(action),
  }
  return radio ? (
    <parts.RadioItem value={action.id} {...shared}>
      <MenuRow action={action} />
      <parts.ItemIndicator className="ml-auto flex shrink-0 pl-2">
        <Icon name="check" size={14} className="text-accent" />
      </parts.ItemIndicator>
    </parts.RadioItem>
  ) : (
    <parts.Item {...shared}>
      <MenuRow action={action} />
    </parts.Item>
  )
}

function Branch({ parts, branch }: { parts: MenuParts; branch: MenuBranch }) {
  return (
    <parts.Sub>
      <parts.SubTrigger className={cx(ITEM, 'data-[state=open]:bg-ink/6 data-[state=open]:text-ink')}>
        <MenuRow action={branch} />
        <Icon name="chevron-right" size={12} className="ml-auto shrink-0 pl-1 text-ink/40" />
      </parts.SubTrigger>
      <parts.Portal>
        <parts.SubContent className={SURFACE} sideOffset={4} alignOffset={-2} collisionPadding={8} loop>
          <MenuSections parts={parts} sections={branch.sections} />
        </parts.SubContent>
      </parts.Portal>
    </parts.Sub>
  )
}

export function MenuSections({ parts, sections }: { parts: MenuParts; sections: MenuSection[] }) {
  return sections.map((section, index) => <Section key={section.heading ?? index} parts={parts} section={section} />)
}

function Section({ parts, section }: { parts: MenuParts; section: MenuSection }) {
  const actions = section.actions.filter((entry): entry is MenuAction => !isBranch(entry))
  const radio = actions.some((action) => action.selected !== undefined)
  const chosen = actions.find((action) => action.selected)?.id
  const rows = section.actions.map((entry) =>
    isBranch(entry) ? <Branch key={entry.id} parts={parts} branch={entry} /> : <Item key={entry.id} parts={parts} action={entry} radio={radio} />,
  )

  return (
    <div className={SECTION}>
      {section.heading && <parts.Label className={HEADING}>{section.heading}</parts.Label>}
      {radio ? <parts.RadioGroup value={chosen}>{rows}</parts.RadioGroup> : rows}
    </div>
  )
}

interface MenuProps {
  label: string
  sections: MenuSection[]
  // Which edge of the trigger the menu lines up with.
  align?: 'start' | 'end'
  anchorClass?: string
  // Needed where the trigger is an icon with no text of its own.
  anchorLabel?: string
  // Opens as the pointer arrives, for a control that does nothing but open this menu.
  hover?: boolean
  onOpenChange?: (open: boolean) => void
  children: ReactNode
}

export function Menu({ label, sections, align = 'start', anchorClass, anchorLabel, hover = false, onOpenChange, children }: MenuProps) {
  const anchor = useRef<HTMLButtonElement>(null)
  const [hovered, setHovered] = useState(false)
  const tell = (next: boolean) => {
    if (hover) setHovered(next)
    onOpenChange?.(next)
  }
  const pointer = useHoverOpen(hover, tell)

  return (
    // A hover menu cannot make the window inert behind it: leaving is how it closes.
    <Dropdown.Root open={hover ? hovered : undefined} onOpenChange={tell} modal={hover ? false : undefined}>
      {/* A hover menu is already open when its trigger is pressed, and the primitive would toggle it shut; refusing the press on the trigger, not the button, makes the primitive skip its own handler. */}
      <Dropdown.Trigger asChild onPointerDown={hover ? (event) => event.preventDefault() : undefined}>
        <button ref={anchor} type="button" className={anchorClass} aria-label={anchorLabel} {...pointer}>
          {children}
        </button>
      </Dropdown.Trigger>

      <Dropdown.Portal>
        <Dropdown.Content
          {...pointer}
          // The trigger is outside the surface, so a press on it would read as a click away.
          onInteractOutside={
            hover
              ? (event) => {
                  const target = event.detail.originalEvent.target
                  if (target instanceof Node && anchor.current?.contains(target)) event.preventDefault()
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
          loop
        >
          <MenuSections parts={Dropdown} sections={sections} />
        </Dropdown.Content>
      </Dropdown.Portal>
    </Dropdown.Root>
  )
}
