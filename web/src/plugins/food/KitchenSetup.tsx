import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { Check, Snowflake, Store } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import { meQuery } from '@/api/session'
import { SURFACE } from '@/components/admin/PageHead'
import { Button } from '@/components/ui/button'
import { errMsg } from '@/features/till/api'
import { qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { kitchenQuery, refreshFood, settingsQuery, type Kind, type Settings } from './api'
import { CHIP } from './ui'

/** Food → Kitchen setup: a checklist that reads core (FOOD-10). Setting ingredients up
 * goes through core's freeze and not for sale; dishes get their recipes in Food → Menu. */
export function KitchenSetup() {
  const qc = useQueryClient()
  const admin = useQuery(meQuery).data?.user.role === 'admin'
  const k = useQuery(kitchenQuery).data
  const [busy, setBusy] = useState(false)
  if (!k) return null
  const loose = k.ingredients.filter((i) => !i.frozen || i.sold) // not counted by the store, or still on the till

  async function run(what: () => Promise<unknown>, ok: string) {
    setBusy(true)
    try {
      await what()
      toast.success(ok)
      refreshFood(qc)
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }
  // An ingredient: the store counts it (frozen) and the till never offers it (not for sale). Both are core's.
  const setUp = (ids: number[]) => run(async () => {
    const cold = ids.filter((id) => !k.ingredients.find((i) => i.id === id)?.frozen)
    if (cold.length) await api('/admin/stock/freeze', { json: { productIds: cold } })
    await api('/admin/products/not-for-sale', { json: { productIds: ids, notForSale: true } })
  }, `${ids.length} ${ids.length === 1 ? 'ingredient' : 'ingredients'} set up: the store counts them and the till doesn't offer them`)
  const market = () => run(async () => {
    const s = await api<{ id: number }>('/admin/suppliers', { json: { name: 'Market', contact: '', phone: '', address: '', creditDays: 0, expiryWarnDays: null, openingBalance: '0' } })
    const cur = await api<Settings>('/x/food/settings')
    await api('/x/food/settings', { method: 'PUT', json: { ...cur, marketSupplierId: s.id } })
  }, 'The Market supplier is ready for market buys')

  return (
    <div className="flex flex-col gap-3">
      <Step done={loose.length === 0} title="Ingredients are set up"
        sub={loose.length ? 'The store counts them, what goes to the kitchen is put out, and the till never offers them. Sales cost them by the recipes.' : `All ${k.ingredients.length} recipe ingredients are set up.`}
        action={admin && loose.length > 1 && <Button disabled={busy} onClick={() => void setUp(loose.map((i) => i.id))}>Set up all {loose.length}</Button>}>
        {loose.map((i) => (
          <li key={i.id} className="flex items-center gap-2">
            <span className="min-w-0 flex-1 truncate">{i.name}</span>
            <small className="tabular-nums text-faint">{qtyText(i.stock)} {i.unit}</small>
            {admin && <Button size="sm" variant="outline" disabled={busy} onClick={() => void setUp([i.id])}><Snowflake size={14} /> Set up</Button>}
          </li>
        ))}
      </Step>
      <Step done={k.noRecipe.length === 0} title="Every dish has its recipe"
        sub={k.noRecipe.length ? 'A dish sold with no recipe uses nothing on paper. Give it its recipe in the Menu (tea or a fee can stay as it is).' : 'Every dish has a recipe.'}
        action={k.noRecipe.length > 0 && <Button variant="outline" asChild><Link to="/admin/x/$key/$" params={{ key: 'food', _splat: 'menu' }}>Open the Menu</Link></Button>}>
        {k.noRecipe.map((i) => <li key={i.id} className="truncate">{i.name}</li>)}
      </Step>
      <Step done={k.marketSupplierId > 0} title="A Market supplier for market buys"
        sub={k.marketSupplierId ? 'Market buys at the till go to it, paid now.' : 'Things bought at the market are booked to one supplier called Market.'}
        action={admin && !k.marketSupplierId && <Button disabled={busy} onClick={() => void market()}><Store size={16} /> Make it</Button>} />
      {admin && <Prefs />}
    </div>
  )
}

function Step({ done, title, sub, action, children }: { done: boolean; title: string; sub: string; action?: ReactNode; children?: ReactNode }) {
  return (
    <section className={cn(SURFACE, 'flex flex-col gap-2 px-4 py-3')}>
      <div className="flex flex-wrap items-start gap-3">
        <span className={cn('mt-0.5 grid size-6 shrink-0 place-items-center rounded-pill border', done ? 'border-success bg-success text-background' : 'border-border')}>
          {done && <Check size={14} strokeWidth={3} />}
        </span>
        <div className="min-w-0 flex-1">
          <h2 className="font-bold">{title}</h2>
          <p className="text-[13px] text-muted-foreground">{sub}</p>
        </div>
        {action}
      </div>
      {children && <ul className="ml-9 flex max-h-64 flex-col gap-1.5 overflow-auto text-[14px]">{children}</ul>}
    </section>
  )
}

/** Food's own two settings: the review kind it opens on and the tolerance learning allows. */
function Prefs() {
  const qc = useQueryClient()
  const s = useQuery(settingsQuery).data
  const [tol, setTol] = useState<string | null>(null)
  if (!s) return null
  const pct = tol ?? String(Math.round(Number(s.toleranceRatio) * 1000) / 10)
  async function save(next: Partial<Settings>) {
    try {
      await api('/x/food/settings', { method: 'PUT', json: { ...s, ...next } })
      setTol(null)
      refreshFood(qc)
    } catch (err) {
      toast.error(errMsg(err))
    }
  }
  return (
    <section className={cn(SURFACE, 'flex flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3 text-[13px]')}>
      <span className="flex items-center gap-2">
        <span className="font-semibold text-muted-foreground">Review by</span>
        {(['week', 'month'] as Kind[]).map((x) => (
          <button key={x} type="button" aria-pressed={s.reviewKind === x} className={CHIP} onClick={() => void save({ reviewKind: x })}>{x === 'week' ? 'Week' : 'Month'}</button>
        ))}
      </span>
      <label className="flex items-center gap-2">
        <span className="font-semibold text-muted-foreground">Suggest a recipe change past</span>
        <input aria-label="Tolerance percent" inputMode="decimal" value={pct} onChange={(e) => setTol(e.target.value.replace(/[^\d.]/g, ''))}
          onBlur={() => tol !== null && void save({ toleranceRatio: String(Number(tol) / 100) })}
          className="h-9 w-16 rounded-[var(--radius-sm)] border border-input bg-background px-2 text-right tabular-nums" />%
      </label>
    </section>
  )
}
