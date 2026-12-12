'use client'

import { useState } from 'react'
import { NumberField } from '@/components/core/form/NumberField'
import { Select } from '@/components/core/menu/Select'
import { everyOf, largestUnitOf, minutesIn, minutesOfEvery, SCHEDULE_UNITS, type ScheduleUnit } from '@/utils/automations/Schedule'

interface ScheduleFieldProps {
  label: string
  every: unknown
  onChange: (every: string) => void
}

const UNIT_OPTIONS = SCHEDULE_UNITS.map(({ unit, label }) => ({ value: unit, label }))

export function ScheduleField({ label, every, onChange }: ScheduleFieldProps) {
  const minutes = minutesOfEvery(every) ?? 0
  const [chosenUnit, setChosenUnit] = useState<ScheduleUnit>(() => largestUnitOf(minutes))
  const unit = minutes % minutesIn(chosenUnit) === 0 ? chosenUnit : largestUnitOf(minutes)
  const count = minutes / minutesIn(unit)

  return (
    <>
      <NumberField
        label={label}
        value={count > 0 ? String(count) : ''}
        onChange={(value) => onChange(everyOf(Math.max(0, Math.round(Number(value)) || 0), unit))}
        min={1}
        max={999}
        invalid={count < 1}
      />
      <Select
        label={`${label} unit`}
        value={unit}
        options={UNIT_OPTIONS}
        onChange={(next) => {
          setChosenUnit(next as ScheduleUnit)
          onChange(everyOf(Math.max(1, count), next as ScheduleUnit))
        }}
        compact
      />
    </>
  )
}
