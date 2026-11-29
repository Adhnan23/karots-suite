import { describe, expect, it } from 'vitest'
import { COLOUR_KEYS, screenVars } from './colours'

describe('the customer screen’s colours (CSC-7)', () => {
  it('a colour the admin set wins; the rest follow the shop’s palette', () => {
    const vars = screenVars({ bg: '#101820' })
    expect(vars['--cs-bg']).toBe('#101820')
    expect(vars['--cs-text']).toBe('var(--foreground)')
    expect(Object.keys(vars)).toHaveLength(COLOUR_KEYS.length)
  })
  it('anything that isn’t a plain colour is dropped', () => {
    expect(screenVars({ bg: 'url(x)', save: 'red;background:url(x)' })['--cs-bg']).toBe('var(--background)')
    expect(screenVars({ save: 'red;background:url(x)' })['--cs-save']).toBe('var(--success)')
  })
  it('keys it doesn’t know are ignored', () => {
    expect(Object.keys(screenVars({ sky: '#fff' }))).not.toContain('--cs-sky')
  })
})
