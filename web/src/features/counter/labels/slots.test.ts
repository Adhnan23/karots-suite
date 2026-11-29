import { describe, expect, it } from 'vitest'
import type { LabelRequest, Lot, TillConfig } from '@/api/types.gen'
import { toPriceLabel } from '@/features/print/labels/price'
import { expiryChoice, labelDate, slotOptions } from './slots'

const cfg = { labelFirstLines: 2, labelSecondLines: 1, labelFirstSize: '2', labelSecondSize: '4' } as TillConfig
const req = (r: Partial<LabelRequest>): LabelRequest => ({ productId: 1, code: '4792024012348', format: 'EAN13', top: 'Milk', bottom: 'Rs 90.00', count: 1, size: '', ...r })

describe('toPriceLabel', () => {
  it('carries which field each text is, and the shop’s lines and sizes', () => {
    const d = toPriceLabel(req({ topKey: 'price', bottomKey: 'name', top: 'Rs 90.00', bottom: 'Milk' }), cfg)
    expect(d.first).toEqual({ key: 'price', text: 'Rs 90.00' })
    expect(d.second).toEqual({ key: 'name', text: 'Milk' })
    expect([d.firstLines, d.secondLines, d.firstSize, d.secondSize]).toEqual([2, 1, '2', '4'])
    expect([d.code, d.format]).toEqual(['4792024012348', 'EAN13'])
  })
  it('typed text (a custom label, a plugin) is free; a blank text is none', () => {
    const d = toPriceLabel(req({ top: 'Model X', bottom: ' ' }), cfg)
    expect(d.first.key).toBe('free')
    expect(d.second).toEqual({ key: 'none', text: '' })
  })
  it('a slot chosen as none stays none', () => {
    expect(toPriceLabel(req({ topKey: 'none', top: '' }), cfg).first.key).toBe('none')
  })
})

// LBL-3, LBL-4: shop name, packed date and expiry as label texts.
describe('label texts', () => {
  const x = { shop: 'Karots Mart', today: '2026-11-29', expiry: '2027-03-12' }
  const pick = (opts: ReturnType<typeof slotOptions>, key: string) => opts.find((o) => o.key === key)
  it('lists shop name, packed date and expiry', () => {
    const o = slotOptions('Milk', 'Rs 90.00', [], x)
    expect(pick(o, 'shop')).toMatchObject({ label: 'Shop name', value: 'Karots Mart' })
    expect(pick(o, 'packed')).toMatchObject({ label: 'Packed date', value: 'Packed 29 Nov 2026' })
    expect(pick(o, 'expiry')).toMatchObject({ label: 'Expiry date', value: 'Exp 12 Mar 2027' })
    expect(o.at(-1)?.key).toBe('none')
  })
  it('expiry not tracked: shown disabled', () => {
    expect(pick(slotOptions('Milk', 'Rs 90.00', [], { ...x, expiry: null }), 'expiry')).toMatchObject({ disabled: true, label: 'Expiry date — not tracked', value: '' })
  })
  it('tracked with no date in stock: an empty line', () => {
    expect(pick(slotOptions('Milk', 'Rs 90.00', [], { ...x, expiry: '' }), 'expiry')).toMatchObject({ value: '' })
  })
  it('a weight label (price null) never offers Price (LBL-2)', () => {
    expect(pick(slotOptions('Rice', null, [], x), 'price')).toBeUndefined()
  })
  it('without extras: the old four kinds only', () => {
    expect(slotOptions('Milk', 'Rs 90.00', []).map((o) => o.key)).toEqual(['name', 'price', 'none'])
  })
  it('labelDate: 29 Nov 2026', () => expect(labelDate('2026-11-29')).toBe('29 Nov 2026'))
})

describe('expiryChoice (LBL-3)', () => {
  const lot = (batchId: number, expiryDate: string, qty = '5'): Lot => ({ batchId, batchNo: '', expiryDate, qtyRemaining: qty, price: '1', receivedAt: '2026-09-01', recalled: false })
  it('one date over two lots: that lot, no question', () => {
    const r = expiryChoice([lot(1, '2027-03-12'), lot(2, '2027-03-12')])
    expect(r.lot?.batchId).toBe(1)
    expect(r.ask).toEqual([])
  })
  it('two dates: ask both, soonest first', () => {
    const r = expiryChoice([lot(1, '2027-05-01'), lot(2, '2027-03-12')])
    expect(r.ask.map((l) => l.batchId)).toEqual([2, 1])
    expect(r.lot).toBeUndefined()
  })
  it('no dates (or none in stock): neither', () => {
    expect(expiryChoice([lot(1, ''), lot(2, '2027-01-01', '0')])).toEqual({ ask: [] })
  })
})
