export type ScheduleUnit = 'minute' | 'hour' | 'day'

export const SCHEDULE_UNITS: { unit: ScheduleUnit; label: string; minutes: number }[] = [
  { unit: 'minute', label: 'Minute', minutes: 1 },
  { unit: 'hour', label: 'Hour', minutes: 60 },
  { unit: 'day', label: 'Day', minutes: 1440 },
]

const MINUTES_PER: Record<string, number> = { h: 60, m: 1, s: 1 / 60 }

export const minutesIn = (unit: ScheduleUnit) => SCHEDULE_UNITS.find((one) => one.unit === unit)!.minutes

// The whole minutes in a duration as Go writes one, such as 1h30m, and null for anything else.
export function minutesOfEvery(every: unknown): number | null {
  if (typeof every !== 'string' || !/^(\d+(\.\d+)?(h|m|s))+$/.test(every)) return null
  const minutes = [...every.matchAll(/(\d+(?:\.\d+)?)(h|m|s)/g)].reduce((sum, [, count, unit]) => sum + Number(count) * MINUTES_PER[unit], 0)
  return Number.isInteger(minutes) ? minutes : null
}

export function largestUnitOf(minutes: number): ScheduleUnit {
  return SCHEDULE_UNITS.findLast((one) => minutes > 0 && minutes % one.minutes === 0)?.unit ?? 'minute'
}

// Go has no day in a duration, so a day is written as 24h.
export function everyOf(count: number, unit: ScheduleUnit): string {
  return unit === 'minute' ? `${count}m` : `${count * (minutesIn(unit) / 60)}h`
}
