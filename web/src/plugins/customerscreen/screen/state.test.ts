import { describe, expect, it } from 'vitest'
import type { TillPaid, TillView } from '../../slots'
import { next, type Phase } from './state'

const v = (n: number): TillView => ({ lines: Array.from({ length: n }, (_, i) => ({ key: i, productId: i, name: 'x', qty: 1, unitPrice: 1, discount: 0, net: 1, group: '' })), count: n, lastKey: n - 1, customer: '', saved: 0, total: n, given: 0, change: 0, due: 0 })
const paid: TillPaid = { total: 100, given: 150, change: 50, methods: ['cash'], customer: '', saved: 0 }
const idle: Phase = { kind: 'idle' }

describe('what the customer screen shows (CSC-2)', () => {
  it('no lines is idle, lines is selling', () => {
    expect(next(idle, { type: 'view', view: v(0) }, 6, 0)).toEqual(idle)
    expect(next(idle, { type: 'view', view: v(2) }, 6, 0)).toEqual({ kind: 'selling', view: v(2) })
    expect(next({ kind: 'selling', view: v(2) }, { type: 'view', view: v(0) }, 6, 0)).toEqual(idle)
  })
  it('paid shows for paidSeconds, then idle', () => {
    const p = next({ kind: 'selling', view: v(1) }, { type: 'paid', paid }, 6, 1000)
    expect(p).toEqual({ kind: 'paid', paid, until: 7000 })
    expect(next(p, { type: 'tick', now: 6999 }, 6, 6999)).toBe(p)
    expect(next(p, { type: 'tick', now: 7000 }, 6, 7000)).toEqual(idle)
  })
  it('the till’s empty cart right after Pay waits for paid to end', () => {
    const p = next(idle, { type: 'paid', paid }, 6, 0)
    expect(next(p, { type: 'view', view: v(0) }, 6, 100)).toBe(p)
  })
  it('the next customer’s first line ends paid at once', () => {
    const p = next(idle, { type: 'paid', paid }, 6, 0)
    expect(next(p, { type: 'view', view: v(1) }, 6, 100)).toEqual({ kind: 'selling', view: v(1) })
  })
  it('a tick while idle or selling changes nothing', () => {
    const s: Phase = { kind: 'selling', view: v(1) }
    expect(next(s, { type: 'tick', now: 9e9 }, 6, 9e9)).toBe(s)
    expect(next(idle, { type: 'tick', now: 9e9 }, 6, 9e9)).toBe(idle)
  })
})
