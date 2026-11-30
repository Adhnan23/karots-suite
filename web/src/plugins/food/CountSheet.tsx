import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import { Field, INPUT } from '@/components/admin/fields'
import { FormSheet } from '@/components/admin/FormSheet'
import { errMsg } from '@/features/till/api'
import { num } from '@/lib/money'
import { cn } from '@/lib/utils'
import { countQuery, refreshFood } from './api'
import { today } from './period'

const FIRST = 10

/** Count what's left (FOOD-15): the kitchen's dearest items first; the ones left blank
 * count as none left. Saving the same day again replaces that day's count. */
export function CountSheet({ day: start, onClose }: { day: string; onClose: () => void }) {
  const qc = useQueryClient()
  const [day, setDay] = useState(start > today() ? today() : start)
  const items = useQuery(countQuery(day)).data
  const [qty, setQty] = useState<Record<number, string>>({})
  const [all, setAll] = useState(false)
  const [busy, setBusy] = useState(false)
  const val = (id: number, saved: string) => qty[id] ?? saved
  const shown = all ? items ?? [] : (items ?? []).slice(0, FIRST)

  async function save() {
    if (!items) return
    const lines = items.map((i) => ({ productId: i.id, qty: val(i.id, i.qty) })).filter((l) => l.qty.trim() !== '')
    setBusy(true)
    try {
      await api('/x/food/counts', { json: { day, lines } })
      toast.success(`What's left on ${day} is kept`)
      refreshFood(qc)
      onClose()
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <FormSheet open onOpenChange={(o) => !o && onClose()} title="Count what's left" submit="Save the count" busy={busy} onSubmit={() => void save()}>
      <p className="text-[13px] text-muted-foreground">At the end of a week or month, count the dear things still in the kitchen. Food then works out what was really used.
        Nothing in the shop's stock changes.</p>
      <Field label="Left at the end of">
        <input type="date" aria-label="Count day" value={day} max={today()} onChange={(e) => { setDay(e.target.value); setQty({}) }} className={cn(INPUT, 'w-[170px]')} />
      </Field>
      {items && !items.length && <p className="text-[13px] text-faint">No kitchen items yet: what you buy with Kitchen buy becomes one.</p>}
      <ul aria-label="Kitchen items" className="flex flex-col gap-1.5">
        {shown.map((i) => (
          <li key={i.id} className="flex items-center gap-2">
            <span className="min-w-0 flex-1 truncate text-[14px]">{i.name}</span>
            <input aria-label={`Left of ${i.name}`} inputMode="decimal" placeholder="—" value={val(i.id, i.qty)}
              onChange={(e) => setQty((q) => ({ ...q, [i.id]: e.target.value.replace(/[^\d.]/g, '') }))} className={cn(INPUT, 'h-9 w-24 text-right tabular-nums')} />
            <span className="w-8 text-[13px] text-muted-foreground">{i.unit}</span>
          </li>
        ))}
      </ul>
      {items && items.length > FIRST && (
        <button type="button" onClick={() => setAll(!all)} className="self-start text-[13px] font-semibold text-brand">
          {all ? 'Only the dearest' : `Show all ${items.length} (the first ${FIRST} are the dearest)`}
        </button>
      )}
      {items && items.some((i) => num(val(i.id, i.qty)) > 0) && <p className="text-[12px] text-faint">Left blank = none left.</p>}
    </FormSheet>
  )
}
