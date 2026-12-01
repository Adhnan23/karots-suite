import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { Wand2 } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import type { FamilyDetail, FamilyRequest, GeneratedBarcode } from '@/api/types.gen'
import { Field, INPUT, Toggle } from '@/components/admin/fields'
import { FormSheet } from '@/components/admin/FormSheet'
import { Button } from '@/components/ui/button'
import { CategoryPicker } from '@/features/admin/categories/CategoryPicker'
import { PictureField } from '@/features/admin/products/PictureField'
import { editPrice, marginText, markupOf, type Prices } from '@/features/admin/products/price'
import { defaultUnit } from '@/features/admin/units/defaultUnit'
import { unitsQuery } from '@/features/admin/units/UnitsPage'
import { SupplierPick } from '@/features/purchasing/SupplierPick'
import { configQuery, errMsg } from '@/features/till/api'
import { money, num } from '@/lib/money'
import { cn } from '@/lib/utils'
import { combos, type DraftLevel, type DraftValue } from './levels'
import { LevelsDraft, VariantsPreview } from './LevelsDraft'
import { LevelsLive } from './LevelsLive'
import { familyQuery } from './queries'
import { VariantsTable } from './VariantsTable'

const blank: FamilyRequest = {
  name: '', categoryId: 0, unitId: 0, taxRate: '', supplierId: 0, hasExpiry: false, trackSerial: false, warrantyMonths: 0,
  picture: '', sellingPrice: '', wholesalePrice: '', costPrice: '', barcode: '',
}

const fromFamily = (f: FamilyDetail): FamilyRequest => ({
  name: f.name, categoryId: f.categoryId, unitId: f.unitId, taxRate: num(f.taxRate) ? f.taxRate : '', supplierId: f.supplierId,
  hasExpiry: f.hasExpiry, trackSerial: f.trackSerial, warrantyMonths: f.warrantyMonths, picture: f.picture,
  sellingPrice: f.sellingPrice, wholesalePrice: num(f.wholesalePrice) ? f.wholesalePrice : '', costPrice: num(f.costPrice) ? f.costPrice : '', barcode: f.barcode,
})

/** A family: id 0 = New family (fields + levels → its variants), else edit it. */
export function FamilyForm({ id, onClose, onOpenProduct, onMake }: { id: number; onClose: () => void; onOpenProduct: (id: number) => void; onMake?: () => void }) {
  const f = useQuery({ ...familyQuery(id), enabled: id > 0 }).data
  if (id > 0 && !f) return null
  return <Form family={f} onClose={onClose} onOpenProduct={onOpenProduct} onMake={onMake} />
}

function Form({ family, onClose, onOpenProduct, onMake }: { family?: FamilyDetail; onClose: () => void; onOpenProduct: (id: number) => void; onMake?: () => void }) {
  const qc = useQueryClient()
  const sym = useSuspenseQuery(configQuery).data.symbol
  const units = useQuery(unitsQuery).data ?? []
  const init = family ? fromFamily(family) : blank
  const [f, setF] = useState<FamilyRequest>(() => ({ ...init, unitId: init.unitId || defaultUnit(units)?.id || 0 }))
  const [prices, setPrices] = useState<Prices>({ cost: init.costPrice, markup: markupOf(init.costPrice, init.sellingPrice), selling: init.sellingPrice })
  const [levels, setLevels] = useState<DraftLevel[]>([{ name: '', values: [], own: [] }])
  const [busy, setBusy] = useState(false)
  const set = (patch: Partial<FamilyRequest>) => setF((x) => ({ ...x, ...patch }))
  const price = (field: keyof Prices, v: string) => setPrices((p) => editPrice(p, field, v.replace(/[^\d.]/g, '')))
  const unitId = f.unitId || defaultUnit(units)?.id || 0
  const list = combos(levels)
  const followers = family?.variants.filter((v) => !v.ownPrice && v.active) ?? []
  const priceChanged = !!family && num(prices.selling) !== num(family.sellingPrice)
  const onHand = followers.reduce((n, v) => n + num(v.stock), 0)

  async function save() {
    const body: FamilyRequest = { ...f, unitId, costPrice: prices.cost, sellingPrice: prices.selling, repriceStock: priceChanged && f.repriceStock }
    if (!family) {
      const named = (vs: DraftValue[]) => vs.filter((v) => v.text.trim())
      const cols = (vs: DraftValue[]) => ({ values: named(vs).map((v) => v.text.trim()), prices: named(vs).map((v) => v.price), whole: named(vs).map((v) => v.whole), costs: named(vs).map((v) => v.cost) })
      const bad = levels.findIndex((l) => !l.name.trim() || !named(l.values).length)
      if (bad >= 0) return void toast.error(`Level ${bad + 1} needs a name and at least one value`)
      body.levels = levels.map((l) => ({
        name: l.name.trim(), ...cols(l.values),
        own: l.own.filter((o) => named(o.values).length || o.skip.length).map((o) => ({ parent: o.parent, skip: o.skip, ...cols(o.values) })),
      }))
    }
    setBusy(true)
    try {
      const r = family
        ? await api<FamilyDetail>(`/admin/families/${family.id}`, { method: 'PUT', json: body })
        : await api<FamilyDetail>('/admin/families', { json: body })
      toast.success(family ? `${r.name} saved` : `${r.name}: ${r.variants.length} variants made`)
      void qc.invalidateQueries({ queryKey: ['admin'] })
      onClose()
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setBusy(false)
    }
  }
  async function generate() {
    try {
      set({ barcode: (await api<GeneratedBarcode>('/admin/barcode/generate')).barcode })
    } catch (e) {
      toast.error(errMsg(e))
    }
  }

  return (
    <FormSheet open wide onOpenChange={(o) => !o && onClose()} title={family ? `Edit ${family.name}` : 'New family'} busy={busy} onSubmit={save}
      submit={family ? 'Save' : list.length ? `Make ${list.length} variant${list.length > 1 ? 's' : ''}` : 'Make the family'}>
      {!family && (
        <p className="text-[13px] text-muted-foreground">One item in many sizes, colours or models. Each variant is its own product with its own stock and barcode; they share what you set here.
          {onMake && <> Already have them as separate products? <button type="button" className="font-semibold text-foreground underline" onClick={onMake}>Make a family from them</button></>}</p>
      )}
      <div className="grid gap-3 md:grid-cols-2">
        <Field label="Family name" hint="Each variant is named this + its values: Phone case S22 Black.">
          <input autoFocus required maxLength={120} name="fam-name" value={f.name} onChange={(e) => set({ name: e.target.value })} className={INPUT} />
        </Field>
        <Field label="Category"><CategoryPicker label="Category" allowCreate value={f.categoryId} onChange={(categoryId) => set({ categoryId })} /></Field>
        <Field label="Unit">
          <select aria-label="Unit" value={unitId} onChange={(e) => set({ unitId: Number(e.target.value) })} className={cn(INPUT, 'appearance-auto')}>
            {units.map((u) => <option key={u.id} value={u.id}>{u.name} ({u.abbreviation})</option>)}
          </select>
        </Field>
        <Field label="Family barcode" hint="Optional — one code the maker prints for every variant; scanning it asks which one.">
          <div className="flex gap-1.5">
            <input name="fam-code" value={f.barcode} onChange={(e) => set({ barcode: e.target.value.trim() })} onKeyDown={(e) => e.key === 'Enter' && e.preventDefault()} className={cn(INPUT, 'min-w-0 flex-1 tabular-nums')} placeholder="Scan or type" />
            <Button type="button" variant="outline" className="h-[var(--control-h)] gap-1.5 px-3" onClick={generate} disabled={!!f.barcode}><Wand2 size={15} /> Generate</Button>
          </div>
        </Field>
      </div>
      <fieldset className="grid grid-cols-2 gap-3 rounded-[var(--radius-sm)] border border-border p-3 md:grid-cols-4">
        <legend className="px-1 text-[12px] font-bold uppercase tracking-wide text-faint">Family price</legend>
        <Field label="Cost" hint="Fills new variants"><input inputMode="decimal" aria-label="Cost" value={prices.cost} onChange={(e) => price('cost', e.target.value)} className={cn(INPUT, 'tabular-nums')} placeholder="0.00" /></Field>
        <Field label="Markup ×"><input inputMode="decimal" aria-label="Markup" value={prices.markup} onChange={(e) => price('markup', e.target.value)} className={cn(INPUT, 'tabular-nums')} placeholder="1.25" /></Field>
        <Field label="Selling" hint={marginText(prices.cost, prices.selling) || 'Values with their own price override it'}><input inputMode="decimal" aria-label="Selling" value={prices.selling} onChange={(e) => price('selling', e.target.value)} className={cn(INPUT, 'font-bold tabular-nums')} placeholder="0.00" /></Field>
        <Field label="Wholesale" hint="Optional"><input inputMode="decimal" aria-label="Wholesale" value={f.wholesalePrice} onChange={(e) => set({ wholesalePrice: e.target.value.replace(/[^\d.]/g, '') })} className={cn(INPUT, 'tabular-nums')} placeholder="—" /></Field>
      </fieldset>
      {family && priceChanged && (
        <p className="text-[13px] text-muted-foreground">{followers.length} variant{followers.length === 1 ? '' : 's'} on the family price move to {money(sym, prices.selling)}; those with their own price keep it.</p>
      )}
      {priceChanged && onHand > 0 && (
        <Toggle label={`Apply ${money(sym, prices.selling)} to the stock on hand too`} hint="Leave off to let the stock you already have keep the price it came in at."
          checked={!!f.repriceStock} onChange={(repriceStock) => set({ repriceStock })} />
      )}
      <PictureField value={f.picture} missing={!!family?.pictureMissing && f.picture === family.picture} onChange={(picture) => set({ picture })} />
      <div className="grid gap-3 md:grid-cols-2">
        <Field label="Preferred supplier"><SupplierPick label="Preferred supplier" value={f.supplierId} onChange={(supplierId) => set({ supplierId })} /></Field>
        <Field label="Tax %" hint="Leave empty for none.">
          <input inputMode="decimal" aria-label="Tax" value={f.taxRate} onChange={(e) => set({ taxRate: e.target.value.replace(/[^\d.]/g, '') })} className={INPUT} placeholder="0" />
        </Field>
      </div>
      <div className="grid gap-3 md:grid-cols-[1fr_200px] md:items-end">
        <Toggle label="Track serial numbers" hint="Each unit sold records its serial, for warranty claims." checked={f.trackSerial} onChange={(trackSerial) => set({ trackSerial })} />
        <Field label="Warranty (months)">
          <input inputMode="numeric" aria-label="Warranty months" value={f.warrantyMonths || ''} onChange={(e) => set({ warrantyMonths: Math.min(600, Number(e.target.value.replace(/\D/g, '')) || 0) })} className={INPUT} placeholder="None" />
        </Field>
      </div>
      <h3 className="mt-1 text-[12px] font-bold uppercase tracking-wide text-faint">{family ? 'Levels — each change saves at once' : 'Levels'}</h3>
      {family ? <LevelsLive family={family} /> : <><LevelsDraft levels={levels} onChange={setLevels} family={{ price: prices.selling, whole: f.wholesalePrice, cost: prices.cost }} /><VariantsPreview family={f.name} list={list} price={prices.selling} sym={sym} /></>}
      {family && <VariantsTable family={family} sym={sym} onOpen={onOpenProduct} />}
    </FormSheet>
  )
}
