import { describe, expect, it } from 'vitest'
import { decodeWeight, encodeWeight } from './weightCode'

// LBL-1: KW<productId>L<batchId>X<thousandths>, encode → decode gives the same product, batch and quantity.
describe('LBL-1 weight sticker code', () => {
  it('encodes product, batch and thousandths', () => {
    expect(encodeWeight({ productId: 1234, batchId: 5678, qty: 1.25 })).toBe('KW1234L5678X1250')
    expect(encodeWeight({ productId: 1, batchId: 0, qty: 999.999 })).toBe('KW1L0X999999')
  })
  it('refuses a quantity outside 0.001–999.999', () => {
    expect(() => encodeWeight({ productId: 1, batchId: 0, qty: 0.0004 })).toThrow()
    expect(() => encodeWeight({ productId: 1, batchId: 0, qty: 1000 })).toThrow()
    expect(() => encodeWeight({ productId: 0, batchId: 0, qty: 1 })).toThrow()
  })
  it('round trips', () => {
    for (const qty of [0.001, 1, 2.5, 999.999]) {
      for (const batchId of [0, 77]) {
        const w = { productId: 42, batchId, qty }
        expect(decodeWeight(encodeWeight(w))).toEqual(w)
      }
    }
  })
  it('reads lowercase and trims', () => {
    expect(decodeWeight('kw12l0x1250')).toEqual({ productId: 12, batchId: 0, qty: 1.25 })
    expect(decodeWeight(' KW12L1X5 ')).toEqual({ productId: 12, batchId: 1, qty: 0.005 })
  })
  it('anything else is not a weight code', () => {
    for (const c of ['KW12L0X', 'KW12X1250', 'KW0L1X5', 'KW12L1X0', 'KW12L1X1000000', '4792024012348', 'KW12L1X5Z', 'KWAL1X5'])
      expect(decodeWeight(c), c).toBeNull()
  })
})
