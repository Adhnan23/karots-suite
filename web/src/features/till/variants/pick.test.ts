import { describe, expect, it } from 'vitest'
import type { FamilyLevel, TillProduct, TillVariant } from '@/api/types.gen'
import { choicesAt, skipSingles } from './pick'

const levels: FamilyLevel[] = [
  { id: 1, name: 'Model', position: 1, skips: [], values: [{ id: 10, parentId: 0, text: 'S21', price: '', whole: '', cost: '' }, { id: 11, parentId: 0, text: 'iPhone', price: '', whole: '', cost: '' }] },
  { id: 2, name: 'Colour', position: 2, skips: [{ parentId: 11, valueId: 20 }, { parentId: 11, valueId: 21 }], values: [
    { id: 20, parentId: 0, text: 'Black', price: '', whole: '', cost: '' }, { id: 21, parentId: 0, text: 'Blue', price: '', whole: '', cost: '' }, { id: 30, parentId: 11, text: 'Gold', price: '', whole: '', cost: '' }] },
]
const v = (ids: number[], stock: string): TillVariant => ({ valueIds: ids, product: { id: ids.join(''), stockQty: stock } as unknown as TillProduct })
const variants = [v([10, 20], '2'), v([10, 21], '0'), v([11, 30], '1')]

describe('variant picker (VAR-18)', () => {
  it('first level: every model, with its stock', () => {
    expect(choicesAt(levels, variants, []).map((c) => [c.text, c.stock])).toEqual([['S21', 2], ['iPhone', 1]])
  })
  it('a parent with its own values gets only those', () => {
    expect(choicesAt(levels, variants, [11]).map((c) => c.text)).toEqual(['Gold'])
    expect(choicesAt(levels, variants, [10]).map((c) => c.text)).toEqual(['Black', 'Blue'])
  })
  it('the last level carries the variant; sold out still offered', () => {
    const blue = choicesAt(levels, variants, [10])[1]
    expect(blue.stock).toBe(0)
    expect(blue.variant).toBe(variants[1])
  })
  it('a level with one choice is skipped', () => {
    expect(skipSingles(levels, variants, [11]).variant).toBe(variants[2])
    expect(skipSingles(levels, variants, []).path).toEqual([])
  })
  it('a value no live variant has is not offered', () => {
    expect(choicesAt(levels, [variants[0]], []).map((c) => c.text)).toEqual(['S21'])
  })
})
