import { useQuery } from '@tanstack/react-query'
import { X } from 'lucide-react'
import type { KeyboardEvent } from 'react'
import { INPUT } from '@/components/admin/fields'
import { productFormQuery } from '@/features/admin/products/queries'
import { cn } from '@/lib/utils'

/** One value: id 0 = new (not saved yet); a price "" = it sets none (VAR-5, 6). */
export type ValueRow = { id: number; text: string; price: string; whole: string; cost: string }
type Money = 'price' | 'whole' | 'cost'

const same = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase()
const blankRow: ValueRow = { id: 0, text: '', price: '', whole: '', cost: '' }

/** What an empty box sells at: the family's price, an earlier level's ("as Size"), or a parent's. */
export type Inherit = { price: string; whole: string; cost: string }

/** A level's values, one row each: the name, its own price, wholesale and cost
 * (all optional; wholesale hides when the shop hides it on the product form), ×.
 * The blank row at the end becomes a value as you type; Enter jumps to the next
 * row. A value named twice is marked (VAR-1). */
export function ValueRows({ label, rows, onChange, inherit }: { label: string; rows: ValueRow[]; onChange: (rows: ValueRow[]) => void; inherit?: Inherit }) {
  const pf = useQuery(productFormQuery).data
  const cols: [Money, string][] = [['cost', 'cost'], ['price', 'price'], ['whole', 'wholesale']] // cost first, like the product form
  const shown = cols.filter(([k]) => k !== 'whole' || !pf?.hidden.includes('wholesale') || rows.some((r) => r.whole))
  const all = [...rows, blankRow] // the blank row, same key as the row it becomes
  const set = (i: number, patch: Partial<ValueRow>) =>
    onChange(i < rows.length ? rows.map((r, j) => (j === i ? { ...r, ...patch } : r)) : [...rows, { ...blankRow, ...patch }])
  const next = (e: KeyboardEvent<HTMLInputElement>, i: number) => {
    if (e.key !== 'Enter') return
    e.preventDefault()
    e.currentTarget.closest('[data-rows]')?.querySelectorAll<HTMLInputElement>('input[data-value]')[i + 1]?.focus()
  }
  return (
    <ol data-rows aria-label={label} className="flex flex-col gap-1.5">
      <li aria-hidden className="hidden gap-1.5 px-1 text-[11.5px] font-semibold text-faint sm:flex">
        <span className="flex-1">Value</span>
        {shown.map(([k, t]) => <span key={k} className="w-24 text-right capitalize">{t}</span>)}
        <span className="w-8" />
      </li>
      {all.map((r, i) => {
        const twice = !!r.text.trim() && rows.some((o, j) => j !== i && same(o.text, r.text))
        const blank = i === rows.length
        const look = cn(INPUT, 'h-10', blank && 'border-dashed bg-transparent')
        return (
          <li key={i} className="flex flex-wrap items-center gap-1.5 sm:flex-nowrap">
            <input data-value aria-label={blank ? `Add to ${label}` : `${label}: ${r.text}`} placeholder={blank ? (rows.length ? 'Add a value' : 'First value') : ''}
              value={r.text} onChange={(e) => set(i, { text: e.target.value })} onKeyDown={(e) => next(e, i)}
              aria-invalid={twice || undefined} className={cn(look, 'min-w-0 basis-[calc(100%-2.5rem)] sm:basis-auto sm:flex-1')} />
            <button type="button" aria-label={blank ? 'Clear' : `Remove ${r.text}`} disabled={blank} onClick={() => onChange(rows.filter((_, j) => j !== i))}
              className="order-2 grid h-10 w-8 flex-none place-items-center text-faint hover:text-danger disabled:invisible sm:order-last"><X size={15} /></button>
            {shown.map(([k, t]) => (
              <input key={k} aria-label={blank ? `${t} of the new ${label} value` : `${t} of ${r.text}`} inputMode="decimal" placeholder={inherit?.[k] || t}
                value={r[k]} onChange={(e) => set(i, { [k]: e.target.value.replace(/[^\d.]/g, '') })}
                className={cn(look, 'order-3 min-w-0 flex-1 text-right tabular-nums sm:order-none sm:w-24 sm:flex-none')} />
            ))}
          </li>
        )
      })}
      {rows.some((r, i) => rows.some((o, j) => j !== i && r.text.trim() && same(o.text, r.text))) && (
        <li className="text-[12px] text-danger">A value is there twice.</li>
      )}
    </ol>
  )
}
