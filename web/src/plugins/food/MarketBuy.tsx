import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { api } from '@/api/client'
import { supplierQuery } from '@/features/counter/queries'
import { StockForm } from '@/features/counter/suppliers/StockForm'
import { PaneTitle } from '@/features/counter/ui'
import { configQuery } from '@/features/till/api'
import { kitchenQuery, refreshFood } from './api'

/** Till → Market buy: what was bought for the kitchen, from Food's "Market" supplier through
 * core's walk-in delivery. Whatever is bought becomes a kitchen item (never offered at the
 * till) and goes straight to the kitchen (STK-25), so it counts as spent (FOOD-8, FOOD-14).
 * With Detailed kitchen on, "Straight to the kitchen" can be unticked to fill the store. */
export function MarketBuy() {
  const qc = useQueryClient()
  const cfg = useSuspenseQuery(configQuery).data
  const kitchen = useQuery(kitchenQuery).data
  const market = kitchen?.marketSupplierId ?? 0
  const supplier = useQuery({ ...supplierQuery(market), enabled: market > 0 }).data
  const [straight, setStraight] = useState(true)
  if (!cfg.canHandleSuppliers) return <Note text="Market buys are for people who take in deliveries (Users → Suppliers)." />
  if (kitchen && !market) return <Note text="Set up the Market supplier first: Food → Kitchen setup (the owner)." />
  if (!kitchen || !supplier) return null
  const out = !kitchen.detailed || straight
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <PaneTitle title="Market buy" sub="For the kitchen · not for selling as it is" right={kitchen.detailed && (
        <label className="flex items-center gap-2 text-[13px] font-semibold">
          <input type="checkbox" className="size-4 accent-[var(--brand)]" checked={straight} onChange={(e) => setStraight(e.target.checked)} />
          Straight to the kitchen
        </label>
      )} />
      <StockForm mode="receive" supplier={supplier} orderId={null} outOnArrival={out ? () => true : undefined}
        prepare={async (productIds) => { await api('/x/food/kitchen/setup', { json: { productIds } }); refreshFood(qc) }} />
    </div>
  )
}

function Note({ text }: { text: string }) {
  return <p className="m-auto max-w-[320px] p-8 text-center text-faint">{text}</p>
}
