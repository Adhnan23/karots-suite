import { describe, expect, it } from 'vitest'
import { isOver, lastOver, periodOf, step } from './period'

describe('food review periods', () => {
  it('a week runs Monday to Sunday', () => {
    expect(periodOf('week', '2026-11-30')).toEqual({ from: '2026-11-30', to: '2026-12-06' }) // a Monday
    expect(periodOf('week', '2026-11-29')).toEqual({ from: '2026-11-23', to: '2026-11-29' }) // a Sunday
  })
  it('a month is the calendar month', () => {
    expect(periodOf('month', '2026-02-14')).toEqual({ from: '2026-02-01', to: '2026-02-28' })
  })
  it('steps and the last period over', () => {
    expect(step('week', '2026-11-30', -1)).toEqual({ from: '2026-11-23', to: '2026-11-29' })
    expect(step('month', '2026-01-01', -1)).toEqual({ from: '2025-12-01', to: '2025-12-31' })
    expect(lastOver('week', '2026-12-02')).toEqual({ from: '2026-11-23', to: '2026-11-29' })
    expect(isOver('2026-11-29', '2026-11-30')).toBe(true)
    expect(isOver('2026-12-06', '2026-11-30')).toBe(false)
  })
})
