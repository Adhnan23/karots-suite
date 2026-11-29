import { useCallback } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import type { Lot, TillProduct } from '@/api/types.gen'
import type { WeightCode } from '@/features/print/labels/weightCode'
import { num } from '@/lib/money'
import { sellableByWeight, weightLot } from '../cart/lines'
import { useTill } from '../TillProvider'
import { useAddProduct } from './useAddProduct'

export const NOT_BY_WEIGHT = "This weight sticker is for an item that can't be sold by weight now"

/** A scanned weight sticker (SALE-54, SALE-55): its batch at its price with no
 * question while that batch lasts; else the normal add with the label's quantity. */
export function useAddWeight() {
  const { state, dispatch } = useTill()
  const add = useAddProduct()
  return useCallback(async (w: WeightCode) => {
    let p: TillProduct, lots: Lot[]
    try {
      [p, lots] = await Promise.all([api<TillProduct>(`/till/products/${w.productId}`), api<Lot[]>(`/till/products/${w.productId}/lots`)])
    } catch {
      return void toast.error(NOT_BY_WEIGHT)
    }
    if (!sellableByWeight(p)) return void toast.error(NOT_BY_WEIGHT)
    const lot = weightLot(lots, w.batchId)
    if (!lot) return add(p, w.qty)
    // Heavier than the batch's count with no other lot to take the rest: the bag is in
    // hand, so it sells whole, found at till — never cut down (SALE-54).
    const inCart = state.lines.filter((l) => l.productId === p.id && l.batchId === lot.batchId).reduce((n, l) => n + l.qty, 0)
    const others = lots.some((o) => o.batchId !== lot.batchId && num(o.qtyRemaining) > 0)
    const oversell = !others && inCart + w.qty > num(lot.qtyRemaining) + 1e-9
    dispatch({ type: 'add', product: p, lot, lots, units: w.qty, oversell })
  }, [state.lines, dispatch, add])
}
