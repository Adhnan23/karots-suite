import { describe, expect, it } from 'vitest'
import { kitchenUnit, toKitchen, toStored } from './units'

describe('kitchen units (FOOD-12)', () => {
  it('grams for kg, ml for litres, the unit itself otherwise', () => {
    expect(kitchenUnit('kg').label).toBe('g')
    expect(kitchenUnit('ltr').label).toBe('ml')
    expect(kitchenUnit('pcs')).toEqual({ label: 'pcs', factor: 1 })
  })
  it('turns what the cook types into what core stores, and back', () => {
    expect(toStored('80', 'kg')).toBe('0.08')
    expect(toStored('5', 'ltr')).toBe('0.005')
    expect(toStored('2', 'pcs')).toBe('2')
    expect(toStored('0.5', 'kg')).toBe('0.0005')
    expect(toKitchen('0.08', 'kg')).toBe('80')
    expect(toKitchen('0.0625', 'kg')).toBe('62.5')
    expect(toKitchen('0.005', 'ltr')).toBe('5')
  })
})
