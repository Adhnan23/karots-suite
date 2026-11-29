// A weight sticker's Code 128 (LBL-1): KW<productId>L<batchId>X<quantity in thousandths>; L0 = no batch.
export type WeightCode = { productId: number; batchId: number; qty: number }

const MAX = 999999

export function encodeWeight(w: WeightCode): string {
  const t = Math.round(w.qty * 1000)
  if (!(t >= 1 && t <= MAX) || !(w.productId > 0) || w.batchId < 0) throw new Error('weight sticker out of range')
  return `KW${w.productId}L${w.batchId}X${t}`
}

export function decodeWeight(code: string): WeightCode | null {
  const m = /^KW(\d{1,9})L(\d{1,12})X(\d{1,6})$/i.exec(code.trim())
  if (!m) return null
  const productId = Number(m[1]), t = Number(m[3])
  if (productId < 1 || t < 1) return null
  return { productId, batchId: Number(m[2]), qty: t / 1000 }
}
