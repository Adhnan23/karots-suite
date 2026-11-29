import type { CopyProduct, Lot, TillCopy } from '@/api/types.gen'
import type { WeightCode } from '@/features/print/labels/weightCode'
import { lotsFor, sellableByWeight, weightLot } from '@/features/till/cart/lines'
import { num } from '@/lib/money'

export type AddStep =
  | { kind: 'add'; lots: Lot[]; units?: number; lot?: Lot; oversell?: boolean }
  | { kind: 'price'; lots: Lot[]; units?: number }
  | { kind: 'pack'; lots: Lot[] }

/** The PC till's add decision (useAddProduct), over the copy so it works offline:
 * lots that disagree on price or an expired selling lot ask Which price?; a
 * product sold by the pack asks loose or which pack, unless a pack's own code was
 * scanned (packId) — then that pack is added. */
export function addFlow(copy: TillCopy, p: CopyProduct, packId?: number): AddStep {
  const lots = lotsFor(copy.priceOptions, p.id)
  const pack = packId ? p.packs.find((k) => k.id === packId) : undefined
  const units = pack ? num(pack.size) : undefined
  if (lots.length) return { kind: 'price', lots, units }
  if (!pack && p.packs.length && !p.isService) return { kind: 'pack', lots }
  return { kind: 'add', lots, units }
}

/** A weight sticker over the copy (SALE-54): its batch when the copy has it in
 * stock and not warned — found at till when the bag (with `inCart` of that batch
 * already in the cart) is heavier than its count and no other lot has stock; else
 * the add above with the label's quantity (no pack question). null = not sold by
 * weight now (SALE-55). */
export function weightFlow(copy: TillCopy, p: CopyProduct, w: WeightCode, inCart = 0): AddStep | null {
  if (!sellableByWeight(p)) return null
  const all = copy.priceOptions?.[String(p.id)] ?? []
  const lot = weightLot(all, w.batchId)
  if (lot) {
    const others = all.some((o) => o.batchId !== lot.batchId && num(o.qtyRemaining) > 0)
    return { kind: 'add', lot, lots: all, units: w.qty, oversell: !others && inCart + w.qty > num(lot.qtyRemaining) + 1e-9 }
  }
  const lots = lotsFor(copy.priceOptions, p.id)
  return lots.length ? { kind: 'price', lots, units: w.qty } : { kind: 'add', lots, units: w.qty }
}
