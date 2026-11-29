import { useQuery } from '@tanstack/react-query'
import { FilePlus2, Receipt } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { errMsg } from '@/features/till/api'
import { FIELD } from '@/features/till/ui'
import { qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import type { TillApi } from '../slots'
import { patientQuery, scriptsQuery, updatePatient } from './api'
import { supplyDays, tabletsFor } from './dosage'
import { dueBadge, qtyOf, TONE } from './labels'
import { salePatient } from './sale'
import { ScriptSheet } from './ScriptSheet'
import type { Patient, Script, ScriptItem } from './types'

/** One patient at the till: allergies first, then each prescription's medicines
 * with when they run out and Add (what is still owed, the best brand in stock). */
export function PatientView({ till, patientId, onChange, onPast, onClose }: {
  till: TillApi; patientId: number; onChange: () => void; onPast: () => void; onClose: () => void
}) {
  const p = useQuery(patientQuery(patientId)).data
  const scripts = useQuery(scriptsQuery(patientId)).data
  const [write, setWrite] = useState(false)
  const [showStopped, setShowStopped] = useState(false)
  if (!p) return <p className="py-6 text-center text-till-body leading-[1.43] text-muted-foreground">Loading…</p>
  const onSale = salePatient(till)?.patientId === p.id

  const putOnSale = () => {
    if (onSale) return
    till.setCustomer(p.customerId)
    till.setSaleMeta('pharmacy', { patientId: p.id, name: p.name })
  }
  async function add(productId: number, name: string, units: number, plugin?: Record<string, unknown>) {
    putOnSale()
    const err = await till.addProduct(productId, { units, plugin })
    if (err) return void toast.error(err)
    toast.success(`Added ${qtyText(units)} × ${name}`)
  }
  const active = scripts?.filter((s) => s.active) ?? []
  const stopped = scripts?.filter((s) => !s.active) ?? []

  return (
    <div className="grid gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <div className="min-w-0 flex-1 basis-full sm:basis-0">
          <div className="truncate text-till-title leading-[1.556] font-bold">{p.name}</div>
          <div className="text-till-sm leading-[1.333] text-muted-foreground">{[p.phone, p.nic].filter(Boolean).join(' · ')}{onSale && ' · on this sale'}</div>
        </div>
        <Button type="button" variant="ghost" size="sm" onClick={onChange}>Change patient</Button>
        <Button type="button" variant="secondary" size="sm" onClick={() => setWrite(true)}><FilePlus2 className="size-4" /> Prescription</Button>
      </div>
      <Allergies p={p} />
      {scripts && active.length === 0 && <p className="rounded-[var(--radius)] border border-dashed border-border p-3 text-till-body leading-[1.43] text-muted-foreground">No prescriptions on file — add one, or sell as usual.</p>}
      {active.map((s) => <ScriptCard key={s.id} s={s} onAdd={(it, n) => it.suggest && void add(it.suggest.productId, it.suggest.name, n, { pharmacy: { rxItemId: it.id, drug: it.drug, dose: it.dosage, note: it.note } })} />)}
      {stopped.length > 0 && (
        <button type="button" className="justify-self-start text-till-sm leading-[1.333] font-semibold text-muted-foreground underline" onClick={() => setShowStopped((v) => !v)}>
          {showStopped ? 'Hide' : 'Show'} {stopped.length} stopped prescription{stopped.length === 1 ? '' : 's'}
        </button>
      )}
      {showStopped && stopped.map((s) => <ScriptCard key={s.id} s={s} />)}
      <div className="flex flex-wrap items-center gap-2 border-t border-border pt-3">
        <Button type="button" variant="ghost" size="sm" onClick={onPast}><Receipt className="size-4" /> Record for a past receipt</Button>
        <Button type="button" className="ml-auto" onClick={() => { putOnSale(); toast.success(`${p.name} is on this sale`); onClose() }}>
          {onSale ? 'Done' : 'Use for this sale'}
        </Button>
      </div>
      {write && <ScriptSheet patientId={p.id} onClose={() => setWrite(false)} />}
    </div>
  )
}

function Allergies({ p }: { p: Patient }) {
  const [edit, setEdit] = useState<string | null>(null)
  async function save() {
    try {
      await updatePatient(p.id, { dob: p.dob, sex: p.sex, nic: p.nic, notes: p.notes, allergies: edit ?? '' })
      setEdit(null)
    } catch (e) {
      toast.error(errMsg(e))
    }
  }
  if (edit !== null) {
    return (
      <form className="flex gap-2" onSubmit={(e) => { e.preventDefault(); void save() }}>
        <input autoFocus aria-label="Allergies" placeholder="Allergies — blank if none" value={edit} onChange={(e) => setEdit(e.target.value)} className={FIELD} />
        <Button type="submit">Save</Button>
      </form>
    )
  }
  return p.allergies ? (
    <button type="button" onClick={() => setEdit(p.allergies)} title="Edit allergies"
      className="rounded-[var(--radius)] border border-danger bg-[color-mix(in_srgb,var(--danger)_14%,transparent)] px-3 py-2 text-left font-bold text-danger">
      ⚠ Allergic to: {p.allergies}
    </button>
  ) : (
    <button type="button" onClick={() => setEdit('')} className="justify-self-start text-till-sm leading-[1.333] text-muted-foreground underline">No allergies noted — add</button>
  )
}

function ScriptCard({ s, onAdd }: { s: Script; onAdd?: (it: ScriptItem, tablets: number) => void }) {
  return (
    <div className={cn('rounded-[var(--radius)] border border-border bg-card', !s.active && 'opacity-60')}>
      <div className="flex flex-wrap items-baseline gap-x-2 border-b border-border px-3 py-2 text-till-sm leading-[1.333] text-muted-foreground">
        <span className="font-semibold text-foreground">{s.prescriberName || 'Prescription'}</span>
        {s.prescribedOn && <span>{s.prescribedOn}</span>}
        {s.isRepeat && <span className="rounded-pill bg-brand-soft px-2 font-bold text-foreground">repeat</span>}
        {!s.active && <span>stopped</span>}
      </div>
      {s.items.map((it) => {
        const badge = dueBadge(it.status, it.nextDue)
        const owed = Number(it.owed)
        return (
          <div key={it.id} className="flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2 not-last:border-b not-last:border-border">
            <div className="min-w-0 flex-1">
              <div className="truncate font-semibold">{it.drug}</div>
              <div className="text-till-sm leading-[1.333] text-muted-foreground">
                {[it.dosage, Number(it.perDay) ? `${qtyText(Number(it.perDay))} a day` : '', Number(it.quantity) ? `${qtyText(Number(it.quantity))} prescribed` : '',
                  Number(it.dispensed) ? `${qtyText(Number(it.dispensed))} given` : ''].filter(Boolean).join(' · ')}
              </div>
            </div>
            {badge && <span className={cn('rounded-pill px-2 py-0.5 text-till-xs font-bold whitespace-nowrap', TONE[badge.tone])}>{badge.text}</span>}
            {onAdd && (it.suggest ? (
              <AddFor it={it} onAdd={(n) => onAdd(it, n)} />
            ) : <span className="text-till-xs text-faint">{owed > 0 || !Number(it.quantity) ? 'not in the catalogue' : ''}</span>)}
          </div>
        )
      })}
    </div>
  )
}

/** Add from a script line: how many days (× doses a day) or how many tablets —
 * the two boxes follow each other; it starts at what is still owed (a repeat: a full fill). */
function AddFor({ it, onAdd }: { it: ScriptItem; onAdd: (tablets: number) => void }) {
  const per = Number(it.perDay) || 0
  const [tabs, setTabs] = useState(String(qtyOf(it)))
  const n = Number(tabs) || 0
  const box = cn(FIELD, 'h-9 w-16 px-2 text-center text-till-body')
  return (
    <form className="flex items-center gap-1.5 text-till-sm text-muted-foreground" onSubmit={(e) => { e.preventDefault(); if (n > 0) onAdd(n) }}>
      {per > 0 && (
        <>
          <input aria-label={`Days of ${it.drug}`} inputMode="numeric" value={supplyDays(n, per) || ''} className={box}
            onChange={(e) => setTabs(String(tabletsFor(per, Number(e.target.value.replace(/\D/g, '')) || 0)))} />
          <span>days =</span>
        </>
      )}
      <input aria-label={`Tablets of ${it.drug}`} inputMode="decimal" value={tabs} onChange={(e) => setTabs(e.target.value.replace(/[^\d.]/g, ''))} className={box} />
      <Button type="submit" size="sm" disabled={n <= 0} title={`${it.suggest?.name} — ${qtyText(Number(it.suggest?.stock))} in stock`}>
        Add · {it.suggest?.name}
      </Button>
    </form>
  )
}
