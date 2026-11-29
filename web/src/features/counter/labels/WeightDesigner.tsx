import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { Printer } from 'lucide-react'
import { useRef, useState } from 'react'
import { toast } from 'sonner'
import { api, ApiError } from '@/api/client'
import type { DetailRow, LabelRequest, Lot, TillProduct } from '@/api/types.gen'
import { Button } from '@/components/ui/button'
import { LabelView } from '@/features/print/labels/LabelView'
import { printLabel } from '@/features/print/labels/print'
import { toWeightLabel } from '@/features/print/labels/weight'
import { encodeWeight } from '@/features/print/labels/weightCode'
import { configQuery, errMsg } from '@/features/till/api'
import { lotWarned } from '@/features/till/cart/lines'
import { FIELD } from '@/features/till/ui'
import { num, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { BatchPick } from './BatchPick'
import { ClassicLabelPreview } from './LabelPreview'
import { saveSlot, slotDefault, slotOptions, slotValue, weightSizes } from './slots'

const LABEL = 'flex flex-col gap-1.5 text-[13px] font-semibold text-muted-foreground'
const CHIP = 'rounded-pill border border-border px-3 py-1.5 text-[13px] font-semibold text-foreground aria-pressed:border-brand aria-pressed:bg-brand aria-pressed:text-brand-foreground'

export type Printed = { name: string; weight: string; at: Date }

/** A print that never reached the server: nothing was printed, and nothing waits to print later. */
export const NO_PC = "The PC can't be reached — nothing was printed"

/** A weight sticker run for one bag (LBL-1, LBL-2): the batch picked once, then
 * weigh → type → Print → next; the weight box clears and keeps focus. */
export function WeightDesigner({ p, sym, defSize, path = '/till/labels', onPrinted, onFail }: {
  p: TillProduct
  sym: string
  defSize: string
  path?: string
  onPrinted?: (row: Printed) => void
  onFail?: (err: unknown) => void // default: a toast
}) {
  const cfg = useSuspenseQuery(configQuery).data
  const lots = useQuery({ queryKey: ['till', 'lots', p.id], queryFn: () => api<Lot[]>(`/till/products/${p.id}/lots`) }).data ?? []
  const fields = useQuery({ queryKey: ['till', 'label-fields', p.id], queryFn: () => api<DetailRow[]>(`/till/products/${p.id}/label-fields`) }).data ?? []
  const [batch, setBatch] = useState(0)
  // The one sold first by default — never an expired or recalled one while a good one is in stock.
  const lot = lots.find((l) => l.batchId === batch) ?? lots.find((l) => !lotWarned(l)) ?? lots[0]
  const [where, setWhere] = useState(() => slotDefault('weight', 'bottom'))
  const [otherKey, setOtherKey] = useState(() => slotDefault('weightOther', 'name'))
  const [weight, setWeight] = useState('')
  const [count, setCount] = useState(1)
  const sizes = weightSizes(defSize)
  const [size, setSize] = useState(sizes[0] ?? '50x25')
  const [busy, setBusy] = useState(false)
  const box = useRef<HTMLInputElement>(null)

  const options = slotOptions(p.name, null, fields, { shop: cfg.shop.name, today: new Date().toLocaleDateString('en-CA'), expiry: p.hasExpiry ? lot?.expiryDate ?? '' : null })
  const qty = num(weight)
  const ok = weight.trim() !== '' && Math.round(qty * 1000) >= 1 && qty <= 999.999
  const text = `${(ok ? qty : 0).toFixed(3)} ${p.unitAbbr}`
  // LBL-7: the scale is right, the count may not be — warn, never refuse.
  const left = lot ? num(lot.qtyRemaining) : num(p.stockQty)
  const over = ok && qty > left + 1e-9
    ? `More than ${lot ? 'this batch has left' : 'the stock shows'} (${qtyText(left)} ${p.unitAbbr}). It still prints; the till sells the bag whole.` : ''
  const code = encodeWeight({ productId: p.id, batchId: lot?.batchId ?? 0, qty: ok ? qty : 0.001 })
  const other = { key: otherKey, value: slotValue(options, otherKey) }
  const top = where === 'top'
  const req: LabelRequest = {
    productId: p.id, code, format: 'CODE128', count, size,
    top: top ? text : other.value, topKey: top ? 'weight' : other.key,
    bottom: top ? other.value : text, bottomKey: top ? other.key : 'weight',
  }

  async function print() {
    if (!ok) return
    setBusy(true)
    try {
      await printLabel({ kind: 'weight', data: toWeightLabel(req, top, cfg), size, count, classic: { path, body: req } })
      onPrinted?.({ name: p.name, weight: text, at: new Date() })
      toast.success(`${p.name} · ${text}`)
      setWeight('')
    } catch (err) {
      if (onFail) onFail(err)
      else toast.error(err instanceof ApiError ? errMsg(err) : NO_PC)
    } finally {
      setBusy(false)
      box.current?.focus()
    }
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="rounded-[var(--radius-sm)] bg-muted py-5">
        <LabelView kind="weight" data={toWeightLabel(req, top, cfg)} size={size} classic={<ClassicLabelPreview req={req} />} />
      </div>
      {lots.length > 1 && <label className={LABEL}>Batch<BatchPick lots={lots} value={lot?.batchId ?? 0} onChange={setBatch} sym={sym} /></label>}
      <form className={LABEL} onSubmit={(e) => { e.preventDefault(); void print() }}>
        <label htmlFor={`weigh-${p.id}`}>Weight ({p.unitAbbr})</label>
        <input id={`weigh-${p.id}`} ref={box} autoFocus inputMode="decimal" autoComplete="off" placeholder="0.000" value={weight}
          onChange={(e) => setWeight(e.target.value.replace(/[^\d.]/g, ''))}
          className={cn(FIELD, 'h-16 text-center font-display text-3xl font-bold tabular-nums')} />
      </form>
      {over && <p role="status" className="-mt-2 text-[13px] font-semibold text-warning">{over}</p>}
      <div className="grid grid-cols-2 gap-3">
        <label className={LABEL}>Weight goes
          <select aria-label="Weight goes" value={where} onChange={(e) => { setWhere(e.target.value); saveSlot('weight', e.target.value) }} className={cn(FIELD, 'appearance-auto')}>
            <option value="top">Top</option>
            <option value="bottom">Bottom</option>
          </select>
        </label>
        <label className={LABEL}>Other text
          <select aria-label="Other text" value={options.some((o) => o.key === otherKey) ? otherKey : 'none'}
            onChange={(e) => { setOtherKey(e.target.value); saveSlot('weightOther', e.target.value) }} className={cn(FIELD, 'appearance-auto')}>
            {options.map((o) => <option key={o.key} value={o.key} disabled={o.disabled}>{o.label}{o.value && o.key !== 'none' ? ` — ${o.value}` : ''}</option>)}
          </select>
        </label>
      </div>
      <div className="flex flex-col gap-3 sm:grid sm:grid-cols-2">
        <label className={LABEL}>Copies
          <input aria-label="Copies" inputMode="numeric" value={count} onChange={(e) => setCount(Math.min(200, Number(e.target.value.replace(/\D/g, '')) || 1))}
            className={cn(FIELD, 'text-center tabular-nums')} />
        </label>
        <div className={LABEL}>
          Sticker size (mm)
          <div className="flex flex-wrap gap-1.5">
            {sizes.map((s) => <button key={s} type="button" aria-pressed={size === s} onClick={() => setSize(s)} className={CHIP}>{s.replace('x', ' × ')}</button>)}
          </div>
        </div>
      </div>
      {/* Pinned to the panel's foot (the panel pads 5): settings scroll, Print stays in reach. */}
      <div className="sticky bottom-0 -mx-5 -mb-5 border-t border-border bg-card px-5 py-3">
        <Button size="lg" onClick={() => void print()} disabled={busy || !ok} className="h-14 w-full text-base">
          <Printer size={18} /> {ok ? `Print ${text}${count > 1 ? ` × ${count}` : ''}` : 'Type the weight to print'}
        </Button>
      </div>
    </div>
  )
}
