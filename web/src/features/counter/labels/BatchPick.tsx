import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { api } from '@/api/client'
import type { Lot } from '@/api/types.gen'
import { FIELD } from '@/features/till/ui'
import { lotExpired, lotLabel } from '@/features/till/cart/lines'
import { money, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { expiryChoice, labelDate } from './slots'

/** Choose a batch: its expiry (or how it's known), price and what's left. */
export function BatchPick({ lots, value, onChange, sym }: { lots: Lot[]; value: number; onChange: (batchId: number) => void; sym: string }) {
  return (
    <select aria-label="Batch" value={value} onChange={(e) => onChange(Number(e.target.value))} className={cn(FIELD, 'appearance-auto')}>
      {lots.map((l) => (
        <option key={l.batchId} value={l.batchId}>
          {l.expiryDate ? `Exp ${labelDate(l.expiryDate)}` : lotLabel(l)} · {money(sym, l.price)} · {qtyText(l.qtyRemaining)} left{l.recalled ? ' · recalled' : lotExpired(l) ? ' · expired' : ''}
        </option>
      ))}
    </select>
  )
}

/** The expiry a label prints (LBL-3) and the batch question when stock holds several dates. */
export function useExpiry(p: { id: number; hasExpiry?: boolean } | null, wanted: boolean) {
  const tracked = !!p?.hasExpiry
  const q = useQuery({
    queryKey: ['till', 'lots', p?.id], queryFn: () => api<Lot[]>(`/till/products/${p!.id}/lots`), enabled: tracked && wanted,
  })
  const c = expiryChoice(q.data ?? [])
  const [batch, setBatch] = useState(0)
  const lot = c.lot ?? c.ask.find((l) => l.batchId === batch) ?? c.ask[0]
  return {
    expiry: tracked ? lot?.expiryDate ?? '' : null,
    ask: c.ask, batchId: lot?.batchId ?? 0, setBatch,
    empty: tracked && wanted && q.isSuccess && !lot, // no date in stock: that line prints empty
  }
}
