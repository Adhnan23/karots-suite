import { useQuery, useQueryClient } from '@tanstack/react-query'
import { CookingPot, Search } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import { Button } from '@/components/ui/button'
import { CounterPage, PaneTitle } from '@/features/counter/ui'
import { errMsg } from '@/features/till/api'
import { FIELD } from '@/features/till/ui'
import { num, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { kitchenQuery, refreshFood, type KitchenItem } from './api'

/** Till → To the kitchen: a kitchen item out of the store, by the quantity typed (core's
 * Put out, FOOD-1). Simple kitchens only see what a delivery left in the store. */
export function ToKitchen() {
  const data = useQuery(kitchenQuery).data
  const [q, setQ] = useState('')
  const [id, setId] = useState<number | null>(null)
  const list = (data?.ingredients ?? []).filter((i) => i.frozen && (data?.detailed || num(i.stock) > 0)) // simple: only what a delivery left in the store
  const shown = list.filter((i) => i.name.toLowerCase().includes(q.trim().toLowerCase()))
  const cur = list.find((i) => i.id === id)
  return (
    <CounterPage flush aside={cur ? <Send key={cur.id} item={cur} onDone={() => setId(null)} /> : (
      <p className="m-auto max-w-[280px] p-8 text-center text-faint">
        {list.length ? 'Pick what goes to the kitchen.' : 'Nothing in the store: kitchen buys go straight to the kitchen.'}
      </p>
    )}>
      <PaneTitle title="To the kitchen" sub={`${list.length} ${list.length === 1 ? 'ingredient' : 'ingredients'} in the store`} />
      <div className="relative mx-3 mb-2">
        <Search size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-faint" />
        <input autoFocus aria-label="Find an ingredient" placeholder="Find an ingredient" autoComplete="off" value={q}
          onChange={(e) => setQ(e.target.value)} onKeyDown={(e) => e.key === 'Enter' && shown[0] && setId(shown[0].id)}
          className={cn(FIELD, 'w-full pl-9')} />
      </div>
      <ul aria-label="Ingredients" className="flex min-h-0 flex-1 flex-col gap-1 overflow-auto px-2.5 pb-2.5">
        {shown.map((i) => (
          <li key={i.id}>
            <button type="button" aria-pressed={id === i.id} onClick={() => setId(i.id)}
              className="flex w-full items-center gap-2 rounded-[var(--radius-sm)] px-3 py-2 text-left hover:bg-muted aria-pressed:bg-selected aria-pressed:text-selected-foreground">
              <CookingPot size={15} className="shrink-0 opacity-60" />
              <b className="min-w-0 flex-1 truncate">{i.name}</b>
              <small className="shrink-0 tabular-nums opacity-75">{qtyText(i.stock)} {i.unit} in the store</small>
            </button>
          </li>
        ))}
      </ul>
    </CounterPage>
  )
}

function Send({ item, onDone }: { item: KitchenItem; onDone: () => void }) {
  const qc = useQueryClient()
  const [qty, setQty] = useState('')
  const [busy, setBusy] = useState(false)
  const over = num(qty) > num(item.stock)
  async function send(e: { preventDefault(): void }) {
    e.preventDefault()
    if (!(num(qty) > 0) || over) return
    setBusy(true)
    try {
      await api(`/till/stock/${item.id}/to-shelf`, { json: { quantity: qty } })
      toast.success(`${qtyText(qty)} ${item.unit} ${item.name} went to the kitchen`)
      refreshFood(qc)
      onDone()
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }
  return (
    <form onSubmit={send} autoComplete="off" className="flex flex-col gap-4 p-5">
      <div>
        <h2 className="font-display text-xl font-bold">{item.name}</h2>
        <p className="text-[13px] text-muted-foreground tabular-nums">{qtyText(item.stock)} {item.unit} in the store</p>
      </div>
      <label className="flex flex-col gap-1.5 text-[13px] font-semibold text-muted-foreground">
        How much goes to the kitchen ({item.unit})
        <input autoFocus aria-label="Quantity to the kitchen" inputMode="decimal" value={qty}
          onChange={(e) => setQty(e.target.value.replace(/[^\d.]/g, ''))} className={cn(FIELD, 'h-12 text-lg tabular-nums')} />
      </label>
      {over && <p role="alert" className="text-[13px] font-semibold text-danger">That's more than the store holds.</p>}
      <Button size="lg" type="submit" disabled={busy || !(num(qty) > 0) || over} className="h-12 text-[15px]">Send to the kitchen</Button>
    </form>
  )
}
