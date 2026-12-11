import { describe, expect, it } from 'vitest'
import { clampPanelSize, panelMaxWithin, parseStoredPanelSize, SIDEBAR_WIDTH, TERMINAL_HEIGHT } from '@/utils/core/PanelSizes'

describe('panel sizes', () => {
  it('keeps a size between its minimum and maximum, rounded', () => {
    expect(clampPanelSize(300.4, 180, 480)).toBe(300)
    expect(clampPanelSize(100, 180, 480)).toBe(180)
    expect(clampPanelSize(900, 180, 480)).toBe(480)
  })

  it('lets the minimum win when a small window leaves the maximum below it', () => {
    expect(clampPanelSize(300, 180, 90)).toBe(180)
  })

  it('caps a panel by what the main content keeps, and by its own maximum', () => {
    expect(panelMaxWithin(SIDEBAR_WIDTH, 800, 480)).toBe(320)
    expect(panelMaxWithin(SIDEBAR_WIDTH, 2000, 480)).toBe(480)
    expect(panelMaxWithin(TERMINAL_HEIGHT, 900, 200)).toBe(700)
    expect(panelMaxWithin(SIDEBAR_WIDTH, null, 480)).toBe(480)
  })

  it('reads a stored size at or above the minimum and falls back to the initial size otherwise', () => {
    expect(parseStoredPanelSize('320', SIDEBAR_WIDTH)).toBe(320)
    expect(parseStoredPanelSize('100', SIDEBAR_WIDTH)).toBe(240)
    expect(parseStoredPanelSize('wide', SIDEBAR_WIDTH)).toBe(240)
    expect(parseStoredPanelSize(null, TERMINAL_HEIGHT)).toBe(260)
  })
})
