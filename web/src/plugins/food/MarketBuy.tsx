import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { api } from '@/api/client'
import { supplierQuery, suppliersQuery } from '@/features/counter/queries'
import { StockForm } from '@/features/counter/suppliers/StockForm'
import { PaneTitle } from '@/features/counter/ui'
import { configQuery } from '@/features/till/api'
import { FIELD } from '@/features/till/ui'
import { cn } from '@/lib/utils'
import { kitchenQuery, refreshFood } from './api'

/** Till → Kitchen buy: what was bought for the kitchen, through core's walk-in delivery.
 * From the Market (small buys, one supplier) it's paid in full now; from a real supplier
 * it's paid now or on credit like any delivery. Whatever is bought becomes a kitchen item
 * (never offered at the till) and goes straight to the kitchen (STK-25), so it counts as
 * spent (FOOD-8, FOOD-14). With Detailed kitchen on, "Straight to the kitchen" can be
 * unticked to fill the store. */
export function MarketBuy() {
  const qc = useQueryClient()
  const cfg = useSuspenseQuery(configQuery).data
  const kitchen = useQuery(kitchenQuery).data
  const market = kitchen?.marketSupplierId ?? 0
  const [picked, setPicked] = useState(0) // 0 = the Market
  const from = picked || market
  const all = useQuery({ ...suppliersQuery(''), enabled: market > 0 }).data ?? []
  const supplier = useQuery({ ...supplierQuery(from), enabled: from > 0 }).data
  const [straight, setStraight] = useState(true)
  if (!cfg.canHandleSuppliers) return <Note text="Kitchen buys are for people who take in deliveries (Users → Suppliers)." />
  if (kitchen && !market) return <Note text="Set up the Market supplier first: Food → Kitchen setup (the owner)." />
  if (!kitchen || !supplier) return null
  const out = !kitchen.detailed || straight
  const isMarket = from === market
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <PaneTitle title="Kitchen buy" sub={isMarket ? 'From the market · paid now' : 'Pay now or on credit'} right={
        <span className="flex items-center gap-3">
          <select aria-label="Bought from" value={from} onChange={(e) => setPicked(Number(e.target.value) === market ? 0 : Number(e.target.value))}
            className={cn(FIELD, 'appearance-auto h-9 max-w-[200px]')}>
            {all.map((s) => <option key={s.id} value={s.id}>{s.id === market ? 'Market (small buys)' : s.name}</option>)}
          </select>
          {kitchen.detailed && (
            <label className="flex items-center gap-2 text-[13px] font-semibold">
              <input type="checkbox" className="size-4 accent-[var(--brand)]" checked={straight} onChange={(e) => setStraight(e.target.checked)} />
              Straight to the kitchen
            </label>
          )}
        </span>
      } />
      <StockForm key={from} mode="receive" supplier={supplier} orderId={null} payInFull={isMarket} outOnArrival={out ? () => true : undefined}
        prepare={async (productIds) => { await api('/x/food/kitchen/setup', { json: { productIds } }); refreshFood(qc) }} />
    </div>
  )
}

function Note({ text }: { text: string }) {
  return <p className="m-auto max-w-[320px] p-8 text-center text-faint">{text}</p>
}
