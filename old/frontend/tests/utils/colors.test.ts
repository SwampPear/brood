import { expect, test } from 'vitest'
import { PROFILE_COLORS, unusedColor } from '@/utils/profile/Colors'

const wearing = (colors: readonly string[]) => colors.map((color) => ({ color }))

test('a new profile wears the first hue no other does, and takes turns once all are worn', () => {
  expect(unusedColor([])).toBe(PROFILE_COLORS[0])
  expect(unusedColor(wearing([PROFILE_COLORS[0], PROFILE_COLORS[2]]))).toBe(PROFILE_COLORS[1])
  expect(unusedColor(wearing([...PROFILE_COLORS, '#000000']))).toBe(PROFILE_COLORS[1])
})
