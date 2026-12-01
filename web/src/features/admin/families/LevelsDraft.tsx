import { Plus, X } from 'lucide-react'
import { INPUT } from '@/components/admin/fields'
import { Button } from '@/components/ui/button'
import { money } from '@/lib/money'
import { cn } from '@/lib/utils'
import { comboPrice, type DraftLevel, type DraftValue, inheritAt } from './levels'
import { ValueRows } from './ValueRows'

const rows = (vs: DraftValue[]) => vs.map((v) => ({ id: 0, ...v }))
const vals = (rs: DraftValue[]) => rs.map(({ text, price, whole, cost }) => ({ text, price, whole, cost }))

/** The levels of a new family: starts with one, + Add level for more (any number).
 * Each value may carry a price (size L = 180, VAR-5). A level after the first can
 * give one parent its own values (iPhone 14 → Gold, Pink). */
export function LevelsDraft({ levels, onChange, family }: { levels: DraftLevel[]; onChange: (l: DraftLevel[]) => void; family: { price: string; whole: string; cost: string } }) {
  const flat = levels.map((l) => ({ name: l.name, values: [...l.values, ...l.own.flatMap((o) => o.values)] }))
  const set = (i: number, patch: Partial<DraftLevel>) => onChange(levels.map((l, j) => (j === i ? { ...l, ...patch } : l)))
  return (
    <div className="flex flex-col gap-3">
      {levels.map((l, i) => {
        // The parents one level up: every value a parent there can be.
        const up = i === 0 ? [] : [...levels[i - 1].values, ...levels[i - 1].own.flatMap((o) => o.values)]
        const parents = [...new Set(up.map((v) => v.text.trim()).filter(Boolean))]
        const free = parents.filter((p) => !l.own.some((o) => o.parent === p))
        const name = l.name.trim() || `Level ${i + 1}`
        return (
          <fieldset key={i} className="flex flex-col gap-2 rounded-[var(--radius-sm)] border border-border p-3">
            <legend className="px-1 text-[12px] font-bold uppercase tracking-wide text-faint">Level {i + 1}</legend>
            <div className="flex items-center gap-2">
              <input aria-label={`Level ${i + 1} name`} placeholder={['Size', 'Colour', 'Model'][i] ?? 'Name'} value={l.name}
                onChange={(e) => set(i, { name: e.target.value })} className={cn(INPUT, 'max-w-56')} />
              {levels.length > 1 && (
                <Button type="button" variant="ghost" className="ml-auto h-9 gap-1 px-2 text-[13px]" onClick={() => onChange(levels.filter((_, j) => j !== i))}>
                  <X size={14} /> Remove level
                </Button>
              )}
            </div>
            <ValueRows label={`${name} values`} rows={rows(l.values)} onChange={(r) => set(i, { values: vals(r) })} inherit={inheritAt(flat, i, family)} />
            {l.own.map((o) => (
              <div key={o.parent} className="flex flex-col gap-1.5 border-l-2 border-border pl-3">
                <span className="flex items-center justify-between text-[13px] font-semibold text-muted-foreground">
                  {o.parent} has
                  <Button type="button" variant="ghost" className="h-8 px-2 text-[12px]" onClick={() => set(i, { own: l.own.filter((x) => x !== o) })}>Same as the others</Button>
                </span>
                <Has values={l.values.map((v) => v.text.trim()).filter(Boolean)} skip={o.skip}
                  onChange={(skip) => set(i, { own: l.own.map((x) => (x === o ? { ...x, skip } : x)) })} label={`${o.parent} has`} />
                <span className="text-[12px] font-semibold text-faint">Also, only {o.parent}:</span>
                <ValueRows label={`${name} values for ${o.parent}`} rows={rows(o.values)} inherit={inheritAt(flat, i, family, up.find((v) => v.text.trim() === o.parent))}
                  onChange={(r) => set(i, { own: l.own.map((x) => (x === o ? { ...x, values: vals(r) } : x)) })} />
              </div>
            ))}
            {free.length > 0 && (
              <label className="flex items-center gap-2 text-[13px] text-faint">
                Change what
                <select aria-label={`Own values at level ${i + 1}`} value="" className={cn(INPUT, 'h-9 w-auto appearance-auto text-[13px]')}
                  onChange={(e) => e.target.value && set(i, { own: [...l.own, { parent: e.target.value, skip: [], values: [] }] })}>
                  <option value="">choose…</option>
                  {free.map((p) => <option key={p} value={p}>{p}</option>)}
                </select>
                has
              </label>
            )}
          </fieldset>
        )
      })}
      <Button type="button" variant="outline" className="h-10 gap-1.5 self-start px-3" onClick={() => onChange([...levels, { name: '', values: [], own: [] }])}>
        <Plus size={15} /> Add level
      </Button>
    </div>
  )
}

/** Every variant the levels make, with the price each will sell at (VAR-5). */
export function VariantsPreview({ family, list, price, sym }: { family: string; list: DraftValue[][]; price: string; sym: string }) {
  if (!list.length) return null
  return (
    <div className="flex flex-col gap-1.5">
      <h3 className="text-[12px] font-bold uppercase tracking-wide text-faint">{list.length} variant{list.length > 1 ? 's' : ''}</h3>
      {list.length > 500 && <p className="text-[13px] text-danger">More than 500 — split it into smaller families.</p>}
      <ul aria-label="Variants to make" className="max-h-64 divide-y divide-border overflow-auto rounded-[var(--radius-sm)] border border-border text-[14px]">
        {list.slice(0, 500).map((c, i) => {
          const p = comboPrice(c, price)
          return (
            <li key={i} className="flex items-center justify-between gap-3 px-3 py-1.5">
              <span className="min-w-0 truncate">{[family.trim() || '…', ...c.map((v) => v.text.trim())].join(' ')}</span>
              <b className="tabular-nums">{p ? money(sym, p) : <span className="font-normal text-warning">no price</span>}</b>
            </li>
          )
        })}
      </ul>
    </div>
  )
}

/** The shared values as ticks: ticked = this parent has it (VAR-2). */
export function Has({ values, skip, onChange, label }: { values: string[]; skip: string[]; onChange: (skip: string[]) => void; label: string }) {
  const off = (v: string) => skip.some((s) => s.toLowerCase() === v.toLowerCase())
  return (
    <div role="group" aria-label={label} className="flex flex-wrap gap-1.5">
      {values.map((v) => (
        <label key={v} className={cn('flex h-9 cursor-pointer items-center gap-1.5 rounded-pill border border-border px-3 text-[13px] font-semibold',
          off(v) ? 'text-faint line-through' : 'bg-card text-foreground')}>
          <input type="checkbox" checked={!off(v)} onChange={(e) => onChange(e.target.checked ? skip.filter((s) => s.toLowerCase() !== v.toLowerCase()) : [...skip, v])}
            className="accent-[var(--selected)]" />
          {v}
        </label>
      ))}
      {values.length === 0 && <small className="text-faint">Add the shared values above first.</small>}
    </div>
  )
}
