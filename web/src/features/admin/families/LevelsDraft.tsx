import { Plus, X } from 'lucide-react'
import { INPUT } from '@/components/admin/fields'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import type { DraftLevel } from './levels'
import { ValueChips } from './ValueChips'

const chips = (vs: string[]) => vs.map((text) => ({ id: 0, text }))
const texts = (cs: { text: string }[]) => cs.map((c) => c.text)

/** The levels of a new family: starts with one, + Add level for more (any number).
 * A level after the first can give one parent its own values (iPhone 14 → Gold, Pink). */
export function LevelsDraft({ levels, onChange }: { levels: DraftLevel[]; onChange: (l: DraftLevel[]) => void }) {
  const set = (i: number, patch: Partial<DraftLevel>) => onChange(levels.map((l, j) => (j === i ? { ...l, ...patch } : l)))
  return (
    <div className="flex flex-col gap-3">
      {levels.map((l, i) => {
        // The parents one level up: every value a parent there can be.
        const parents = i === 0 ? [] : [...new Set(levels[i - 1].values.concat(levels[i - 1].own.flatMap((o) => o.values)))]
        const free = parents.filter((p) => !l.own.some((o) => o.parent === p))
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
            <ValueChips label={`${l.name || `Level ${i + 1}`} values`} items={chips(l.values)} onChange={(c) => set(i, { values: texts(c) })}
              placeholder={i === 0 ? 'e.g. S, M, L — Enter after each' : 'Values every one above has'} />
            {l.own.map((o) => (
              <div key={o.parent} className="flex flex-col gap-1 pl-3">
                <span className="flex items-center justify-between text-[13px] font-semibold text-muted-foreground">
                  Only for {o.parent}
                  <Button type="button" variant="ghost" className="h-8 px-2 text-[12px]" onClick={() => set(i, { own: l.own.filter((x) => x !== o) })}>Use the shared ones</Button>
                </span>
                <ValueChips label={`${l.name || 'Level'} values for ${o.parent}`} items={chips(o.values)}
                  onChange={(c) => set(i, { own: l.own.map((x) => (x === o ? { ...x, values: texts(c) } : x)) })} />
              </div>
            ))}
            {free.length > 0 && (
              <label className="flex items-center gap-2 pl-3 text-[13px] text-faint">
                Different values for
                <select aria-label={`Own values at level ${i + 1}`} value="" className={cn(INPUT, 'h-9 w-auto appearance-auto text-[13px]')}
                  onChange={(e) => e.target.value && set(i, { own: [...l.own, { parent: e.target.value, values: [] }] })}>
                  <option value="">choose…</option>
                  {free.map((p) => <option key={p} value={p}>{p}</option>)}
                </select>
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

/** "→ 12 variants: Phone case S21 Black, …" under the levels. */
export function VariantCount({ family, list }: { family: string; list: string[][] }) {
  if (!list.length) return null
  const names = list.map((c) => [family.trim() || '…', ...c].join(' '))
  return (
    <p className="text-[13px] text-muted-foreground">
      <b className="text-foreground">{list.length} variant{list.length > 1 ? 's' : ''}</b>: {names.slice(0, 6).join(', ')}{names.length > 6 && `, … ${names.at(-1)}`}
      {list.length > 500 && <span className="block text-danger">More than 500 — split it into smaller families.</span>}
    </p>
  )
}

