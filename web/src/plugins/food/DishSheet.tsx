import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { Plus, X } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import { Field, INPUT } from '@/components/admin/fields'
import { FormSheet } from '@/components/admin/FormSheet'
import { Button } from '@/components/ui/button'
import { categoriesQuery } from '@/features/admin/categories/queries'
import { unitsQuery } from '@/features/admin/units/UnitsPage'
import { configQuery, errMsg } from '@/features/till/api'
import { money, num } from '@/lib/money'
import { cn } from '@/lib/utils'
import { refreshFood, type Dish, type Ingredient, type Menu } from './api'
import { kitchenUnit, toKitchen, toStored } from './units'

type Row = {
  key: number
  productId: number // 0 = a new ingredient
  name: string
  unit: string // the ingredient's unit abbreviation (a new one: its picked unit's)
  cost: string // per unit
  amount: string // in kitchen units (g, ml, pcs)
  unitId?: number // a new ingredient's unit
}

let seq = 0
const fromDish = (d: Dish | null): Row[] => (d?.lines ?? []).map((l) => ({ key: ++seq, productId: l.productId, name: l.name, unit: l.unit, cost: l.cost, amount: toKitchen(l.amount, l.unit) }))

/** New dish / edit a dish (FOOD-12): saved with its recipe, and any new ingredient, in one step. */
export function DishSheet({ dish, menu, detailed, onClose }: { dish: Dish | null; menu: Menu; detailed: boolean; onClose: () => void }) {
  const qc = useQueryClient()
  const sym = useSuspenseQuery(configQuery).data.symbol
  const cats = useQuery(categoriesQuery).data ?? []
  const units = useQuery(unitsQuery).data ?? []
  const [name, setName] = useState(dish?.name ?? '')
  const [price, setPrice] = useState(dish ? String(num(dish.price)) : '')
  const [cat, setCat] = useState(dish?.categoryId ?? 0)
  const [rows, setRows] = useState<Row[]>(() => fromDish(dish))
  const [newCat, setNewCat] = useState(0)
  const [busy, setBusy] = useState(false)
  const dishCat = cat || cats.find((c) => c.name.toLowerCase() === 'menu')?.id || cats[0]?.id || 0
  const ingCat = newCat || cats.find((c) => c.name.toLowerCase() === 'kitchen')?.id || dishCat
  const cost = rows.reduce((t, r) => t + num(toStored(r.amount, r.unit)) * num(r.cost), 0)
  const profit = num(price) - cost
  const set = (key: number, p: Partial<Row>) => setRows((rs) => rs.map((r) => (r.key === key ? { ...r, ...p } : r)))

  async function save() {
    if (!name.trim()) return void toast.error('Give the dish a name')
    if (rows.some((r) => !r.name.trim() || !(num(r.amount) > 0))) return void toast.error('Each ingredient needs a name and an amount')
    if (rows.some((r) => !r.productId && !r.unitId)) return void toast.error('Pick a unit for each new ingredient')
    setBusy(true)
    try {
      const body = {
        name: name.trim(), price: price || '0', categoryId: dishCat,
        lines: rows.map((r) => r.productId
          ? { productId: r.productId, amount: toStored(r.amount, r.unit) }
          : { productId: 0, amount: toStored(r.amount, r.unit), new: { name: r.name.trim(), unitId: r.unitId, categoryId: ingCat, cost: r.cost || '0' } }),
      }
      await api(dish ? `/x/food/menu/${dish.id}` : '/x/food/menu', { method: dish ? 'PUT' : 'POST', json: body })
      toast.success(`${name.trim()} saved with its recipe`)
      refreshFood(qc)
      onClose()
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }

  const fresh = rows.some((r) => !r.productId)
  return (
    <FormSheet open onOpenChange={(o) => !o && onClose()} title={dish ? `Edit ${dish.name}` : 'New dish'} submit="Save dish" busy={busy} onSubmit={() => void save()} wide>
      {dish && !dish.editable && detailed ? (
        <p className="text-[13px] text-muted-foreground">This dish has a "one makes n" line. Edit it in Services.</p>
      ) : (
        <>
          <div className="grid gap-3 md:grid-cols-[1fr_140px_200px]">
            <Field label="Dish"><input autoFocus aria-label="Dish name" value={name} onChange={(e) => setName(e.target.value)} placeholder="Chicken kottu" className={INPUT} /></Field>
            <Field label={`Price (${sym})`}><input aria-label="Dish price" inputMode="decimal" value={price} onChange={(e) => setPrice(e.target.value.replace(/[^\d.]/g, ''))} className={cn(INPUT, 'text-right tabular-nums')} /></Field>
            <Field label="Category">
              <select aria-label="Dish category" value={dishCat} onChange={(e) => setCat(Number(e.target.value))} className={cn(INPUT, 'appearance-auto')}>
                {cats.map((c) => <option key={c.id} value={c.id}>{'· '.repeat(c.depth)}{c.name}</option>)}
              </select>
            </Field>
          </div>
          {!detailed ? (dish?.lines.length ? <p className="text-[13px] text-muted-foreground">Its recipe stays as it is (switch on Detailed kitchen in Kitchen setup to change it).</p> : null) : <>
          <div className="flex flex-col gap-2">
            <b className="text-[13px] text-muted-foreground">One plate uses</b>
            {rows.map((r) => <Line key={r.key} r={r} sym={sym} menu={menu} units={units} taken={rows.map((x) => x.productId)} set={(p) => set(r.key, p)} remove={() => setRows((rs) => rs.filter((x) => x.key !== r.key))} />)}
            <Button type="button" variant="outline" className="self-start" onClick={() => setRows((rs) => [...rs, { key: ++seq, productId: 0, name: '', unit: '', cost: '', amount: '' }])}><Plus size={15} /> Add an ingredient</Button>
          </div>
          {fresh && (
            <Field label="New ingredients go in">
              <select aria-label="New ingredients' category" value={ingCat} onChange={(e) => setNewCat(Number(e.target.value))} className={cn(INPUT, 'appearance-auto max-w-[260px]')}>
                {cats.map((c) => <option key={c.id} value={c.id}>{'· '.repeat(c.depth)}{c.name}</option>)}
              </select>
            </Field>
          )}
          <p className="flex flex-wrap justify-between gap-2 rounded-[var(--radius-sm)] bg-muted px-3 py-2.5 text-[14px] tabular-nums">
            <span>Cost a plate <b>{money(sym, cost)}</b></span>
            <span>Profit a plate <b className={cn(num(price) > 0 && profit / num(price) < 1 / 3 && 'text-danger')}>{money(sym, profit)}</b></span>
          </p>
          <p className="text-[12px] text-faint">New ingredients are counted in the store and never offered at the till.</p>
          </>}
        </>
      )}
    </FormSheet>
  )
}

/** One ingredient: pick one by typing (or make it new), then the amount in kitchen units. */
function Line({ r, sym, menu, units, taken, set, remove }: {
  r: Row; sym: string; menu: Menu; units: { id: number; abbreviation: string; name: string }[]; taken: number[]
  set: (p: Partial<Row>) => void; remove: () => void
}) {
  const [q, setQ] = useState(r.name)
  const [open, setOpen] = useState(!r.name)
  const hits = q.trim() ? menu.ingredients.filter((i) => !taken.includes(i.id) && i.name.toLowerCase().includes(q.trim().toLowerCase())).slice(0, 8) : []
  const pick = (i: Ingredient) => { set({ productId: i.id, name: i.name, unit: i.unit, cost: i.cost, unitId: undefined }); setQ(i.name); setOpen(false) }
  const ku = kitchenUnit(r.unit)
  return (
    <div className="flex flex-col gap-1.5 rounded-[var(--radius-sm)] bg-muted p-2">
      <div className="flex flex-wrap items-center gap-2">
        <div className="relative min-w-[180px] flex-1">
          <input aria-label="Ingredient" placeholder="Type an ingredient" value={q} onFocus={() => setOpen(true)}
            onChange={(e) => { setQ(e.target.value); setOpen(true); set(r.productId ? { productId: 0, name: e.target.value, unit: '', cost: '' } : { name: e.target.value }) }}
            className={cn(INPUT, 'w-full')} />
          {open && q.trim() && (
            <ul role="listbox" aria-label="Ingredients found" className="absolute inset-x-0 top-full z-20 mt-1 flex flex-col rounded-[var(--radius-sm)] border border-border bg-popover p-1 shadow-(--shadow)">
              {hits.map((i) => (
                <li key={i.id}>
                  <button type="button" role="option" aria-selected={false} onClick={() => pick(i)} className="flex w-full justify-between gap-3 rounded-[var(--radius-sm)] px-2.5 py-1.5 text-left text-[13px] hover:bg-muted">
                    <span className="truncate">{i.name}</span><small className="shrink-0 tabular-nums text-faint">{money(sym, i.cost)} / {i.unit}</small>
                  </button>
                </li>
              ))}
              {!hits.some((i) => i.name.toLowerCase() === q.trim().toLowerCase()) && (
                <li><button type="button" role="option" aria-selected={false} onClick={() => setOpen(false)} className="flex w-full items-center gap-1.5 rounded-[var(--radius-sm)] px-2.5 py-1.5 text-left text-[13px] font-semibold text-brand hover:bg-muted">
                  <Plus size={14} /> New ingredient “{q.trim()}”</button></li>
              )}
            </ul>
          )}
        </div>
        <label className="flex items-center gap-1.5">
          <input aria-label={`Amount of ${r.name || 'the ingredient'}`} inputMode="decimal" placeholder="0" value={r.amount}
            onChange={(e) => set({ amount: e.target.value.replace(/[^\d.]/g, '') })} className={cn(INPUT, 'w-24 text-right tabular-nums')} />
          <span className="w-8 text-[13px] text-muted-foreground">{r.unit ? ku.label : ''}</span>
        </label>
        <button type="button" aria-label={`Remove ${r.name || 'this line'}`} onClick={remove} className="text-faint hover:text-danger"><X size={16} /></button>
      </div>
      {!r.productId && r.name.trim() && !open && (
        <div className="flex flex-wrap items-center gap-2 text-[13px]">
          <span className="font-semibold text-brand">New:</span>
          <select aria-label={`Unit of ${r.name}`} value={r.unitId ?? 0} onChange={(e) => { const u = units.find((x) => x.id === Number(e.target.value)); set({ unitId: u?.id, unit: u?.abbreviation ?? '' }) }}
            className={cn(INPUT, 'appearance-auto h-9 w-[150px]')}>
            <option value={0} disabled>Bought by…</option>
            {units.map((u) => <option key={u.id} value={u.id}>{u.name} ({u.abbreviation})</option>)}
          </select>
          <label className="flex items-center gap-1.5 text-muted-foreground">Cost {sym}
            <input aria-label={`Cost of ${r.name}`} inputMode="decimal" placeholder="0" value={r.cost} onChange={(e) => set({ cost: e.target.value.replace(/[^\d.]/g, '') })}
              className={cn(INPUT, 'h-9 w-24 text-right tabular-nums')} />
            {r.unit && <span>per {r.unit}</span>}
          </label>
        </div>
      )}
    </div>
  )
}
