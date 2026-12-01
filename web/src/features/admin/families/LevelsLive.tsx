import { useQueryClient } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import type { FamilyDetail, FamilyLevel } from '@/api/types.gen'
import { ConfirmButton } from '@/components/admin/ConfirmButton'
import { INPUT } from '@/components/admin/fields'
import { Button } from '@/components/ui/button'
import { errMsg } from '@/features/till/api'
import { cn } from '@/lib/utils'
import { inheritAt, named } from './levels'
import { Has } from './LevelsDraft'
import { type Inherit, type ValueRow, ValueRows } from './ValueRows'

/** An existing family's levels: each set of values saves on its own (new ones make
 * variants, a renamed one renames them, a removed one takes its variants out, VAR-12/13). */
export function LevelsLive({ family }: { family: FamilyDetail }) {
  const qc = useQueryClient()
  const done = (f: FamilyDetail, msg: string) => {
    qc.setQueryData(['admin', 'family', f.id], f)
    void qc.invalidateQueries({ queryKey: ['admin', 'products'] })
    void qc.invalidateQueries({ queryKey: ['admin', 'families'] })
    toast.success(msg)
  }
  const call = (path: string, init: { method?: string; json?: unknown }, msg: string) =>
    api<FamilyDetail>(`/admin/families/${family.id}${path}`, init).then((f) => done(f, msg))

  const [opened, setOpened] = useState<ReadonlySet<string>>(new Set()) // parents whose section was opened, nothing saved yet
  const fam = { price: family.sellingPrice, whole: Number(family.wholesalePrice) ? family.wholesalePrice : '', cost: family.costPrice }
  return (
    <div className="flex flex-col gap-3">
      {family.levels.map((l, i) => {
        const up = i > 0 ? family.levels[i - 1].values : []
        const ownBy = new Map<number, ValueRow[]>()
        for (const v of l.values) if (v.parentId) ownBy.set(v.parentId, [...(ownBy.get(v.parentId) ?? []), { id: v.id, text: v.text, price: v.price, whole: v.whole, cost: v.cost }])
        const skipsOf = (pid: number) => l.skips.filter((k) => k.parentId === pid).map((k) => k.valueId)
        const sections = up.filter((p) => ownBy.has(p.id) || skipsOf(p.id).length || opened.has(`${l.id}:${p.id}`))
        const free = up.filter((p) => !sections.includes(p))
        return (
          <fieldset key={l.id} className="flex flex-col gap-2 rounded-[var(--radius-sm)] border border-border p-3">
            <legend className="px-1 text-[12px] font-bold uppercase tracking-wide text-faint">{l.name}</legend>
            <SetEditor key={`s${l.id}-${JSON.stringify(shared(l))}`} inherit={inheritAt(family.levels, i, fam)} label={`${l.name} values`} initial={shared(l)}
              save={(values) => call(`/levels/${l.id}/values`, { method: 'PUT', json: { parentId: 0, values } }, `${l.name} saved`)} />
            {sections.map((p) => {
              const items = ownBy.get(p.id) ?? []
              const sharedVals = l.values.filter((v) => !v.parentId)
              const left = skipsOf(p.id)
              return (
                <div key={p.id} className="flex flex-col gap-1.5 border-l-2 border-border pl-3">
                  <span className="text-[13px] font-semibold text-muted-foreground">{p.text} has</span>
                  <Has label={`${p.text} has`} values={sharedVals.map((v) => v.text)} skip={sharedVals.filter((v) => left.includes(v.id)).map((v) => v.text)}
                    onChange={(skip) => void call(`/levels/${l.id}/skips`, { method: 'PUT', json: { parentId: p.id, valueIds: sharedVals.filter((v) => skip.includes(v.text)).map((v) => v.id) } }, `${p.text} saved`)
                      .catch((e) => toast.error(errMsg(e)))} />
                  <span className="text-[12px] font-semibold text-faint">Also, only {p.text}:</span>
                  <SetEditor key={JSON.stringify(items)} inherit={inheritAt(family.levels, i, fam, p)} label={`${l.name} values for ${p.text}`} initial={items} allowEmpty
                    save={(values) => call(`/levels/${l.id}/values`, { method: 'PUT', json: { parentId: p.id, values } }, `${p.text} saved`)} />
                </div>
              )
            })}
            {i > 0 && free.length > 0 && (
              <label className="flex flex-wrap items-center gap-2 text-[13px] text-faint">
                Change what
                <select aria-label={`Change what has ${l.name}`} value="" className={cn(INPUT, 'h-9 w-auto appearance-auto text-[13px]')}
                  onChange={(e) => e.target.value && setOpened(new Set([...opened, `${l.id}:${e.target.value}`]))}>
                  <option value="">choose…</option>
                  {free.map((p) => <option key={p.id} value={p.id}>{p.text}</option>)}
                </select>
                has
              </label>
            )}
            {family.levels.length > 1 && (
              <ConfirmButton plain className="h-8 self-end px-2 text-[12px]" label={`Remove ${l.name}`} title={`Remove ${l.name}?`} confirm="Remove"
                body="Only when every one above has a single value here. The variants keep their stock; their names lose this value."
                onConfirm={() => call(`/levels/${l.id}`, { method: 'DELETE' }, `${l.name} removed`)} />
            )}
          </fieldset>
        )
      })}
      <AddLevel onAdd={(name, value) => call('/levels', { json: { name, value } }, `${name} added`)} />
    </div>
  )
}

const shared = (l: FamilyLevel): ValueRow[] => l.values.filter((v) => !v.parentId).map((v) => ({ id: v.id, text: v.text, price: v.price, whole: v.whole, cost: v.cost }))

function SetEditor({ label, initial, save, reset, inherit, allowEmpty }: { label: string; initial: ValueRow[]; save: (v: ValueRow[]) => Promise<unknown>; reset?: () => Promise<unknown>; inherit: Inherit; allowEmpty?: boolean }) {
  const [items, setItems] = useState(initial)
  const [busy, setBusy] = useState(false)
  const changed = JSON.stringify(named(items)) !== JSON.stringify(initial)
  const gone = initial.filter((c) => !named(items).some((x) => x.id === c.id)).length
  const run = (p: Promise<unknown>) => { setBusy(true); p.catch((e) => toast.error(errMsg(e))).finally(() => setBusy(false)) }
  return (
    <div className="flex flex-col gap-1.5">
      <ValueRows label={label} rows={items} onChange={setItems} inherit={inherit} />
      {(changed || reset) && (
        <div className="flex flex-wrap items-center justify-end gap-2 text-[12px] text-faint">
          {gone > 0 && <span className="mr-auto text-warning">{gone} removed: those variants leave the family (kept as products)</span>}
          {reset && !changed && <Button type="button" variant="ghost" disabled={busy} className="h-8 px-2 text-[12px]" onClick={() => run(reset())}>Use the shared ones</Button>}
          {changed && <Button type="button" variant="ghost" className="h-8 px-2 text-[12px]" onClick={() => setItems(initial)}>Undo</Button>}
          {changed && <Button type="button" disabled={busy || (!allowEmpty && !named(items).length)} className="h-8 px-3 text-[12px] font-bold" onClick={() => run(save(named(items)))}>Save</Button>}
        </div>
      )}
    </div>
  )
}

function AddLevel({ onAdd }: { onAdd: (name: string, value: string) => Promise<unknown> }) {
  const [open, setOpen] = useState(false)
  const [name, setName] = useState('')
  const [value, setValue] = useState('')
  if (!open) return <Button type="button" variant="outline" className="h-10 gap-1.5 self-start px-3" onClick={() => setOpen(true)}><Plus size={15} /> Add level</Button>
  return (
    <div className="flex flex-col gap-2 rounded-[var(--radius-sm)] border border-dashed border-border p-3">
      <div className="grid gap-2 sm:grid-cols-2">
        <input aria-label="New level name" placeholder="Level name (e.g. Size)" value={name} onChange={(e) => setName(e.target.value)} className={INPUT} />
        <input aria-label="What they are now" placeholder="What they all are now (e.g. Standard)" value={value} onChange={(e) => setValue(e.target.value)} className={INPUT} />
      </div>
      <small className="text-faint">Every variant gets this value now; add the others after.</small>
      <div className="flex justify-end gap-2">
        <Button type="button" variant="ghost" className="h-9 px-3" onClick={() => setOpen(false)}>Cancel</Button>
        <Button type="button" disabled={!name.trim() || !value.trim()} className="h-9 px-3 font-bold"
          onClick={() => void onAdd(name.trim(), value.trim()).then(() => { setOpen(false); setName(''); setValue('') }).catch((e) => toast.error(errMsg(e)))}>Add level</Button>
      </div>
    </div>
  )
}
