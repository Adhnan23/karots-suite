import { describe, expect, it } from 'vitest'
import { initialState } from './store'
import { saleTotal } from './totals'
import type { CartLine, TillState } from './types'
import { tillView } from './view'

const line = (p: Partial<CartLine>): CartLine => ({
  key: 1, productId: 1, name: 'x', unitPrice: 100, taxRate: 0, qty: 1, stock: 10, isService: false,
  allowDecimal: false, batchId: 0, batchRemaining: 0, batchLabel: '', allowOversell: false,
  discount: '', discountType: 'fixed', trackSerial: false, warrantyMonths: 0, serials: [],
  priceOverride: '', description: '', components: [], ...p,
})

const combo = { id: 7, label: 'Tea + Bun combo', per: 1, count: 1 }
const sale = (p: Partial<TillState> = {}): TillState => ({
  ...initialState('retail'),
  lines: [
    line({ key: 1, name: 'Panadol 500mg', unitPrice: 120, qty: 2 }),
    line({ key: 2, name: 'Ceylon Tea 100g', unitPrice: 100, discount: '25', group: combo }),
    line({ key: 3, name: 'Fish bun', unitPrice: 100, discount: '25', group: combo }),
    line({ key: 4, name: 'Anchor milk powder 400g', unitPrice: 1250, discount: '5', discountType: 'percent' }),
  ],
  lastAddedKey: 4,
  ...p,
})

describe('tillView: what the customer screen shows (CSC-3)', () => {
  it('carries the till’s own total, savings, groups and last line', () => {
    const v = tillView(sale(), 'Mr. Fazil')
    expect(v.total).toBe(1577.5)
    expect(v.saved).toBe(112.5)
    expect(v.lines[1].group).toBe('Tea + Bun combo')
    expect(v.lines[0].group).toBe('')
    expect(v.lines[3]).toMatchObject({ productId: 1, name: 'Anchor milk powder 400g', qty: 1, unitPrice: 1250, discount: 62.5, net: 1187.5 })
    expect(v.lastKey).toBe(4)
    expect(v.count).toBe(5)
    expect(v.customer).toBe('Mr. Fazil')
  })
  it('a bill discount adds to You save and the total stays the till’s', () => {
    const s = sale({ billDiscount: '100', billDiscountType: 'fixed' })
    const v = tillView(s, '')
    expect(v.saved).toBe(212.5)
    expect(v.total).toBe(saleTotal(s))
  })
  it('a payout counts in the total, never in You save or the count', () => {
    const s = sale({ lines: [line({ key: 1, unitPrice: 300 }), line({ key: 2, name: 'Cash out', unitPrice: -1000, priceOverride: '1000', isService: true, payout: true })] })
    const v = tillView(s, '')
    expect(v.total).toBe(saleTotal(s))
    expect(v.saved).toBe(0)
    expect(v.count).toBe(1)
  })
  it('an empty cart is an empty view', () => {
    expect(tillView(initialState('retail'), '')).toEqual({ lines: [], count: 0, lastKey: 0, customer: '', saved: 0, total: 0, given: 0, change: 0, due: 0 })
  })
})

const cash = (amount: string) => ({ method: 'cash', amount, reference: '', accountId: '', meta: {} })

describe('tillView: the money typed at Pay (CSC-13)', () => {
  it('nothing typed: no given, no change, the whole total still to pay', () => {
    expect(tillView(sale(), '')).toMatchObject({ given: 0, change: 0, due: 1577.5 })
  })
  it('the amount being typed counts at once, with the change it will give', () => {
    expect(tillView(sale({ draft: cash('2000') }), '')).toMatchObject({ given: 2000, change: 422.5, due: 0 })
  })
  it('short money says what is still to pay', () => {
    expect(tillView(sale({ draft: cash('1000') }), '')).toMatchObject({ given: 1000, change: 0, due: 577.5 })
  })
  it('payments added and the one being typed add up; what the shop keeps comes off the change', () => {
    const v = tillView(sale({ tenders: [{ ...cash('500'), method: 'card' }], draft: cash('1100'), keep: '2.50' }), '')
    expect(v).toMatchObject({ given: 1600, change: 20, due: 0 })
  })
  it('on account is a debt, not money given', () => {
    const v = tillView(sale({ draft: { ...cash('1577.50'), method: 'credit' } }), '')
    expect(v).toMatchObject({ given: 0, change: 0, due: 0 })
  })
})
