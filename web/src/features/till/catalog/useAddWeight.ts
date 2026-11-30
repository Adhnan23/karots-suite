import { useCallback } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import type { Lot, TillProduct } from '@/api/types.gen'
import type { WeightCode } from '@/features/print/labels/weightCode'
import { sellableByWeight, weightLot } from '../cart/lines'
import { useTill } from '../TillProvider'
import { useAddProduct } from './useAddProduct'

export const NOT_BY_WEIGHT = "This weight sticker is for an item that can't be sold by weight now"

/** A scanned weight sticker (SALE-54, SALE-55): its batch at its price with no
 * question while that batch lasts; else the normal add with the label's quantity. */
export function useAddWeight() {
  const { dispatch } = useTill()
  const add = useAddProduct()
  // `code`: the scanned text — a real product whose own barcode looks like a weight
  // code (20 digits, 98…) still scans as that product.
  return useCallback(async (w: WeightCode, code?: string) => {
    let p: TillProduct, lots: Lot[]
    try {
      [p, lots] = await Promise.all([api<TillProduct>(`/till/products/${w.productId}`), api<Lot[]>(`/till/products/${w.productId}/lots`)])
    } catch {
      const own = code ? await api<TillProduct>(`/till/products/barcode/${encodeURIComponent(code)}`).catch(() => null) : null
      return void (own ? add(own) : toast.error(NOT_BY_WEIGHT))
    }
    if (p.notForSale) return add(p) // says why (SALE-57)
    if (!sellableByWeight(p)) return void toast.error(NOT_BY_WEIGHT)
    const lot = weightLot(lots, w.batchId)
    if (!lot) return add(p, w.qty)
    // The bag is in hand: it sells whole — onto the next lots as any add, and what no
    // lot covers stays on the line, found at till. Never cut down (SALE-54).
    dispatch({ type: 'add', product: p, lot, lots, units: w.qty, whole: true })
  }, [dispatch, add])
}
