import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query'
import { extraBody, type Extras, ProductAssists } from '@/features/admin/products/ProductExtras'
import { Plus, Search, X } from 'lucide-react'
import { type ReactNode, useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import type { IntakeProductRequest, StockLine, TillProduct } from '@/api/types.gen'
import { Button } from '@/components/ui/button'
import { Seg } from '@/features/till/bits'
import { errMsg, searchQuery } from '@/features/till/api'
import { FIELD } from '@/features/till/ui'
import { money, num, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { UnknownScan } from './UnknownScan'
import { VariantGrid } from './VariantGrid'
import { followFamilyPrice } from './familyPrice'
import { QtyStepper } from './QtyStepper'
import { type Current, lineDiscount, lineGross, lineNet, lineSize, marginHint } from './totals'

const CELL = cn(FIELD, 'h-9 min-w-0 px-2 text-right tabular-nums')
const blank = (p: TillProduct, prices: boolean, cost = ''): StockLine => ({
  productId: p.id, name: p.name, ordered: '', quantity: '1', freeQty: '', costPrice: cost, sellingPrice: prices ? p.sellingPrice : '', expiryDate: '',
  discount: '', discountType: 'fixed', packSize: '',
})
const dec = (v: string) => v.replace(/[^\d.]/g, '')

/** The delivery / order lines: scan or search to add, type the numbers in place.
 * The admin passes `onAdd` (prefill a line, e.g. its current cost) and `current`
 * (each product's cost and price now), which turns on the margin guard. shelf={false}: the goods
 * never reach a shelf (they go straight out, STK-25), so there's no selling price or expiry to type. */
export function LineEditor({ lines, onChange, withPrices, sym, fromOrder, onAdd, current, shelf = true }: {
  lines: StockLine[]; onChange: (l: StockLine[]) => void; withPrices: boolean; sym: string; fromOrder: boolean
  onAdd?: (p: TillProduct) => Promise<Partial<StockLine>>; current?: Record<number, Current>; shelf?: boolean
}) {
  const wide = shelf ? 'md:grid-cols-[minmax(0,1fr)_112px_52px_76px_76px_24px]' : 'md:grid-cols-[minmax(0,1fr)_112px_52px_76px_24px]'
  const [q, setQ] = useState('')
  const [newName, setNewName] = useState<string | null>(null)
  const [grid, setGrid] = useState<TillProduct | null>(null) // a family picked: how many of each (VAR-19)
  const qc = useQueryClient()
  const hits = useQuery({ ...searchQuery(q, false, true), placeholderData: keepPreviousData }).data?.items.filter((p) => !p.isService) ?? []
  const set = (i: number, patch: Partial<StockLine>) => onChange(followFamilyPrice(lines, lines.map((l, j) => (j === i ? { ...l, ...patch } : l)), i,
    (id) => qc.getQueryData<TillProduct>(['till', 'product', id])))
  const add = async (p: TillProduct, cost?: string) => {
    setQ('')
    if (p.isFamily) return setGrid(p)
    await addMany([{ product: p, qty: 1 }], cost)
  }
  // Each variant its own line (VAR-19); one already on the list gets more.
  const addMany = async (got: { product: TillProduct; qty: number }[], cost?: string) => {
    let next = lines
    for (const { product: p, qty } of got) {
      const at = next.findIndex((l) => l.productId === p.id)
      if (at >= 0) { next = next.map((l, j) => (j === at ? { ...l, quantity: String(num(l.quantity) + qty) } : l)); continue }
      const extra = onAdd ? await onAdd(p).catch(() => ({})) : {}
      next = [...next, { ...blank(p, withPrices, cost), ...extra, quantity: String(qty) }]
    }
    onChange(next)
  }
  const addTop = async () => {
    const fresh = (await qc.query(searchQuery(q, false, true))).items.filter((p) => !p.isService) // a scan's Enter beats the list
    if (fresh[0]) void add(fresh[0])
    else { setNewName(q.trim()); setQ('') } // close the results: they'd cover the new-product row
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col px-5">
      <div className="mb-2 flex items-center gap-2">
      <div className="relative min-w-0 flex-1">
        <Search size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-faint" />
        <input autoFocus aria-label="Add a product" placeholder="Scan or type to add a product" autoComplete="off" value={q}
          onChange={(e) => setQ(e.target.value)} onKeyDown={(e) => e.key === 'Enter' && q.trim() && void addTop()} className={cn(FIELD, 'w-full pl-9')} />
        {q.trim() && (
          <ul className="absolute inset-x-0 top-full z-10 mt-1 max-h-60 overflow-auto rounded-[var(--radius-sm)] border border-border bg-card p-1 shadow-[var(--shadow)]">
            {hits.slice(0, 8).map((p) => (
              <li key={p.id}>
                <button type="button" onClick={() => void add(p)} className="flex w-full justify-between gap-3 rounded-md px-2.5 py-1.5 text-left text-[13px] hover:bg-muted">
                  <span className="truncate">{p.name}</span><small className="text-muted-foreground tabular-nums">{qtyText(p.stockQty)} {p.unitAbbr}</small>
                </button>
              </li>
            ))}
            <li>
              <button type="button" onClick={() => { setNewName(q.trim()); setQ('') }} className="flex w-full items-center gap-1.5 rounded-md px-2.5 py-1.5 text-left text-[13px] font-semibold text-brand hover:bg-muted">
                <Plus size={14} /> New product “{q.trim()}”
              </button>
            </li>
          </ul>
        )}
      </div>
      <Button type="button" variant="outline" className="h-10 shrink-0 gap-1.5 px-3" onClick={() => { setNewName(q.trim()); setQ('') }}><Plus size={15} /> New product</Button>
      </div>
      {grid && <VariantGrid familyId={grid.familyId ?? 0} name={grid.name} onAdd={(got) => void addMany(got)} onClose={() => setGrid(null)} />}
      {newName !== null && <NewProduct key={newName} name={newName} wanted={!withPrices} onDone={(p, cost) => { setNewName(null); setQ(''); if (p) void add(p, cost) }} />}
      <div className={cn('items-center gap-1.5 px-1 pb-1 text-[11.5px] font-semibold text-muted-foreground',
        withPrices ? cn('hidden md:grid', wide) : 'grid grid-cols-[minmax(0,1fr)_112px_24px]')}>
        <span>Item</span><span className="text-right">Qty</span>
        {withPrices && <><span className="text-right">Free</span><span className="text-right">Cost</span>{shelf && <span className="text-right">Sell</span>}</>}
        <span />
      </div>
      <ul aria-label="Lines" className="flex min-h-0 flex-1 flex-col gap-1 overflow-auto pb-2">
        {lines.length === 0 && <li className="m-auto p-6 text-center text-faint">{fromOrder ? 'Loading the order…' : 'Nothing added yet. Not in the catalogue? Add it with New product, and tidy it up later under Items to review.'}</li>}
        {lines.map((l, i) => (
          <li key={l.productId} className="rounded-[var(--radius-sm)] bg-muted px-2 py-1.5">
           {/* Phone (admin at 360px): name + remove on top, the four numbers under it with captions. */}
           <div className={cn('grid items-center gap-1.5', withPrices ? cn(shelf ? 'grid-cols-[repeat(4,minmax(0,1fr))_24px]' : 'grid-cols-[repeat(3,minmax(0,1fr))_24px]', wide) : 'grid-cols-[minmax(0,1fr)_112px_24px]')}>
            <span className={cn('min-w-0', withPrices && (shelf ? 'col-span-4' : 'col-span-3'), withPrices && 'md:col-span-1')}>
              <b className="block truncate text-[13px]">{l.name}</b>
              {l.ordered && <small className="text-muted-foreground tabular-nums">ordered {qtyText(l.ordered)}</small>}
              {l.ordered && num(l.quantity) * lineSize(l) !== num(l.ordered) && (
                <small className={cn('ml-1.5 font-bold tabular-nums', num(l.quantity) * lineSize(l) < num(l.ordered) ? 'text-warning' : 'text-brand')}>
                  {num(l.quantity) * lineSize(l) < num(l.ordered) ? `${qtyText(num(l.ordered) - num(l.quantity) * lineSize(l))} short` : `${qtyText(num(l.quantity) * lineSize(l) - num(l.ordered))} extra`}
                </small>
              )}
              <PackIn l={l} onPick={(size) => set(i, packSwitch(l, size))} />
            </span>
            <button type="button" aria-label={`Remove ${l.name}`} onClick={() => onChange(lines.filter((_, j) => j !== i))} className={cn('order-last text-faint hover:text-danger', withPrices && 'phone:order-none')}><X size={15} /></button>
            <Cell caption="Qty" on={withPrices}><QtyStepper label={`Quantity of ${l.name}`} name={l.name} value={l.quantity} onChange={(v) => set(i, { quantity: v })} /></Cell>
            {withPrices && (
              <>
                <Cell caption="Free" on><input aria-label={`Free ${l.name}`} inputMode="decimal" placeholder="0" value={l.freeQty} onChange={(e) => set(i, { freeQty: dec(e.target.value) })} className={CELL} /></Cell>
                <Cell caption="Cost" on><input aria-label={`Cost of ${l.name}`} inputMode="decimal" placeholder="cost" value={l.costPrice} onChange={(e) => set(i, { costPrice: dec(e.target.value) })}
                  className={cn(CELL, !(num(l.costPrice) > 0) && 'border-warning')} /></Cell>
                {shelf && <Cell caption="Sell" on><input aria-label={`Selling price of ${l.name}`} inputMode="decimal" placeholder="same" value={l.sellingPrice} onChange={(e) => set(i, { sellingPrice: dec(e.target.value) })} className={CELL} /></Cell>}
              </>
            )}
           </div>
            {withPrices && (
              <div className="mt-1 flex flex-wrap items-center gap-1.5 text-[12px] text-muted-foreground">
                Discount
                <input aria-label={`Discount on ${l.name}`} inputMode="decimal" placeholder="0" value={l.discount} onChange={(e) => set(i, { discount: dec(e.target.value) })} className={cn(CELL, 'h-7 w-16')} />
                <Seg label={`Discount type for ${l.name}`} value={l.discountType === 'percent' ? 'percent' : 'fixed'} onChange={(t) => set(i, { discountType: t })}
                  options={[['fixed', `${sym}/${lineSize(l) > 1 ? 'pack' : 'unit'}`], ['percent', '%']]} />
                {shelf && <>
                  <span className="ml-2">Expires</span>
                  <input type="date" aria-label={`Expiry of ${l.name}`} value={l.expiryDate} onChange={(e) => set(i, { expiryDate: e.target.value })} className={cn(FIELD, 'h-7 w-[140px] px-2 text-[12px]')} />
                </>}
                {lineGross(l) > 0 && (
                  <b className="ml-auto text-[13px] text-foreground tabular-nums">
                    {lineDiscount(l) > 0 && <s className="mr-1.5 font-normal text-muted-foreground">{money(sym, lineGross(l))}</s>}
                    {money(sym, lineNet(l))}
                  </b>
                )}
              </div>
            )}
            {withPrices && shelf && <PriceFor l={l} onPick={(priceFor) => set(i, { priceFor })} />}
            {withPrices && <MarginHint l={l} cur={current?.[l.productId]} sym={sym} onUse={(v) => set(i, { sellingPrice: v })} />}
          </li>
        ))}
      </ul>
    </div>
  )
}

/** Switch what the line counts in, keeping the cost the same per unit. */
export function packSwitch(l: StockLine, size: number): Partial<StockLine> {
  const cost = num(l.costPrice) > 0 ? ((num(l.costPrice) / lineSize(l)) * (size > 1 ? size : 1)).toFixed(2) : l.costPrice
  return { packSize: size > 1 ? String(size) : '', costPrice: cost }
}

/** "in pcs · Card ×12 · Box ×120" for a product sold by the pack: qty, free and
 * cost are then per pack (the selling price stays per unit). */
function PackIn({ l, onPick }: { l: StockLine; onPick: (size: number) => void }) {
  const p = useQuery({ queryKey: ['till', 'product', l.productId], queryFn: () => api<TillProduct>(`/till/products/${l.productId}`), staleTime: 60_000 }).data
  if (!p?.packs.length) return null
  const opts: [string, string][] = [['1', p.unitAbbr], ...p.packs.slice(0, 3).map((k): [string, string] => [qtyText(k.size), `${k.name} ×${qtyText(k.size)}`])]
  return (
    <span className="mt-0.5 flex items-center gap-1.5 text-[11.5px] text-muted-foreground">
      in <Seg label={`Count ${l.name} in`} value={String(lineSize(l))} options={opts} onChange={(v) => onPick(num(v))} />
    </span>
  )
}

/** A new selling price on a variant that follows its family: for the whole family,
 * or only this one (VAR-17) — asked on the line, never a toast. */
function PriceFor({ l, onPick }: { l: StockLine; onPick: (v: string) => void }) {
  const p = useQuery({ queryKey: ['till', 'product', l.productId], queryFn: () => api<TillProduct>(`/till/products/${l.productId}`), staleTime: 60_000 }).data
  if (!p?.familyId || p.ownPrice || !(num(l.sellingPrice) > 0) || num(l.sellingPrice) === num(p.sellingPrice)) return null
  return (
    <span className="mt-1 flex flex-wrap items-center gap-1.5 text-[12px] font-semibold text-muted-foreground">
      New price for
      <Seg label={`New price of ${l.name} for`} value={l.priceFor === 'family' ? 'family' : 'one'} onChange={(v) => onPick(v === 'family' ? 'family' : '')}
        options={[['family', 'the whole family'], ['one', 'only this one']]} />
    </span>
  )
}

/** A number cell; on a phone it gets a caption (the column header is hidden there). */
function Cell({ caption, on, children }: { caption: string; on: boolean; children: ReactNode }) {
  if (!on) return children
  return (
    <span className="col-span-2 flex min-w-0 flex-col gap-0.5 md:contents">
      <small className="text-[10.5px] font-semibold text-faint md:hidden">{caption}</small>
      {children}
    </span>
  )
}

function MarginHint({ l, cur, sym, onUse }: { l: StockLine; cur?: Current; sym: string; onUse: (v: string) => void }) {
  const suggest = marginHint(l, cur)
  if (suggest === null) return null
  return (
    <p className="mt-1 flex flex-wrap items-center gap-2 rounded-md bg-[color-mix(in_srgb,var(--warning)_14%,transparent)] px-2 py-1 text-[12px] font-semibold text-warning">
      Sells under its usual markup{cur && num(cur.sell) > 0 && ` (now ${money(sym, cur.sell)})`}
      <button type="button" onClick={() => onUse(suggest.toFixed(2))} className="rounded-pill bg-card px-2 py-0.5 text-foreground">Use {money(sym, suggest)}</button>
    </p>
  )
}

function NewProduct({ name, wanted, onDone }: { name: string; wanted: boolean; onDone: (p: TillProduct | null, cost?: string) => void }) {
  // A scanned code that found nothing is the new product's barcode, not its name.
  const scanned = /^\d{6,}$/.test(name)
  const [f, setF] = useState({ name: scanned ? '' : name, barcode: scanned ? name : '', cost: '', sell: '', unitId: 0 })
  const [extras, setExtras] = useState<Extras>({})
  const [busy, setBusy] = useState(false)
  const [asking, setAsking] = useState(scanned)
  async function save() {
    setBusy(true)
    try {
      const body: IntakeProductRequest = { name: f.name, barcode: f.barcode, costPrice: f.cost, sellingPrice: f.sell, unitId: f.unitId, wanted, extra: extraBody(extras) }
      const p = await api<TillProduct>('/till/intake-products', { json: body })
      toast.success(`${p.name} added to the catalogue`)
      onDone(p, wanted ? '' : f.cost)
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }
  if (asking) return <UnknownScan code={name} onLinked={(p) => onDone(p)} onNew={() => setAsking(false)} onCancel={() => onDone(null)} />
  return (
    <div className="mb-2 flex flex-wrap items-center gap-1.5 rounded-[var(--radius-sm)] border border-brand p-2">
      <input autoFocus aria-label="New product name" placeholder="Name" value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} className={cn(FIELD, 'h-9 min-w-[160px] flex-1')} />
      <input aria-label="New product barcode" placeholder="Barcode" value={f.barcode} onChange={(e) => setF({ ...f, barcode: e.target.value })} className={cn(FIELD, 'h-9 w-32')} />
      {!wanted && (
        <>
          <input aria-label="New product cost" inputMode="decimal" placeholder="Cost" value={f.cost} onChange={(e) => setF({ ...f, cost: e.target.value })} className={cn(FIELD, 'h-9 w-20')} />
          <input aria-label="New product selling price" inputMode="decimal" placeholder="Sell" value={f.sell} onChange={(e) => setF({ ...f, sell: e.target.value })} className={cn(FIELD, 'h-9 w-20')} />
        </>
      )}
      <Button size="sm" disabled={busy} onClick={() => void save()}>Add</Button>
      <Button size="sm" variant="ghost" onClick={() => onDone(null)}>Cancel</Button>
      <div className="w-full empty:hidden"><ProductAssists name={f.name} barcode={f.barcode} where="purchase" setExtras={setExtras}
        onFill={(p) => setF((x) => ({ ...x, ...(p.name && { name: p.name }), ...(p.unitId && { unitId: p.unitId }) }))} /></div>
    </div>
  )
}
