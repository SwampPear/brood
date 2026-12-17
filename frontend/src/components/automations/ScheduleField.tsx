'use client'

import { useState } from 'react'
import { Select } from '@/components/form/Select'
import { everyOf, largestUnitOf, minutesIn, minutesOfEvery, SCHEDULE_UNITS, type ScheduleUnit } from '@/utils/automations/Schedule'
import { CARD_INPUT } from './RepoField'

const UNITS = SCHEDULE_UNITS.map(({ unit, label }) => ({ value: unit, label }))

// How often a schedule starts its automation, as a count of a unit. A duration written by hand that is no whole count of minutes shows as no count until one is typed.
export function ScheduleField({ every, onChange }: { every: string; onChange: (every: string) => void }) {
  const minutes = minutesOfEvery(every) ?? 0
  const [chosenUnit, setChosenUnit] = useState<ScheduleUnit>(() => largestUnitOf(minutes))
  const unit = minutes % minutesIn(chosenUnit) === 0 ? chosenUnit : largestUnitOf(minutes)
  const count = minutes / minutesIn(unit)

  function typed(value: string) {
    const next = Math.round(Number(value))
    if (next >= 1) onChange(everyOf(next, unit))
  }

  return (
    <>
      <span className="text-fg-faint">Every</span>
      <input
        type="number"
        min={1}
        className={`${CARD_INPUT} w-12`}
        aria-label="Every"
        defaultValue={count > 0 ? count : ''}
        key={count}
        onBlur={(event) => typed(event.target.value)}
        onKeyDown={(event) => event.key === 'Enter' && event.currentTarget.blur()}
      />
      <Select
        label="Unit"
        value={unit}
        options={UNITS}
        onChange={(next) => {
          setChosenUnit(next as ScheduleUnit)
          onChange(everyOf(Math.max(1, count), next as ScheduleUnit))
        }}
      />
    </>
  )
}
