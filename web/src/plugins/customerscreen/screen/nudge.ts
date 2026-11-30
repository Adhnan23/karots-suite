import type { Offer, TillView } from './types'

export type Nudge = { offer: Offer; add: { name: string; qty: number }[] }

/** The combo the cart is closest to completing (CSC-16): some of one set's products in it, not yet a whole set,
 *  counting only lines not already rung as a combo. Nothing towards any set → null. */
export function nudgeFor(offers: Offer[], view: TillView): Nudge | null {
  const have = new Map<number, number>()
  for (const l of view.lines) if (!l.group) have.set(l.productId, (have.get(l.productId) ?? 0) + l.qty)
  let best: Nudge | null = null
  let fewest = Infinity
  for (const o of offers) {
    const add = o.items.map((it) => ({ name: it.name, qty: Math.max(0, Number(it.qty) - (have.get(it.productId) ?? 0)) }))
    const missing = add.reduce((n, a) => n + a.qty, 0)
    const started = o.items.some((it) => (have.get(it.productId) ?? 0) > 0)
    if (started && missing > 0 && missing < fewest) {
      fewest = missing
      best = { offer: o, add: add.filter((a) => a.qty > 0) }
    }
  }
  return best
}
