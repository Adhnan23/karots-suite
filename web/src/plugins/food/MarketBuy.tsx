import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { supplierQuery } from '@/features/counter/queries'
import { StockForm } from '@/features/counter/suppliers/StockForm'
import { PaneTitle } from '@/features/counter/ui'
import { configQuery } from '@/features/till/api'
import { kitchenQuery } from './api'

/** Till → Market buy: what was bought at the market, paid now, from Food's
 * "Market" supplier through core's walk-in delivery. Straight to the kitchen
 * puts its ingredient lines out on arrival (STK-25), so the store is unchanged (FOOD-8). */
export function MarketBuy() {
  const cfg = useSuspenseQuery(configQuery).data
  const kitchen = useQuery(kitchenQuery).data
  const market = kitchen?.marketSupplierId ?? 0
  const supplier = useQuery({ ...supplierQuery(market), enabled: market > 0 }).data
  const [straight, setStraight] = useState(true)
  if (!cfg.canHandleSuppliers) return <Note text="Market buys are for people who take in deliveries (Users → Suppliers)." />
  if (kitchen && !market) return <Note text="Set up the Market supplier first: Food → Kitchen setup (the owner)." />
  if (!kitchen || !supplier) return null
  const ingredients = new Set(kitchen.ingredients.filter((i) => i.frozen).map((i) => i.id))
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <PaneTitle title="Market buy" sub="Paid now" right={
        <label className="flex items-center gap-2 text-[13px] font-semibold">
          <input type="checkbox" className="size-4 accent-[var(--brand)]" checked={straight} onChange={(e) => setStraight(e.target.checked)} />
          Straight to the kitchen
        </label>
      } />
      <StockForm mode="receive" supplier={supplier} orderId={null} outOnArrival={straight ? (id) => ingredients.has(id) : undefined} />
    </div>
  )
}

function Note({ text }: { text: string }) {
  return <p className="m-auto max-w-[320px] p-8 text-center text-faint">{text}</p>
}
