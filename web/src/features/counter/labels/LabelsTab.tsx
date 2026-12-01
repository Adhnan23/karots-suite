import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { FileText, Printer, Wand2, X } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import type { AssignBarcodeRequest, DetailRow, GeneratedBarcode, LabelRequest, TillProduct } from '@/api/types.gen'
import { Button } from '@/components/ui/button'
import { configQuery, errMsg } from '@/features/till/api'
import { sellableByWeight } from '@/features/till/cart/lines'
import { FIELD } from '@/features/till/ui'
import { money, num } from '@/lib/money'
import { cn } from '@/lib/utils'
import { ProductFind } from '../ProductFind'
import { CounterPage } from '../ui'
import { LabelPreview, printPriceLabels } from './LabelPreview'
import { BatchPick, useExpiry } from './BatchPick'
import { WeightDesigner } from './WeightDesigner'
import { LABEL_SIZES as SIZES, labelCount, saveSlot, slotDefault, slotOptions, slotValue } from './slots'

const FORMATS = ['CODE128', 'EAN13', 'EAN8', 'UPC', 'CODE39']
const COPIES = [1, 6, 12, 24]
const LABEL = 'flex flex-col gap-1.5 text-[13px] font-semibold text-muted-foreground'
const CHIP = 'rounded-pill border border-border px-3 py-1.5 text-[13px] font-semibold text-foreground aria-pressed:border-brand aria-pressed:bg-brand aria-pressed:text-brand-foreground'


/** Barcode stickers: pick a product (or type a code), check the preview, print.
 * A product sold by weight can print weight stickers instead (LBL-6). */
export function LabelsTab() {
  const cfg = useSuspenseQuery(configQuery).data
  const [p, setP] = useState<TillProduct | null>(null)
  const [fam, setFam] = useState<FamilyLabel | null>(null)
  const [kind, setKind] = useState<LabelKindKey>('price')
  const weighable = !!p && sellableByWeight(p)
  const kinds = weighable ? <KindSwitch kind={kind} set={setKind} /> : undefined
  return (
    <CounterPage flush aside={weighable && kind === 'weight'
      ? <WeightPanel title={p.name} onClear={() => setP(null)}>{kinds}<WeightDesigner key={p.id} p={p} sym={cfg.symbol} defSize={cfg.labelSize} /></WeightPanel>
      : <Designer key={p?.id ?? `f${fam?.top ?? ''}`} p={p} sym={cfg.symbol} defSize={cfg.labelSize} onClear={() => { setP(null); setFam(null) }} kinds={kinds} start={fam ?? undefined} />}>
      <ProductFind title="Labels" sym={cfg.symbol} picked={p?.id ?? null} onPick={(x) => { setFam(null); setP(x) }} filter={(x) => !x.isService}
        onFamily={(f, vs) => { setP(null); setFam(familyLabel(f, vs.map((v) => v.sellingPrice), cfg.symbol)) }} />
    </CounterPage>
  )
}

export type LabelKindKey = 'price' | 'weight'

/** Price label / Weight label — shown only for a product sold by weight. */
export function KindSwitch({ kind, set }: { kind: LabelKindKey; set: (k: LabelKindKey) => void }) {
  return (
    <div role="group" aria-label="Label kind" className="flex gap-1.5">
      {(['price', 'weight'] as const).map((k) => (
        <button key={k} type="button" aria-pressed={kind === k} onClick={() => set(k)} className={CHIP}>{k === 'price' ? 'Price label' : 'Weight label'}</button>
      ))}
    </div>
  )
}

/** The weight designer's frame: the product's name, a clear button, the switch. */
export function WeightPanel({ title, onClear, children }: { title: string; onClear?: () => void; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-4 overflow-auto p-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h2 className="font-display text-xl font-bold">{title}</h2>
          <p className="text-[13px] text-muted-foreground">Pick the batch once, then weigh each bag, type it and print.</p>
          <p className="mt-1 text-[13px] text-muted-foreground">
            At the bench on a phone: <a href="/weigh" target="_blank" rel="noopener" className="font-semibold text-foreground underline">{location.host}/weigh ↗</a>
          </p>
        </div>
        {onClear && <button type="button" aria-label="Clear product" onClick={onClear} className="text-faint hover:text-foreground"><X size={18} /></button>}
      </div>
      {children}
    </div>
  )
}

/** The fields the designer reads — a till product or an admin product row both fit. */
export type LabelProduct = Pick<TillProduct, 'id' | 'name' | 'barcode' | 'sellingPrice' | 'stockQty' | 'hasExpiry'>
/** A whole family's label: its own barcode, its name and its variants' price — a range
 * when they differ (VAR-9). */
export type FamilyLabel = { code: string; top: string; bottom: string }
export function familyLabel(f: Pick<TillProduct, 'name' | 'barcode'>, prices: string[], sym: string): FamilyLabel {
  const n = prices.map(num)
  const lo = Math.min(...n), hi = Math.max(...n)
  return { code: f.barcode ?? '', top: f.name, bottom: !n.length ? '' : lo === hi ? money(sym, lo) : `${money(sym, lo)} – ${money(sym, hi)}` }
}

/** Pick the first / second text, count and size for a product (or a typed custom
 * barcode), preview, then print to the label printer or open a printable sheet. */
export function Designer({ p, sym, defSize, onClear, kinds, start }: {
  p: LabelProduct | null; sym: string; defSize: string; onClear?: () => void; kinds?: ReactNode
  start?: FamilyLabel // a custom label filled in from a family (VAR-9)
}) {
  const qc = useQueryClient()
  const fields = useQuery({
    queryKey: ['till', 'label-fields', p?.id], queryFn: () => api<DetailRow[]>(`/till/products/${p!.id}/label-fields`), enabled: !!p,
  }).data ?? []
  const shop = useSuspenseQuery(configQuery).data.shop.name
  const [topKey, setTopKey] = useState(() => slotDefault('top', 'name'))
  const [bottomKey, setBottomKey] = useState(() => slotDefault('bottom', 'price'))
  const exp = useExpiry(p, topKey === 'expiry' || bottomKey === 'expiry')
  // Product labels pick a FIELD per line; custom labels type free text.
  const options = p ? slotOptions(p.name, money(sym, p.sellingPrice), fields, { shop, today: new Date().toLocaleDateString('en-CA'), expiry: exp.expiry }) : []
  const [top, setTop] = useState(start?.top ?? '')
  const [bottom, setBottom] = useState(start?.bottom ?? '')
  const [code, setCode] = useState(start?.code ?? '')
  const [format, setFormat] = useState('CODE128')
  const [barcode, setBarcode] = useState(p?.barcode ?? '')
  const [count, setCount] = useState(p ? labelCount(num(p.stockQty)) : 1)
  const [size, setSize] = useState(defSize)
  const [custom, setCustom] = useState(defSize)
  const [busy, setBusy] = useState(false)
  const val = (key: string) => slotValue(options, key)
  const req: LabelRequest = p
    ? { productId: barcode ? p.id : 0, code: barcode, format: 'CODE128', top: val(topKey), bottom: val(bottomKey), topKey, bottomKey, count, size: size === 'custom' ? custom : size }
    : { productId: 0, code: code.trim(), format, top, bottom, count, size: size === 'custom' ? custom : size }
  const canPrint = !!req.code

  async function generate() {
    setBusy(true)
    try {
      const g = await api<GeneratedBarcode>('/till/barcode/generate')
      const body: AssignBarcodeRequest = { barcode: g.barcode }
      await api(`/till/products/${p!.id}/barcode`, { json: body })
      setBarcode(g.barcode)
      toast.success(`Barcode ${g.barcode} saved to ${p!.name}`)
      void qc.invalidateQueries({ queryKey: ['till', 'search'] })
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }

  async function print() {
    setBusy(true)
    try {
      await printPriceLabels(req)
      toast.success(`${count} label${count === 1 ? '' : 's'} sent to the printer`)
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }

  const slot = (which: 'top' | 'bottom', value: string, set: (v: string) => void) => (
    <select aria-label={which === 'top' ? 'First text' : 'Second text'} value={options.some((o) => o.key === value) ? value : 'none'}
      onChange={(e) => { set(e.target.value); saveSlot(which, e.target.value) }} className={cn(FIELD, 'appearance-auto')}>
      {options.map((o) => <option key={o.key} value={o.key} disabled={o.disabled}>{o.label}{o.value && o.key !== 'none' ? ` — ${o.value}` : ''}</option>)}
    </select>
  )

  return (
    <div className="flex flex-col gap-4 overflow-auto p-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h2 className="font-display text-xl font-bold">{p ? p.name : 'Custom label'}</h2>
          <p className="text-[13px] text-muted-foreground">{p ? 'Choose the two texts the label shows.' : 'Pick a product on the left, or type any barcode.'}</p>
        </div>
        {p && onClear && <button type="button" aria-label="Clear product" onClick={onClear} className="text-faint hover:text-foreground"><X size={18} /></button>}
      </div>

      {kinds}
      <div className="rounded-[var(--radius-sm)] bg-muted py-5">
        {/* No barcode yet: the label still previews its texts; the empty middle says why. */}
        <div className="relative">
          <LabelPreview req={req} />
          {p && !barcode && (
            <span className="absolute top-[42%] left-1/2 -translate-x-1/2 -translate-y-1/2 rounded-pill border-2 border-dashed border-warning bg-card px-3 py-1 text-[13px] font-semibold text-warning">No barcode yet</span>
          )}
        </div>
      </div>

      {p && !barcode && (
        <div className="flex items-center justify-between gap-3 rounded-[var(--radius-sm)] border border-warning px-3 py-2 text-[13px]">
          This product has no barcode yet.
          <Button size="sm" variant="secondary" disabled={busy} onClick={() => void generate()}><Wand2 size={14} /> Generate barcode</Button>
        </div>
      )}
      {!p && (
        <label className={LABEL}>
          Barcode
          <div className="flex gap-1.5">
            <input aria-label="Barcode" placeholder="e.g. 4791234567890" value={code} onChange={(e) => setCode(e.target.value)} className={cn(FIELD, 'min-w-0 flex-1 font-mono')} />
            <select aria-label="Barcode format" value={format} onChange={(e) => setFormat(e.target.value)} className={cn(FIELD, 'appearance-auto')}>
              {FORMATS.map((f) => <option key={f} value={f}>{f}</option>)}
            </select>
          </div>
        </label>
      )}
      <div className="grid grid-cols-2 gap-3">
        <label className={LABEL}>First text
          {p ? slot('top', topKey, setTopKey) : <input aria-label="First text" placeholder="e.g. item or model" value={top} onChange={(e) => setTop(e.target.value)} className={FIELD} />}
        </label>
        <label className={LABEL}>Second text
          {p ? slot('bottom', bottomKey, setBottomKey) : <input aria-label="Second text" placeholder="e.g. price" value={bottom} onChange={(e) => setBottom(e.target.value)} className={FIELD} />}
        </label>
      </div>
      {exp.ask.length > 0 && (
        <label className={LABEL}>Which batch's expiry?<BatchPick lots={exp.ask} value={exp.batchId} onChange={exp.setBatch} sym={sym} /></label>
      )}
      {exp.empty && <p className="text-[13px] text-warning">No expiry date in stock — that line prints empty.</p>}
      <div className={LABEL}>
        Copies {p && <small className="font-normal">set to what's on hand — change it if you're labelling fewer</small>}
        <div className="flex items-center gap-1.5">
          {COPIES.map((n) => <button key={n} type="button" aria-pressed={count === n} onClick={() => setCount(n)} className={CHIP}>{n}</button>)}
          <input aria-label="Copies" inputMode="numeric" value={count} onChange={(e) => setCount(Math.min(200, Number(e.target.value.replace(/\D/g, '')) || 1))}
            className={cn(FIELD, 'w-20 text-center tabular-nums')} />
        </div>
      </div>
      <div className={LABEL}>
        Sticker size (mm)
        <div className="flex flex-wrap items-center gap-1.5">
          {[...new Set([defSize, ...SIZES])].map((s) => (
            <button key={s} type="button" aria-pressed={size === s} onClick={() => setSize(s)} className={CHIP}>
              {s.replace('x', ' × ')}{s === defSize && <small className="ml-1 opacity-70">default</small>}
            </button>
          ))}
          <button type="button" aria-pressed={size === 'custom'} onClick={() => setSize('custom')} className={CHIP}>Custom</button>
          {size === 'custom' && (
            <input aria-label="Custom size" placeholder="W x H (mm)" value={custom} onChange={(e) => setCustom(e.target.value.replace(/[^\dx]/gi, '').toLowerCase())}
              className={cn(FIELD, 'h-9 w-28 text-center tabular-nums')} />
          )}
        </div>
      </div>
      {/* Pinned to the panel's foot: on a short screen the settings scroll, Print stays in reach. */}
      <div className="sticky bottom-0 -mx-5 -mb-5 mt-auto flex gap-2 border-t border-border bg-card px-5 py-3">
        <Button size="lg" onClick={() => void print()} disabled={busy || !canPrint} className="h-12 flex-1 text-[15px]">
          <Printer size={18} /> {canPrint ? `Print ${count} label${count === 1 ? '' : 's'}` : p ? 'Needs a barcode first' : 'Type a barcode to print'}
        </Button>
        {/* No label printer? The same labels as a page for any printer. */}
        <a aria-disabled={!canPrint} target="_blank" rel="noopener" title="Printable sheet for an ordinary printer"
          href={`/print/labels?${new URLSearchParams({ productId: String(req.productId), code: req.code, format: req.format, top: req.top, bottom: req.bottom, topKey: req.topKey ?? '', bottomKey: req.bottomKey ?? '', count: String(count), size: req.size })}`}
          className="flex h-12 items-center gap-1.5 rounded-lg border border-border px-4 text-sm font-semibold aria-disabled:pointer-events-none aria-disabled:opacity-40 hover:bg-muted">
          <FileText size={16} /> Sheet ↗
        </a>
      </div>
    </div>
  )
}
