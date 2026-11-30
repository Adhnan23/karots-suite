import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import type { ProductFormSettings } from '@/api/types.gen'
import { Field, INPUT, Toggle } from '@/components/admin/fields'
import { FormSheet } from '@/components/admin/FormSheet'
import { errMsg } from '@/features/till/api'
import { SupplierPick } from '@/features/purchasing/SupplierPick'
import { slots } from '@/plugins/slots'
import { CORE_FIELDS } from './formFields'
import { ReorderLevel } from './ReorderLevel'

const H = 'text-[12px] font-bold uppercase tracking-wide text-faint'

/** The shop's Fields to show and new-product defaults (FORM-1, admin only). Hidden
 * fields keep their values, and one a product has filled still shows on it. */
export function FieldsSheet({ value, onClose }: { value: ProductFormSettings; onClose: () => void }) {
  const qc = useQueryClient()
  const [hidden, setHidden] = useState<string[]>(value.hidden)
  const [d, setD] = useState(value.defaults)
  const [busy, setBusy] = useState(false)
  const set = (p: Partial<typeof d>) => setD((x) => ({ ...x, ...p }))
  const fields = [...CORE_FIELDS, ...slots.productFormSections.map(({ key, label }) => ({ key, label }))]
  const show = (key: string, on: boolean) => setHidden((h) => (on ? h.filter((k) => k !== key) : [...h, key]))

  async function save() {
    setBusy(true)
    try {
      await api('/admin/product-form', { method: 'PUT', json: { hidden, defaults: d } satisfies ProductFormSettings })
      await qc.invalidateQueries({ queryKey: ['admin', 'product-form'] })
      toast.success('Product form saved for the whole shop')
      onClose()
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <FormSheet open onOpenChange={(o) => !o && onClose()} title="Fields to show" submit="Save" busy={busy} onSubmit={save}>
      <p className="text-[13px] text-muted-foreground">
        For the whole shop. A hidden field keeps what it has, and shows anyway on a product that has it filled in.
        Name, category, unit, prices and barcode always show.
      </p>
      <div className={H}>Show on the product form</div>
      <div className="grid gap-2 md:grid-cols-2">
        {fields.map((f) => <Toggle key={f.key} label={f.label} checked={!hidden.includes(f.key)} onChange={(on) => show(f.key, on)} />)}
      </div>
      <div className={H}>A new product starts with</div>
      <div className="grid gap-3 md:grid-cols-2">
        <Field label="Tax %" hint="Empty = none.">
          <input inputMode="decimal" aria-label="Default tax" value={d.taxRate} onChange={(e) => set({ taxRate: e.target.value.replace(/[^\d.]/g, '') })} className={INPUT} placeholder="0" />
        </Field>
        <Field label="Preferred supplier"><SupplierPick label="Default supplier" noAdd value={d.supplierId} onChange={(supplierId) => set({ supplierId })} /></Field>
        <ReorderLevel value={{ auto: d.reorderAuto, level: d.reorderLevel, start: d.reorderLevel }} onChange={(v) => set({ reorderAuto: v.auto, reorderLevel: v.auto ? v.start : v.level })} />
        <Field label="Warranty (months)">
          <input inputMode="numeric" aria-label="Default warranty months" value={d.warrantyMonths || ''} onChange={(e) => set({ warrantyMonths: Math.min(600, Number(e.target.value.replace(/\D/g, '')) || 0) })} className={INPUT} placeholder="None" />
        </Field>
        <Toggle label="Track serial numbers" checked={d.trackSerial} onChange={(trackSerial) => set({ trackSerial })} />
        <Toggle label="Not for sale (used in the shop)" checked={d.notForSale} onChange={(notForSale) => set({ notForSale })} />
      </div>
    </FormSheet>
  )
}
