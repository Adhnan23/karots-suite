import type { StockLine, TillProduct } from '@/api/types.gen'
import { num } from '@/lib/money'

/** Line i's new price is for "the whole family" (VAR-17): the family's other lines that still
 * show the old price (the product's, or line i's before this edit) show the new one too.
 * `info` is what the editor knows of a product (its family, own price, price now). */
export function followFamilyPrice(prev: StockLine[], next: StockLine[], i: number, info: (id: number) => TillProduct | undefined): StockLine[] {
  const l = next[i]
  const me = info(l.productId)
  if (l.priceFor !== 'family' || !me?.familyId || !(num(l.sellingPrice) > 0)) return next
  const was = num(prev[i]?.sellingPrice)
  return next.map((o, j) => {
    const p = info(o.productId)
    if (j === i || !p || p.familyId !== me.familyId || p.ownPrice) return o
    const at = num(o.sellingPrice)
    return at === num(p.sellingPrice) || at === was ? { ...o, sellingPrice: l.sellingPrice } : o
  })
}
