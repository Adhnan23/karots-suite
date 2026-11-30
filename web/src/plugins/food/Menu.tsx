import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { ArrowLeftRight, Plus, Undo2 } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import { DataList } from '@/components/admin/DataList'
import { SURFACE } from '@/components/admin/PageHead'
import { Button } from '@/components/ui/button'
import { configQuery, errMsg } from '@/features/till/api'
import { money, num } from '@/lib/money'
import { cn } from '@/lib/utils'
import { menuQuery, refreshFood, settingsQuery, swapsQuery, type Dish } from './api'
import { DishSheet } from './DishSheet'
import { SwapSheet } from './SwapSheet'
import { kitchenUnit, toKitchen } from './units'

/** Food → Menu: the dishes, each a name and a price (FOOD-14). With Detailed kitchen
 * on: their recipes in kitchen units, cost and profit a plate, and Swap (FOOD-12, FOOD-13). */
export function Menu() {
  const sym = useSuspenseQuery(configQuery).data.symbol
  const data = useQuery(menuQuery).data
  const detailed = !!useQuery(settingsQuery).data?.detailed
  const [open, setOpen] = useState<Dish | 'new' | null>(null)
  const [swap, setSwap] = useState(false)
  const dishes = data?.dishes ?? []
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap gap-2">
        <Button className="h-10 gap-1.5 px-4 font-bold" disabled={!data} onClick={() => setOpen('new')}><Plus size={16} /> New dish</Button>
        {detailed && <Button variant="outline" className="h-10 gap-1.5 px-4 font-bold" disabled={!data} onClick={() => setSwap(true)}><ArrowLeftRight size={16} /> Swap an ingredient</Button>}
      </div>
      {detailed && <Swaps />}
      <DataList label="Dishes" rows={dishes} rowKey={(d) => d.id} onRow={(d) => setOpen(d)}
        empty={<p className="p-6 text-center text-faint">No dishes yet. New dish adds one: a name and a price.</p>}
        columns={[
          { key: 'name', header: 'Dish', cell: (d) => <span className="flex flex-col"><b>{d.name}</b><small className="text-faint">{d.category}</small></span> },
          ...(detailed ? [{ key: 'uses', header: 'Uses', wide: true, cell: (d: Dish) => <Uses d={d} /> }] : []),
          { key: 'price', header: 'Price', num: true, cell: (d) => money(sym, d.price) },
          ...(detailed ? [
            { key: 'cost', header: 'Cost a plate', num: true, cell: (d: Dish) => d.lines.length ? money(sym, d.cost) : <span className="text-faint">no recipe</span> },
            { key: 'profit', header: 'Profit a plate', num: true, cell: (d: Dish) => <Profit sym={sym} d={d} /> },
          ] : []),
        ]} />
      {open && data && <DishSheet dish={open === 'new' ? null : open} menu={data} detailed={detailed} onClose={() => setOpen(null)} />}
      {swap && data && <SwapSheet menu={data} onClose={() => setSwap(false)} />}
    </div>
  )
}

function Uses({ d }: { d: Dish }) {
  if (!d.lines.length) return <span className="text-faint">—</span>
  return (
    <span className="text-[13px] text-muted-foreground">
      {d.lines.map((l) => l.yield ? `${l.name} (1 makes ${l.amount})` : `${l.name} ${toKitchen(l.amount, l.unit)} ${kitchenUnit(l.unit).label}`).join(' · ')}
    </span>
  )
}

/** Red when the plate earns under a third of its price: thin for a kitchen. */
function Profit({ sym, d }: { sym: string; d: Dish }) {
  if (!d.lines.length) return <span className="text-faint">—</span>
  const p = num(d.price) - num(d.cost)
  const thin = num(d.price) > 0 && p / num(d.price) < 1 / 3
  return <span className={cn('font-semibold', thin && 'text-danger')}>{money(sym, p)}</span>
}

/** Swaps not yet swapped back, each with Swap back. */
function Swaps() {
  const qc = useQueryClient()
  const swaps = useQuery(swapsQuery).data ?? []
  const [busy, setBusy] = useState(false)
  if (!swaps.length) return null
  async function back(id: number, name: string) {
    setBusy(true)
    try {
      await api(`/x/food/menu/swaps/${id}/back`, { method: 'POST' })
      toast.success(`${name} is back in its dishes`)
      refreshFood(qc)
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }
  return (
    <section aria-label="Swapped ingredients" className={cn(SURFACE, 'flex flex-col gap-2 px-4 py-3')}>
      {swaps.map((s) => (
        <div key={s.id} className="flex flex-wrap items-center gap-2 text-[14px]">
          <ArrowLeftRight size={15} className="text-muted-foreground" />
          <span className="min-w-0 flex-1"><b>{s.toName}</b> in place of <b>{s.fromName}</b>
            <span className="text-faint"> · {s.dishes} {s.dishes === 1 ? 'dish' : 'dishes'}{num(s.factor) !== 1 && ` · ×${Number(num(s.factor).toFixed(4))}`}</span></span>
          <Button size="sm" variant="outline" disabled={busy} onClick={() => void back(s.id, s.fromName)}><Undo2 size={14} /> Swap back</Button>
        </div>
      ))}
    </section>
  )
}
