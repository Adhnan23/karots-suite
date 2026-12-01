import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { Copy, Merge, Package, Scale, SlidersHorizontal, Wand2 } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import type { AdminProduct, GeneratedBarcode, PackRequest, ProductFormSettings, ProductRequest, ProductSaved } from '@/api/types.gen'
import { ConfirmButton } from '@/components/admin/ConfirmButton'
import { Field, INPUT, Toggle } from '@/components/admin/fields'
import { FormSheet } from '@/components/admin/FormSheet'
import { Button } from '@/components/ui/button'
import { CategoryPicker } from '@/features/admin/categories/CategoryPicker'
import { unitsQuery } from '@/features/admin/units/UnitsPage'
import { configQuery, errMsg } from '@/features/till/api'
import { money, num, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { BarcodesBlock } from './BarcodesBlock'
import { FoldPacks } from './FoldPacks'
import { NewBarcodes, NewPacks } from './NewPacks'
import { PacksBlock } from './PacksBlock'
import { ReorderLevel } from './ReorderLevel'
import { LooseVersion } from './LooseVersion'
import { MergeInto } from './MergeInto'
import { editPrice, marginText, markupOf, type Prices } from './price'
import { extraBody, type Extras, ProductAssists, ProductExtras, type Suggested } from './ProductExtras'
import { SupplierPick } from '@/features/purchasing/SupplierPick'
import { barcodesQuery, packsQuery, productFormQuery, productQuery } from './queries'
import { applyDefaults, CORE_FIELDS, filledCore, visible } from './formFields'
import { FieldsSheet } from './FieldsSheet'
import { PictureField } from './PictureField'
import { VariantBanner } from '@/features/admin/families/VariantBanner'
import { slots } from '@/plugins/slots'
import { meQuery } from '@/api/session'
import { defaultUnit } from '@/features/admin/units/defaultUnit'

/** id 0 = new; copyOf = duplicate that product (saved as a new one, must be renamed). */
export type Editing = { id: number; copyOf?: number }

const blank: ProductRequest = {
  name: '', nameLocal: '', barcode: '', categoryId: 0, unitId: 0, costPrice: '', sellingPrice: '', wholesalePrice: '', taxRate: '',
  reorderLevel: 0, reorderAuto: true, reorderStart: 0, trackSerial: false, warrantyMonths: 0, supplierId: 0, repriceStock: false, dupSourceName: '',
}

const fromProduct = (p: AdminProduct, copy: boolean): ProductRequest => ({
  ...blank, name: p.name, nameLocal: p.nameLocal, barcode: copy ? '' : p.barcode, categoryId: p.categoryId, unitId: p.unitId,
  costPrice: p.costPrice, sellingPrice: p.sellingPrice, wholesalePrice: num(p.wholesalePrice) ? p.wholesalePrice : '', taxRate: num(p.taxRate) ? p.taxRate : '',
  reorderLevel: p.reorderLevel, reorderAuto: p.reorderAuto, reorderStart: p.reorderStart, trackSerial: p.trackSerial, warrantyMonths: p.warrantyMonths, supplierId: p.supplierId, notForSale: !!p.notForSale, picture: p.picture ?? '', dupSourceName: copy ? p.name : '',
})

/** Loads what the form edits (the product, or the one being duplicated), then shows it. */
export function ProductForm({ editing, onEdit, onClose, onFamily }: { editing: Editing; onEdit: (e: Editing) => void; onClose: () => void; onFamily?: (id: number) => void }) {
  const src = editing.id || editing.copyOf || 0
  const p = useQuery({ ...productQuery(src), enabled: src > 0 }).data
  const pf = useQuery(productFormQuery).data
  if ((src > 0 && !p) || !pf) return null
  // FORM-2: a new product starts at the shop's defaults; a copy starts from its source.
  return <Form product={editing.id ? p : undefined} sourceId={editing.copyOf ?? 0} init={p ? fromProduct(p, !editing.id) : applyDefaults(blank, pf.defaults)} pf={pf} onEdit={onEdit} onClose={onClose} onFamily={onFamily} />
}

function Form({ product, sourceId, init, pf, onEdit, onClose, onFamily }: { product?: AdminProduct; sourceId: number; init: ProductRequest; pf: ProductFormSettings; onEdit: (e: Editing) => void; onClose: () => void; onFamily?: (id: number) => void }) {
  const me = useQuery(meQuery).data
  const qc = useQueryClient()
  const sym = useSuspenseQuery(configQuery).data.symbol
  const units = useQuery(unitsQuery).data ?? []
  const [f, setF] = useState<ProductRequest>(() => ({ ...init, unitId: init.unitId || defaultUnit(units)?.id || 0 }))
  const [prices, setPrices] = useState<Prices>({ cost: init.costPrice, markup: markupOf(init.costPrice, init.sellingPrice), selling: init.sellingPrice })
  const [busy, setBusy] = useState(false)
  const [extras, setExtras] = useState<Extras>({})
  const [suggested, setSuggested] = useState<Suggested>({})
  const [newPacks, setNewPacks] = useState<PackRequest[]>([])
  const [newCodes, setNewCodes] = useState<string[]>([])
  const [loose, setLoose] = useState(false)
  const [fold, setFold] = useState(false)
  const set = (patch: Partial<ProductRequest>) => setF((x) => ({ ...x, ...patch }))
  const price = (field: keyof Prices, v: string) => setPrices((p) => editPrice(p, field, v.replace(/[^\d.]/g, '')))
  const unitId = f.unitId || defaultUnit(units)?.id || 0
  const priceChanged = !!product && num(prices.selling) !== num(product.sellingPrice)
  const onHand = product ? num(product.stockQty) : 0
  const isCopy = !!init.dupSourceName
  // A variant: the family decides the shared fields (VAR-4); its price only with Own price (VAR-5).
  const variant = !!product?.familyId
  const svc = !!product?.isService // a service holds no stock: no supplier, reorder or serials
  const admin = me?.user.role === 'admin'
  const [fieldsOpen, setFieldsOpen] = useState(false)
  // FORM-4: a hidden field shows anyway when this product (or a copy's source) has it filled.
  const src = product?.id || sourceId
  const codes = useQuery({ ...barcodesQuery(product?.id ?? 0), enabled: !!product }).data
  const packs = useQuery({ ...packsQuery(product?.id ?? 0), enabled: !!product }).data
  const filled = filledCore(init, { barcodes: codes?.filter((b) => !b.main).length ?? 0, packs: packs?.length ?? 0 }, pf.defaults)
  for (const s of slots.productFormSections) if (s.useFilled?.(src, init.categoryId)) filled.add(s.key) // slots are fixed at start: same hooks every render
  const show = (key: string) => visible(key, pf.hidden, filled)
  const hiddenCount = [...CORE_FIELDS.filter((c) => !svc || !('stock' in c)).map((c) => c.key), ...slots.productFormSections.map((x) => x.key)].filter((k) => !show(k)).length

  const refresh = () => void qc.invalidateQueries({ queryKey: ['admin'] })
  async function save() {
    setBusy(true)
    try {
      const body: ProductRequest = { ...f, unitId, costPrice: prices.cost, sellingPrice: prices.selling, repriceStock: priceChanged && f.repriceStock, extra: extraBody(extras) }
      const r = product
        ? await api<ProductSaved>(`/admin/products/${product.id}`, { method: 'PUT', json: body })
        : await api<ProductSaved>('/admin/products', { json: { ...body, packs: newPacks, barcodes: newCodes } })
      toast.success(r.message)
      refresh()
      onClose()
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setBusy(false)
    }
  }
  async function act(path: string, msg: string, method = 'POST') {
    await api(path, { method })
    toast.success(msg)
    refresh()
    onClose()
  }
  async function generate() {
    try {
      set({ barcode: (await api<GeneratedBarcode>('/admin/barcode/generate')).barcode })
    } catch (e) {
      toast.error(errMsg(e))
    }
  }

  const title = product ? (product.needsReview ? `Finish ${product.name}` : `Edit ${product.name}`) : isCopy ? 'Duplicate product' : 'New product'
  return (
    <>
    {fold && product?.foldFrom && <FoldPacks product={product} from={product.foldFrom} onClose={() => { setFold(false); onClose() }} />}
    {loose && product && <LooseVersion product={product} onClose={() => setLoose(false)} onOpen={(id) => { setLoose(false); onEdit({ id }) }} />}
    <FormSheet open wide onOpenChange={(o) => !o && onClose()} title={title} busy={busy} onSubmit={save}
      submit={product?.needsReview ? 'Save & finish' : product ? 'Save' : 'Add product'}
      extra={product && (
        <div className="flex flex-wrap gap-1.5">
          {product.isActive ? (
            <ConfirmButton label="Disable" title={`Disable ${product.name}?`} confirm="Disable"
              body="It leaves the till and every picker, but keeps its sales history. You can enable it again from Show disabled."
              onConfirm={() => act(`/admin/products/${product.id}`, 'Product disabled', 'DELETE')} />
          ) : (
            <Button type="button" variant="outline" className="h-10 px-4" onClick={() => act(`/admin/products/${product.id}/activate`, 'Product enabled').catch((e) => toast.error(errMsg(e)))}>Enable</Button>
          )}
          <Button type="button" variant="ghost" className="h-10 gap-1.5 px-3" onClick={() => onEdit({ id: 0, copyOf: product.id })}><Copy size={15} /> Duplicate</Button>
          {product.isActive && (
            <MergeInto from={product} onDone={onClose} trigger={(open) => (
              <Button type="button" variant="ghost" className="h-10 gap-1.5 px-3" onClick={open}><Merge size={15} /> Merge into…</Button>
            )} />
          )}
          {product.isActive && !svc && (
            <Button type="button" variant="ghost" className="h-10 gap-1.5 px-3" onClick={() => setLoose(true)}><Scale size={15} /> Make a loose version…</Button>
          )}
          {product.isActive && product.foldFrom && (
            <Button type="button" variant="ghost" className="h-10 gap-1.5 px-3" onClick={() => setFold(true)}><Package size={15} /> Fold {product.foldFrom.name} into packs…</Button>
          )}
        </div>
      )}>
      {product?.needsReview && (
        <p className="rounded-[var(--radius-sm)] bg-[color-mix(in_srgb,var(--warning)_14%,transparent)] px-3 py-2 text-[13px] text-foreground">
          Quick-added at the till{product.createdBy && ` by ${product.createdBy}`}. Set its real category, unit and cost — saving corrects the cost on the sales already made.
        </p>
      )}
      {product && variant && <VariantBanner product={product} onFamily={onFamily && ((id) => { onClose(); onFamily(id) })} onLeft={onClose} />}
      <div className="grid gap-3 md:grid-cols-2">
        <Field className="md:col-start-1 md:row-start-1" label="Name" hint={isCopy && f.name.trim().toLowerCase() === init.dupSourceName.toLowerCase() ? <span className="text-warning">Change the name — a copy can't keep the original's.</span> : undefined}>
          <input autoFocus required readOnly={variant} maxLength={150} name="prod-name" value={f.name} onChange={(e) => set({ name: e.target.value })} className={INPUT} />
        </Field>
        {!variant && <div className="empty:hidden md:col-span-2 md:row-start-2">
          <ProductAssists name={f.name} barcode={f.barcode} where="form" onFill={({ name, unitId, categoryId }) => set({ ...(name && { name }), ...(unitId && { unitId }), ...(categoryId && { categoryId }) })} setExtras={setExtras} setSuggested={setSuggested} />
        </div>}
        {show('local') && <Field className="md:col-start-2 md:row-start-1" label="Local name" hint="Optional — Sinhala / Tamil, printed on receipts.">
          <input name="prod-local" value={f.nameLocal} onChange={(e) => set({ nameLocal: e.target.value })} className={INPUT} />
        </Field>}
        <fieldset disabled={variant} className="contents [&_:disabled]:opacity-60">
        <Field label="Category"><CategoryPicker label="Category" allowCreate value={f.categoryId} onChange={(categoryId) => set({ categoryId })} /></Field>
        <Field label="Unit">
          <select aria-label="Unit" value={unitId} onChange={(e) => set({ unitId: Number(e.target.value) })} className={cn(INPUT, 'appearance-auto')}>
            {units.map((u) => <option key={u.id} value={u.id}>{u.name} ({u.abbreviation})</option>)}
          </select>
        </Field>
        </fieldset>
        {show('picture') && <PictureField className="md:col-span-2" value={f.picture ?? ''} missing={!!product?.pictureMissing && f.picture === product.picture} onChange={(picture) => set({ picture })} />}
      </div>

      <fieldset disabled={variant && !product?.ownPrice} className="grid grid-cols-2 gap-3 rounded-[var(--radius-sm)] border border-border p-3 disabled:opacity-60 md:grid-cols-4">
        <legend className="px-1 text-[12px] font-bold uppercase tracking-wide text-faint">{variant && !product?.ownPrice ? 'Price — the family\'s' : 'Price'}</legend>
        <Field label="Cost"><input inputMode="decimal" aria-label="Cost" value={prices.cost} onChange={(e) => price('cost', e.target.value)} className={cn(INPUT, 'tabular-nums')} placeholder="0.00" /></Field>
        <Field label="Markup ×"><input inputMode="decimal" aria-label="Markup" value={prices.markup} onChange={(e) => price('markup', e.target.value)} className={cn(INPUT, 'tabular-nums')} placeholder="1.25" /></Field>
        <Field label="Selling" hint={marginText(prices.cost, prices.selling)}><input inputMode="decimal" required aria-label="Selling" value={prices.selling} onChange={(e) => price('selling', e.target.value)} className={cn(INPUT, 'font-bold tabular-nums')} placeholder="0.00" /></Field>
        {show('wholesale') && <Field label="Wholesale" hint="Optional"><input inputMode="decimal" aria-label="Wholesale" value={f.wholesalePrice} onChange={(e) => set({ wholesalePrice: e.target.value.replace(/[^\d.]/g, '') })} className={cn(INPUT, 'tabular-nums')} placeholder="—" /></Field>}
      </fieldset>
      {priceChanged && onHand > 0 && (
        <Toggle label={`Apply ${money(sym, prices.selling)} to the ${qtyText(onHand)} ${product?.unitAbbr} on hand`}
          hint="Leave off to let the stock you already have keep the price it came in at." checked={f.repriceStock} onChange={(repriceStock) => set({ repriceStock })} />
      )}

      <div className="grid gap-3 md:grid-cols-2">
        <Field label="Barcode" hint={product?.barcode ? undefined : 'Scan it, type it, or generate one to print on labels.'}>
          <div className="flex gap-1.5">
            <input name="prod-code" value={f.barcode} onChange={(e) => set({ barcode: e.target.value.trim() })} onKeyDown={(e) => e.key === 'Enter' && e.preventDefault()} className={cn(INPUT, 'min-w-0 flex-1 tabular-nums')} placeholder="Scan or type" />
            <Button type="button" variant="outline" className="h-[var(--control-h)] gap-1.5 px-3" onClick={generate} disabled={!!f.barcode}><Wand2 size={15} /> Generate</Button>
          </div>
        </Field>
        <fieldset disabled={variant} className="contents [&_:disabled]:opacity-60">
        {!svc && show('supplier') && <Field label="Preferred supplier" hint={!f.supplierId && product?.ruleSupplierName ? `${product.ruleSupplierName} by ${product.ruleSupplierWhy}, until its first order or delivery sets its own.` : undefined}><SupplierPick label="Preferred supplier" value={f.supplierId} onChange={(supplierId) => set({ supplierId })} /></Field>}
        </fieldset>
        {!svc && show('reorder') && <ReorderLevel product={product} value={{ auto: f.reorderAuto ?? true, level: f.reorderLevel, start: f.reorderStart ?? 0 }}
          onChange={(v) => set({ reorderAuto: v.auto, reorderLevel: v.level, reorderStart: v.start })} />}
        <fieldset disabled={variant} className="contents [&_:disabled]:opacity-60">
        {show('tax') && <Field label="Tax %" hint={me?.taxRegistered ? 'Leave empty for none.' : 'Not charged: the shop isn\'t registered for VAT (Settings → Tax).'}>
          <input inputMode="decimal" aria-label="Tax" value={f.taxRate} onChange={(e) => set({ taxRate: e.target.value.replace(/[^\d.]/g, '') })} className={INPUT} placeholder="0" />
        </Field>}
        </fieldset>
      </div>
      {product && show('barcodes') && <BarcodesBlock productId={product.id} onMain={(barcode) => set({ barcode })} />}
      {!product && show('barcodes') && <NewBarcodes codes={newCodes} onChange={setNewCodes} />}
      {!product && !svc && show('packs') && !units.find((u) => u.id === unitId)?.allowDecimal && (
        <NewPacks packs={newPacks} onChange={setNewPacks} unit={units.find((u) => u.id === unitId)?.abbreviation ?? ''} unitPrice={prices.selling} sym={sym} />
      )}
      {product && !svc && show('packs') && !units.find((u) => u.id === unitId)?.allowDecimal && (
        <PacksBlock productId={product.id} unit={product.unitAbbr} unitPrice={prices.selling} stockQty={product.stockQty} sym={sym} />
      )}
      {!svc && show('serial') && <fieldset disabled={variant} className="grid gap-3 disabled:opacity-60 md:grid-cols-[1fr_200px] md:items-end">
        <Toggle label="Track serial numbers" hint="Each unit sold records its serial, for warranty claims." checked={f.trackSerial} onChange={(trackSerial) => set({ trackSerial })} />
        <Field label="Warranty (months)">
          <input inputMode="numeric" aria-label="Warranty months" value={f.warrantyMonths || ''} onChange={(e) => set({ warrantyMonths: Math.min(600, Number(e.target.value.replace(/\D/g, '')) || 0) })} className={INPUT} placeholder="None" />
        </Field>
      </fieldset>}
      {!product && show('notForSale') && (
        <Toggle label="Not for sale (used in the shop)" hint="The till never offers it: a kitchen's ingredients, carrier bags, cleaning stock. Its stock is kept as usual."
          checked={!!f.notForSale} onChange={(notForSale) => set({ notForSale })} />
      )}
      {product && !svc && show('notForSale') && (
        <Toggle label="Not for sale (used in the shop)" hint="The till never offers it: a kitchen's ingredients, carrier bags, cleaning stock. Its stock is kept as usual."
          checked={!!product.notForSale} onChange={(notForSale) => void api('/admin/products/not-for-sale', { json: { productIds: [product.id], notForSale } })
            .then(() => { toast.success(notForSale ? `${product.name} is no longer offered at the till` : `${product.name} is for sale again`); refresh() })
            .catch((e) => toast.error(errMsg(e)))} />
      )}
      <ProductExtras productId={product?.id ?? 0} sourceId={sourceId} categoryId={f.categoryId} where="form" extras={extras} setExtras={setExtras} suggested={suggested} show={show} />
      {(admin || hiddenCount > 0) && (
        <div className="flex flex-wrap items-center justify-between gap-2 text-[13px] text-faint">
          <span>{hiddenCount ? `${hiddenCount} field${hiddenCount > 1 ? 's' : ''} hidden` : 'Every field shown'}</span>
          {admin && <Button type="button" variant="ghost" className="h-9 gap-1.5 px-3" onClick={() => setFieldsOpen(true)}><SlidersHorizontal size={15} /> Fields to show</Button>}
        </div>
      )}
    </FormSheet>
    {fieldsOpen && <FieldsSheet value={pf} onClose={() => setFieldsOpen(false)} />}
    </>
  )
}
