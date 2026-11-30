import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import { Field, INPUT } from '@/components/admin/fields'
import { FormSheet } from '@/components/admin/FormSheet'
import { errMsg } from '@/features/till/api'
import { num } from '@/lib/money'
import { cn } from '@/lib/utils'
import { refreshFood, type Menu } from './api'
import { kitchenUnit, toKitchen } from './units'

/** Swap an ingredient (FOOD-13): B in place of A in the dishes picked, at A's amount × a factor. */
export function SwapSheet({ menu, onClose }: { menu: Menu; onClose: () => void }) {
  const qc = useQueryClient()
  const used = menu.ingredients.filter((i) => menu.dishes.some((d) => d.lines.some((l) => l.productId === i.id && !l.yield)))
  const [from, setFrom] = useState(used[0]?.id ?? 0)
  const [to, setTo] = useState(0)
  const [pct, setPct] = useState('100')
  const dishes = menu.dishes.filter((d) => d.lines.some((l) => l.productId === from))
  const [off, setOff] = useState<number[]>([])
  const [busy, setBusy] = useState(false)
  const a = menu.ingredients.find((i) => i.id === from)
  const b = menu.ingredients.find((i) => i.id === to)
  const factor = num(pct) / 100

  async function save() {
    if (!a || !b) return void toast.error('Pick both ingredients')
    const picked = dishes.filter((d) => !off.includes(d.id)).map((d) => d.id)
    if (!picked.length) return void toast.error('Pick at least one dish')
    if (!(factor > 0)) return void toast.error('The amount is above 0%')
    setBusy(true)
    try {
      const r = await api<{ dishes: number }>('/x/food/menu/swap', { json: { from, to, factor: String(factor), dishIds: picked } })
      toast.success(`${b.name} in place of ${a.name} in ${r.dishes} ${r.dishes === 1 ? 'dish' : 'dishes'}`)
      refreshFood(qc)
      onClose()
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <FormSheet open onOpenChange={(o) => !o && onClose()} title="Swap an ingredient" submit="Swap" busy={busy} onSubmit={() => void save()}>
      <p className="text-[13px] text-muted-foreground">The usual one ran out? Use another in its place, then Swap back when it's in again.
        Different brands of the same thing don't need a swap: buy them into one ingredient.</p>
      <Field label="Replace">
        <select aria-label="Ingredient to replace" value={from} onChange={(e) => { setFrom(Number(e.target.value)); setOff([]) }} className={cn(INPUT, 'appearance-auto')}>
          {used.map((i) => <option key={i.id} value={i.id}>{i.name}</option>)}
        </select>
      </Field>
      <Field label="With">
        <select aria-label="Ingredient to use" value={to} onChange={(e) => setTo(Number(e.target.value))} className={cn(INPUT, 'appearance-auto')}>
          <option value={0} disabled>Pick one…</option>
          {menu.ingredients.filter((i) => i.id !== from).map((i) => <option key={i.id} value={i.id}>{i.name} ({i.unit})</option>)}
        </select>
      </Field>
      <Field label="Amount" hint="100% = the same amount; 125% = a quarter more.">
        <label className="flex items-center gap-1.5"><input aria-label="Amount percent" inputMode="decimal" value={pct} onChange={(e) => setPct(e.target.value.replace(/[^\d.]/g, ''))} className={cn(INPUT, 'w-24 text-right tabular-nums')} />%</label>
      </Field>
      {b && a && a.unit !== b.unit && <p className="text-[13px] font-semibold text-danger">{a.name} is in {a.unit} and {b.name} in {b.unit}: check the amount.</p>}
      <fieldset className="flex flex-col gap-1.5">
        <legend className="mb-1 text-[13px] font-semibold text-muted-foreground">In these dishes</legend>
        {dishes.map((d) => {
          const l = d.lines.find((x) => x.productId === from)!
          const ku = kitchenUnit(l.unit)
          return (
            <label key={d.id} className="flex items-center gap-2 text-[14px]">
              <input type="checkbox" className="size-4 accent-[var(--brand)]" checked={!off.includes(d.id)}
                onChange={(e) => setOff((o) => (e.target.checked ? o.filter((x) => x !== d.id) : [...o, d.id]))} />
              <span className="min-w-0 flex-1 truncate">{d.name}</span>
              <small className="tabular-nums text-faint">{toKitchen(l.amount, l.unit)} {ku.label}{b && factor > 0 && ` → ${Number((num(toKitchen(l.amount, l.unit)) * factor).toFixed(3))} ${kitchenUnit(b.unit).label}`}</small>
            </label>
          )
        })}
      </fieldset>
    </FormSheet>
  )
}
