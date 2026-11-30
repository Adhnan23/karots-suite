import { describe, expect, it } from 'vitest'
import { nudgeFor } from './nudge'
import type { Offer, TillView } from './types'

const offer = (key: string, items: [number, string, number][], save = '25.00'): Offer =>
  ({ key, kind: 'Deal', title: key, items: items.map(([productId, name, qty]) => ({ productId, name, qty: String(qty) })), was: '200.00', now: '175.00', save, ends: '' })
const view = (lines: [number, number, string?][]): TillView => ({
  lines: lines.map(([productId, qty, group = ''], i) => ({ key: i + 1, productId, name: `p${productId}`, qty, unitPrice: 100, discount: 0, net: 100 * qty, group })),
  count: 0, lastKey: 0, customer: '', saved: 0, total: 0, given: 0, change: 0, due: 0,
})
const teaBun = offer('Tea + Bun', [[1, 'Tea', 1], [2, 'Fish bun', 1]])
const teaX3 = offer('Tea x3', [[1, 'Tea', 3]], '30.00')

describe('the nearly-a-combo nudge (CSC-16)', () => {
  it('a cart holding part of a set says what to add and what it saves', () => {
    expect(nudgeFor([teaBun], view([[1, 1]]))).toEqual({ offer: teaBun, add: [{ name: 'Fish bun', qty: 1 }] })
  })
  it('one product in bulk: the rest of the set', () => {
    expect(nudgeFor([teaX3], view([[1, 1]]))?.add).toEqual([{ name: 'Tea', qty: 2 }])
  })
  it('the closest set comes first', () => {
    expect(nudgeFor([teaX3, teaBun], view([[1, 1]]))?.offer).toBe(teaBun)
  })
  it('nothing towards a combo, a whole set, or lines already rung as the combo: no nudge', () => {
    expect(nudgeFor([teaBun], view([[9, 1]]))).toBeNull()
    expect(nudgeFor([teaBun], view([[1, 1], [2, 1]]))).toBeNull()
    expect(nudgeFor([teaBun], view([[1, 1, 'Tea + Bun'], [2, 1, 'Tea + Bun']]))).toBeNull()
    expect(nudgeFor([], view([[1, 1]]))).toBeNull()
  })
  it('a one-unit offer (a markdown) is never a nudge', () => {
    expect(nudgeFor([offer('Soap', [[5, 'Soap', 1]])], view([[5, 1]]))).toBeNull()
  })
})
