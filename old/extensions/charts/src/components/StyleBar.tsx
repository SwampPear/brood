import type { ReactNode } from 'react'
import type { Arrows, Line, LineKind, Shape, ShapeStyle } from '@/types/Chart'
import { cx } from '@/utils/Cx'
import { Icon } from './Icon'
import { colorOf, DEFAULT_TEXT_SIZE, NO_FILL, OPAL_SLOTS } from './Paint'

export interface StyleChange {
  style?: ShapeStyle
  kind?: LineKind
  arrows?: Arrows
}

interface StyleBarProps {
  shapes: Shape[]
  lines: Line[]
  onChange: (change: StyleChange) => void
}

const TEXT_SIZES = [12, 14, 18, 24]
const LINE_KINDS: { kind: LineKind; name: string }[] = [
  { kind: 'orthogonal', name: 'Orthogonal' },
  { kind: 'straight', name: 'Straight' },
  { kind: 'curved', name: 'Curved' },
]
const ARROWS: { arrows: Arrows; name: string }[] = [
  { arrows: 'none', name: 'None' },
  { arrows: 'end', name: 'End' },
  { arrows: 'both', name: 'Both' },
]

const hueOf = (slot: string) => slot.replace('opal-', '')

// The one value every selected item shares, or undefined when they differ.
function sharedOf<Value>(values: Value[]): Value | undefined {
  return values.every((value) => value === values[0]) ? values[0] : undefined
}

function Tool({ label, pressed, onClick, children }: { label: string; pressed: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <button type="button" className="style-tool" aria-label={label} title={label} aria-pressed={pressed} onClick={onClick}>
      {children}
    </button>
  )
}

function Swatch({ label, color, pressed, onClick }: { label: string; color: string | null; pressed: boolean; onClick: () => void }) {
  return (
    <Tool label={label} pressed={pressed} onClick={onClick}>
      <span className={cx('style-swatch', color === null && 'style-swatch-none')} style={color === null ? undefined : { background: color }} />
    </Tool>
  )
}

// The look of what is selected. Each control changes every selected item at once, as one step.
export function StyleBar({ shapes, lines, onChange }: StyleBarProps) {
  const styles = [...shapes, ...lines].map((item) => item.style)
  const fill = sharedOf(shapes.map((shape) => shape.style.fill))
  const stroke = sharedOf(styles.map((style) => style.stroke))
  const dashed = sharedOf(styles.map((style) => style.dashed ?? false))
  const textSize = sharedOf(styles.map((style) => style.textSize ?? DEFAULT_TEXT_SIZE))
  const lineKind = sharedOf(lines.map((line) => line.kind))
  const arrows = sharedOf(lines.map((line) => line.arrows))

  return (
    <div className="style-bar" role="toolbar" aria-label="Style">
      {shapes.length > 0 && (
        <div className="style-group" role="group" aria-label="Fill">
          <Swatch label="No fill" color={null} pressed={fill === NO_FILL} onClick={() => onChange({ style: { fill: NO_FILL } })} />
          {OPAL_SLOTS.map((slot) => (
            <Swatch
              key={slot}
              label={`Fill ${hueOf(slot)}`}
              color={colorOf(slot)}
              pressed={fill === slot}
              onClick={() => onChange({ style: { fill: slot } })}
            />
          ))}
        </div>
      )}
      <div className="style-group" role="group" aria-label="Line colour">
        {OPAL_SLOTS.map((slot) => (
          <Swatch
            key={slot}
            label={`Line ${hueOf(slot)}`}
            color={colorOf(slot)}
            pressed={stroke === slot}
            onClick={() => onChange({ style: { stroke: slot } })}
          />
        ))}
      </div>
      <div className="style-group" role="group" aria-label="Line pattern">
        <Tool label="Solid" pressed={dashed === false} onClick={() => onChange({ style: { dashed: false } })}>
          <Icon name="line-solid" size={16} />
        </Tool>
        <Tool label="Dashed" pressed={dashed === true} onClick={() => onChange({ style: { dashed: true } })}>
          <Icon name="line-dashed" size={16} />
        </Tool>
      </div>
      <select
        className="style-select"
        aria-label="Text size"
        value={textSize ?? ''}
        onChange={(event) => onChange({ style: { textSize: Number(event.target.value) } })}
      >
        {textSize === undefined && <option value="">Mixed</option>}
        {TEXT_SIZES.map((size) => (
          <option key={size} value={size}>
            {size}
          </option>
        ))}
      </select>
      {lines.length > 0 && (
        <>
          <div className="style-group" role="group" aria-label="Line kind">
            {LINE_KINDS.map(({ kind, name }) => (
              <Tool key={kind} label={name} pressed={lineKind === kind} onClick={() => onChange({ kind })}>
                <Icon name={kind} size={16} />
              </Tool>
            ))}
          </div>
          <div className="style-group" role="group" aria-label="Arrows">
            {ARROWS.map((choice) => (
              <Tool key={choice.arrows} label={choice.name} pressed={arrows === choice.arrows} onClick={() => onChange({ arrows: choice.arrows })}>
                <Icon name={`arrows-${choice.arrows}`} size={16} />
              </Tool>
            ))}
          </div>
        </>
      )}
    </div>
  )
}
