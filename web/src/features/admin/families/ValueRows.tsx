import { X } from 'lucide-react'
import type { KeyboardEvent } from 'react'
import { INPUT } from '@/components/admin/fields'
import { cn } from '@/lib/utils'

/** One value: id 0 = new (not saved yet); price "" = it sets no price (VAR-5). */
export type ValueRow = { id: number; text: string; price: string }

const same = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase()

/** A level's values, one row each: the name, an optional price, ×. The blank row at
 * the end becomes a value as you type; Enter jumps to the next row. A value named
 * twice is marked (VAR-1). */
export function ValueRows({ label, rows, onChange, pricePlaceholder }: {
  label: string; rows: ValueRow[]; onChange: (rows: ValueRow[]) => void; pricePlaceholder?: string
}) {
  const all = [...rows, { id: 0, text: '', price: '' }] // the blank row, same key as the row it becomes
  const set = (i: number, patch: Partial<ValueRow>) => {
    const next = i < rows.length ? rows.map((r, j) => (j === i ? { ...r, ...patch } : r)) : [...rows, { id: 0, text: '', price: '', ...patch }]
    onChange(next)
  }
  const next = (e: KeyboardEvent<HTMLInputElement>, i: number) => {
    if (e.key !== 'Enter') return
    e.preventDefault()
    const box = e.currentTarget.closest('[data-rows]')?.querySelectorAll<HTMLInputElement>('input[data-value]')[i + 1]
    box?.focus()
  }
  return (
    <ol data-rows aria-label={label} className="flex flex-col gap-1.5">
      {all.map((r, i) => {
        const twice = !!r.text.trim() && rows.some((o, j) => j !== i && same(o.text, r.text))
        const blank = i === rows.length
        return (
          <li key={i} className="flex items-center gap-1.5">
            <input data-value aria-label={blank ? `Add to ${label}` : `${label}: ${r.text}`} placeholder={blank ? (rows.length ? 'Add a value' : 'First value') : ''}
              value={r.text} onChange={(e) => set(i, { text: e.target.value })} onKeyDown={(e) => next(e, i)}
              aria-invalid={twice || undefined} className={cn(INPUT, 'h-10 min-w-0 flex-1', blank && 'border-dashed bg-transparent')} />
            <input aria-label={blank ? `Price of the new ${label} value` : `Price of ${r.text}`} inputMode="decimal" placeholder={pricePlaceholder ?? 'price'}
              value={r.price} onChange={(e) => set(i, { price: e.target.value.replace(/[^\d.]/g, '') })}
              className={cn(INPUT, 'h-10 w-24 text-right tabular-nums', blank && 'border-dashed bg-transparent')} />
            <button type="button" aria-label={blank ? 'Clear' : `Remove ${r.text}`} disabled={blank} onClick={() => onChange(rows.filter((_, j) => j !== i))}
              className="grid h-10 w-8 flex-none place-items-center text-faint hover:text-danger disabled:invisible"><X size={15} /></button>
          </li>
        )
      })}
      {rows.some((r, i) => rows.some((o, j) => j !== i && r.text.trim() && same(o.text, r.text))) && (
        <li className="text-[12px] text-danger">A value is there twice.</li>
      )}
    </ol>
  )
}

