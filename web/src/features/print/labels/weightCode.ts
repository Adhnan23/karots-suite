// A weight sticker's Code 128 (LBL-1): 20 digits — 98, then the product id, the batch id
// and the quantity in thousandths, 6 digits each (batch 000000 = no batch). Digits only so
// Code 128 packs two to a character: 145 modules, it scans off a 50 mm sticker.
export type WeightCode = { productId: number; batchId: number; qty: number }

const MAX = 999999
const six = (n: number) => String(n).padStart(6, '0')

export function encodeWeight(w: WeightCode): string {
  const t = Math.round(w.qty * 1000)
  const ok = (n: number, min: number) => Number.isInteger(n) && n >= min && n <= MAX
  if (!ok(t, 1) || !ok(w.productId, 1) || !ok(w.batchId, 0)) throw new Error('weight sticker out of range')
  return `98${six(w.productId)}${six(w.batchId)}${six(t)}`
}

export function decodeWeight(code: string): WeightCode | null {
  const m = /^98(\d{6})(\d{6})(\d{6})$/.exec(code.trim())
  if (!m) return null
  const productId = Number(m[1]), t = Number(m[3])
  if (productId < 1 || t < 1) return null
  return { productId, batchId: Number(m[2]), qty: t / 1000 }
}
