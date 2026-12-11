import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { cssVariablesOf, editorPaintOf, SAND, terminalThemeOf, THEMES, themeOf } from '@/utils/core/Themes'

describe('themes', () => {
  it('names every colour as the custom property Tailwind reads', () => {
    const variables = cssVariablesOf(themeOf('ink'))
    expect(variables['--color-sand-200']).toBe('#0a0a09')
    expect(variables['--color-ink']).toBe('#ece4d3')
    expect(Object.keys(variables)).toHaveLength(Object.keys(SAND.colors).length)
  })

  it('falls back to sand for an id it does not know', () => {
    expect(themeOf('missing')).toBe(SAND)
  })

  it('has one theme per id', () => {
    expect(new Set(THEMES.map((theme) => theme.id)).size).toBe(THEMES.length)
  })

  it('keeps sand in step with the stylesheet the page first paints in', () => {
    const stylesheet = readFileSync(new URL('../../../src/app/globals.css', import.meta.url), 'utf8')
    for (const [name, value] of Object.entries(cssVariablesOf(SAND))) expect(stylesheet).toContain(`${name}: ${value};`)
  })

  it('paints the terminal in the theme it is shown in', () => {
    const ink = themeOf('ink')
    expect(terminalThemeOf(ink)).toMatchObject({ background: ink.colors['sand-50'], foreground: ink.colors.ink })
  })

  it('paints the editor on the theme’s ground, with syntax colours for its scheme', () => {
    expect(editorPaintOf(SAND)).toMatchObject({ syntax: 'light-plus', ground: SAND.colors['sand-50'] })
    expect(editorPaintOf(themeOf('ink')).syntax).toBe('dark-plus')
  })
})
