import { describe, expect, it } from 'vitest'
import { everyOf, largestUnitOf, minutesOfEvery } from '@/utils/automations/Schedule'

describe('schedule', () => {
  it('reads the minutes in a duration as Go writes one, and nothing from anything else', () => {
    expect(minutesOfEvery('30m')).toBe(30)
    expect(minutesOfEvery('24h')).toBe(1440)
    expect(minutesOfEvery('1h30m')).toBe(90)
    expect(minutesOfEvery('120s')).toBe(2)
    expect(minutesOfEvery('10s')).toBeNull()
    expect(minutesOfEvery('soon')).toBeNull()
    expect(minutesOfEvery(['30m'])).toBeNull()
  })

  it('shows minutes in the largest unit that holds them whole', () => {
    expect(largestUnitOf(30)).toBe('minute')
    expect(largestUnitOf(120)).toBe('hour')
    expect(largestUnitOf(2880)).toBe('day')
    expect(largestUnitOf(1500)).toBe('hour')
    expect(largestUnitOf(0)).toBe('minute')
  })

  it('writes a count of a unit as a duration, a day as 24h', () => {
    expect(everyOf(5, 'minute')).toBe('5m')
    expect(everyOf(2, 'hour')).toBe('2h')
    expect(everyOf(2, 'day')).toBe('48h')
  })
})
