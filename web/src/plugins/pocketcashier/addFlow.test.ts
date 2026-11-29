import { describe, expect, it } from 'vitest'
import type { CopyProduct, Lot, TillCopy } from '@/api/types.gen'
import { addFlow, weightFlow } from './addFlow'

const product = (over: Partial<CopyProduct> = {}) => ({
  id: 7, name: 'Soap', sellingPrice: '100.00', wholesalePrice: '0.00', isService: false, packs: [], ...over,
}) as unknown as CopyProduct
const lot = (batchId: number, price: string, expiryDate = ''): Lot =>
  ({ batchId, price, qtyRemaining: '5', expiryDate, batchNo: '', receivedAt: '2026-10-01' }) as Lot
const copy = (lots: Lot[] = []) => ({ priceOptions: lots.length ? { 7: lots } : {} }) as unknown as TillCopy
const box = { id: 3, name: 'Box', size: '12', sellingPrice: '1100.00', wholesalePrice: '0.00' }

describe('adding on the phone', () => {
  it('asks which price when lots disagree', () => {
    const lots = [lot(1, '100.00'), lot(2, '120.00')]
    expect(addFlow(copy(lots), product())).toEqual({ kind: 'price', lots })
  })

  it('adds straight away with one lot', () => {
    expect(addFlow(copy([lot(1, '100.00')]), product())).toEqual({ kind: 'add', lots: [] })
  })

  it('asks loose or by the pack for a product sold by the pack', () => {
    expect(addFlow(copy(), product({ packs: [box] as CopyProduct['packs'] }))).toEqual({ kind: 'pack', lots: [] })
  })

  it("adds the pack when its own code was scanned", () => {
    expect(addFlow(copy(), product({ packs: [box] as CopyProduct['packs'] }), 3)).toEqual({ kind: 'add', lots: [], units: 12 })
  })

  it('never asks about packs on a service', () => {
    expect(addFlow(copy(), product({ isService: true, packs: [box] as CopyProduct['packs'] }))).toEqual({ kind: 'add', lots: [] })
  })
})

// SALE-54 / SALE-55 on the phone: a weight sticker over the copy, online or offline.
describe('weight stickers on the phone', () => {
  const rice = product({ unitAllowDecimal: true, packs: [box] as CopyProduct['packs'] })
  it('the label batch in the copy: added from it with the label quantity', () => {
    const lots = [lot(1, '100.00'), lot(2, '120.00')]
    expect(weightFlow(copy(lots), rice, { productId: 7, batchId: 2, qty: 1.25 })).toEqual({ kind: 'add', lot: lots[1], lots, units: 1.25, oversell: false })
  })
  it('heavier than the batch with no other lot: the whole bag, found at till (SALE-54)', () => {
    const lots = [lot(2, '120.00')] // 5 left
    expect(weightFlow(copy(lots), rice, { productId: 7, batchId: 2, qty: 3 }, 2.5)).toEqual({ kind: 'add', lot: lots[0], lots, units: 3, oversell: true })
    expect(weightFlow(copy(lots), rice, { productId: 7, batchId: 2, qty: 3 })).toEqual({ kind: 'add', lot: lots[0], lots, units: 3, oversell: false })
  })
  it('batch not in the copy, lots disagree: Which price? with the label quantity', () => {
    const lots = [lot(1, '100.00'), lot(2, '120.00')]
    expect(weightFlow(copy(lots), rice, { productId: 7, batchId: 9, qty: 1.25 })).toEqual({ kind: 'price', lots, units: 1.25 })
  })
  it('no lots in the copy: added with the label quantity, never a pack question', () => {
    expect(weightFlow(copy(), rice, { productId: 7, batchId: 9, qty: 1.25 })).toEqual({ kind: 'add', lots: [], units: 1.25 })
  })
  it('not sold by weight: null', () => {
    expect(weightFlow(copy(), product({ unitAllowDecimal: false }), { productId: 7, batchId: 0, qty: 1 })).toBeNull()
    expect(weightFlow(copy(), product({ unitAllowDecimal: true, inactive: true }), { productId: 7, batchId: 0, qty: 1 })).toBeNull()
  })
})
