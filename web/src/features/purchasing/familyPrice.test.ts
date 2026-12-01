import { describe, expect, it } from 'vitest'
import type { StockLine, TillProduct } from '@/api/types.gen'
import { followFamilyPrice } from './familyPrice'

const prod: Record<number, Partial<TillProduct>> = {
  1: { familyId: 7, sellingPrice: '1500' }, 2: { familyId: 7, sellingPrice: '1500' },
  3: { familyId: 7, sellingPrice: '1800', ownPrice: true }, 4: { familyId: 8, sellingPrice: '1500' }, 5: { sellingPrice: '1500' },
}
const info = (id: number) => prod[id] as TillProduct
const line = (productId: number, sellingPrice: string, priceFor?: string) => ({ productId, sellingPrice, priceFor }) as StockLine

describe('whole family price on a bill (VAR-17)', () => {
  const prev = [line(1, '1500'), line(2, '1500'), line(3, '1800'), line(4, '1500'), line(5, '1500')]
  it('the family\'s lines at the old price follow; own price, other families and loose products don\'t', () => {
    const next = followFamilyPrice(prev, prev.map((l, j) => (j === 0 ? { ...l, sellingPrice: '1600', priceFor: 'family' } : l)), 0, info)
    expect(next.map((l) => l.sellingPrice)).toEqual(['1600', '1600', '1800', '1500', '1500'])
  })
  it('keeps following while the price is typed, but not a price typed on the other line', () => {
    const a = [line(1, '16', 'family'), line(2, '16')]
    expect(followFamilyPrice(a, [line(1, '160', 'family'), line(2, '16')], 0, info)[1].sellingPrice).toBe('160')
    expect(followFamilyPrice(a, [line(1, '160', 'family'), line(2, '1700')], 0, info)[1].sellingPrice).toBe('1700')
  })
  it('only this one: nothing else moves', () => {
    expect(followFamilyPrice(prev, [line(1, '1600'), line(2, '1500')], 0, info)[1].sellingPrice).toBe('1500')
  })
})
