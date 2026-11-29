import { describe, expect, it } from 'vitest'
import { decodeWeight, encodeWeight } from './weightCode'

// LBL-1: 98 + product + batch + thousandths, 6 digits each; encode → decode gives the same back.
describe('LBL-1 weight sticker code', () => {
  it('encodes 20 digits: 98, product, batch, thousandths', () => {
    expect(encodeWeight({ productId: 1234, batchId: 5678, qty: 1.25 })).toBe('98001234005678001250')
    expect(encodeWeight({ productId: 1, batchId: 0, qty: 999.999 })).toBe('98000001000000999999')
  })
  it('refuses what 6 digits each cannot carry', () => {
    expect(() => encodeWeight({ productId: 1, batchId: 0, qty: 0.0004 })).toThrow()
    expect(() => encodeWeight({ productId: 1, batchId: 0, qty: 1000 })).toThrow()
    expect(() => encodeWeight({ productId: 0, batchId: 0, qty: 1 })).toThrow()
    expect(() => encodeWeight({ productId: 1_000_000, batchId: 0, qty: 1 })).toThrow()
    expect(() => encodeWeight({ productId: 1, batchId: 1_000_000, qty: 1 })).toThrow()
  })
  it('round trips', () => {
    for (const qty of [0.001, 1, 2.5, 999.999])
      for (const batchId of [0, 77, 999999]) {
        const w = { productId: 42, batchId, qty }
        expect(decodeWeight(encodeWeight(w))).toEqual(w)
      }
  })
  it('trims', () => expect(decodeWeight(' 98000012000001000005 ')).toEqual({ productId: 12, batchId: 1, qty: 0.005 }))
  it('anything else is not a weight code', () => {
    for (const c of ['9800001200000100000', '980000120000010000050', '97000012000001000005', '98000000000001000005', '98000012000001000000', '4792024012348', 'KW12L1X5'])
      expect(decodeWeight(c), c).toBeNull()
  })
})
