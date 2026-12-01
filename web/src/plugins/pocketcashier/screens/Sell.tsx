import { Info, ScanBarcode, Search } from 'lucide-react'
import { useCallback, useState } from 'react'
import type { CopyProduct, Lot, TillCopy } from '@/api/types.gen'
import type { Action } from '@/features/till/cart/store'
import type { TillState } from '@/features/till/cart/types'
import { money, num, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { CARD, GLASS } from '../bits'
import { byBarcode, search, sellable } from '../catalog'
import { refresh } from '../sync'
import { addFlow, weightFlow } from '../addFlow'
import { decodeWeight } from '@/features/print/labels/weightCode'
import { NOT_BY_WEIGHT } from '@/features/till/catalog/useAddWeight'
import { notForSaleText } from '@/features/till/catalog/useAddProduct'
import { usePhoneTill } from '../tillApi'
import { slots, type TillMenuRoot } from '@/plugins/slots'
import { InfoSheet } from './InfoSheet'
import { PackSheet } from './PackSheet'
import { VariantSheet } from './VariantSheet'
import { familyByBarcode, foldRows, priceSpan, type PhoneFamily } from '../families'
import { PriceSheet } from './PriceSheet'
import { QuickItemSheet } from './QuickItemSheet'
import { UnknownCodeSheet } from './UnknownCodeSheet'
import { Scanner } from './Scanner'
import { BarePanel, PluginPanel } from './PluginPanel'
import { phoneActions, type PhoneAction } from './phoneActions'

type Pick = { kind: 'price' | 'pack'; product: CopyProduct; lots: Lot[]; units?: number; lot?: Lot }

/** Search, scan or tap a category, tap to add. Stock is the copy's ("about")
 * when the PC is down. */
export function Sell({ copy, cart, dispatch, live, families = [] }: { copy: TillCopy; cart: TillState; dispatch: (a: Action) => void; live: boolean; families?: PhoneFamily[] }) {
  const [fam, setFam] = useState<PhoneFamily | null>(null) // a family's picker (PKT-17)
  const [text, setText] = useState('')
  const [cat, setCat] = useState(0)
  const [scan, setScan] = useState(false)
  const [miss, setMiss] = useState('')
  const [pick, setPick] = useState<Pick | null>(null)
  const [info, setInfo] = useState<CopyProduct | null>(null)
  const till = usePhoneTill()
  const [menu, setMenu] = useState<{ root: TillMenuRoot; product?: CopyProduct } | null>(null)
  const [action, setAction] = useState<{ item: PhoneAction; text: string } | null>(null)
  const add = useCallback((p: CopyProduct, packId?: number) => {
    if (p.notForSale) return setMiss(notForSaleText(p.name)) // a scan adds nothing (SALE-57)
    const claimed = slots.tillMenu.find((m) => m.claims?.(p))
    if (claimed) return setMenu({ root: claimed, product: p })
    const step = addFlow(copy, p, packId)
    if (step.kind === 'add') dispatch({ type: 'add', product: p, lots: step.lots, units: step.units })
    else setPick({ ...step, product: p })
  }, [copy, dispatch])
  // After Which price?, a product sold by the pack still asks how (as the PC).
  const lotPicked = (pk: Pick, lot: Lot) => {
    if (!pk.units && pk.product.packs.length && !pk.product.isService) return setPick({ kind: 'pack', product: pk.product, lots: pk.lots, lot })
    setPick(null)
    dispatch({ type: 'add', product: pk.product, lot, lots: pk.lots, units: pk.units })
  }
  const [quick, setQuick] = useState<{ name: string; barcode: string } | null>(null)
  // A code nothing has: an item's other barcode, or a new item (the PC's prompt).
  const [unknown, setUnknown] = useState('')
  const code = useCallback((c: string) => {
    setScan(false)
    const ticket = phoneActions().find((a) => a.claimsText?.(c))
    if (ticket) {
      setText('')
      return setAction({ item: ticket, text: c })
    }
    const w = decodeWeight(c)
    if (w) {
      setText('')
      const p = copy.products.find((x) => x.id === w.productId)
      // A product whose own barcode looks like a weight code scans as that product.
      const own = !p ? byBarcode(copy, c) : null
      if (own) { setMiss(''); return add(own.product, own.packId) }
      if (p?.notForSale) return setMiss(notForSaleText(p.name))
      const step = p && weightFlow(copy, p, w)
      if (!p || !step) return setMiss(NOT_BY_WEIGHT)
      setMiss('')
      if (step.kind === 'add') dispatch({ type: 'add', product: p, lot: step.lot, lots: step.lots, units: step.units, whole: step.whole })
      else setPick({ ...step, product: p })
      return
    }
    const hit = byBarcode(copy, c)
    const family = hit ? undefined : familyByBarcode(families, c)
    if (family) { setText(''); setMiss(''); return setFam(family) }
    const found = hit ? [] : search(copy, c)
    if (hit && !sellable(hit.product)) setMiss(`${hit.product.name}: sell this one at the counter`)
    else if (hit || found.length === 1) {
      if (hit) add(hit.product, hit.packId)
      else add(found[0])
      setText('')
      setMiss('')
    } else if (!found.length) {
      setText('')
      setMiss('')
      // A code: an item's other barcode, or a new item. A name: a new item (as the PC).
      if (/^\d+$/.test(c.trim())) setUnknown(c.trim())
      else setQuick({ name: c.trim(), barcode: '' })
    }
  }, [copy, add, dispatch, families])
  const inCart = (id: number) => cart.lines.filter((l) => l.productId === id).reduce((n, l) => n + l.qty, 0)
  const rows = foldRows(search(copy, text, cat), families, text)
  const wholesale = cart.saleType === 'wholesale'

  return (
    <>
      <form className={cn(CARD, 'mx-3 flex h-[42px] items-center gap-2 px-3')} onSubmit={(e) => { e.preventDefault(); if (text.trim()) code(text) }}>
        <Search size={16} className="text-faint" />
        <input aria-label="Search or scan" placeholder="Search or scan…" value={text} onChange={(e) => { setText(e.target.value); setMiss('') }} enterKeyHint="search"
          className="h-full min-w-0 flex-1 bg-transparent text-[15px] outline-none placeholder:text-faint" />
        <button type="button" aria-label="Scan with the camera" onClick={() => setScan(true)} className="text-foreground"><ScanBarcode size={20} /></button>
      </form>
      <div className="mx-3 mt-1.5 flex items-center gap-2">
        {miss && <p role="alert" className="min-w-0 flex-1 text-sm font-semibold text-destructive">{miss}</p>}
        <button type="button" onClick={() => { setQuick({ name: '', barcode: '' }); setMiss('') }}
          title="Sell an item that isn't in the catalogue yet"
          className="ml-auto shrink-0 rounded-pill bg-muted px-3 py-1.5 text-xs font-bold text-muted-foreground">
          + Quick item
        </button>
      </div>
      {slots.tillMenu.length > 0 && (
        <div role="group" aria-label="Plugin menus" className="flex gap-1.5 overflow-x-auto px-3 pt-2.5">
          {slots.tillMenu.map((m) => (
            <button key={m.key} type="button" onClick={() => setMenu({ root: m })} className="min-h-9 shrink-0 whitespace-nowrap rounded-pill bg-brand-soft px-3 text-[13px] font-bold">
              {m.emoji} {m.label}
            </button>
          ))}
        </div>
      )}
      <div className="flex gap-1.5 overflow-x-auto px-3 pt-2.5 pb-1">
        {[{ id: 0, name: 'All' }, ...copy.categories].map((c) => (
          <button key={c.id} type="button" aria-pressed={cat === c.id} onClick={() => setCat(c.id)}
            className="shrink-0 whitespace-nowrap rounded-pill bg-muted px-3 py-1.5 text-xs font-semibold text-muted-foreground aria-pressed:bg-selected aria-pressed:text-selected-foreground">{c.name}</button>
        ))}
      </div>
      <ul aria-label="Products" className="flex flex-1 flex-col gap-[7px] overflow-y-auto px-3 py-1.5">
        {rows.map((r) => {
          if ('family' in r) {
            const [lo, hi] = priceSpan(r.variants, wholesale)
            const all = copy.products.filter((p) => r.family.variants.some((v) => v.productId === p.id))
            const stock = all.reduce((t, p) => t + num(p.stockQty), 0)
            const n = all.reduce((t, p) => t + inCart(p.id), 0)
            return (
              <li key={`f${r.family.id}`}>
                <button type="button" onClick={() => setFam(r.family)} className={cn('flex w-full items-center gap-2.5 rounded-[var(--radius-sm)] border border-border bg-card px-2.5 py-2 text-left shadow-sm', GLASS)}>
                  <span className="grid size-[34px] shrink-0 place-items-center rounded-[var(--radius-sm)] bg-brand-soft text-[17px]">{r.variants[0].emoji || r.family.name.slice(0, 1)}</span>
                  <span className="min-w-0">
                    <span className="flex items-center gap-1.5 truncate text-[13.5px] font-bold">{r.family.name}<span className="rounded-pill bg-brand-soft px-1.5 text-[10.5px] font-semibold">{r.family.variants.length} variants</span></span>
                    <span className="block text-[11.5px] text-muted-foreground">Stock {live ? qtyText(stock) : `~${qtyText(stock)} (copy)`} · pick which one</span>
                  </span>
                  <span className="ml-auto shrink-0 text-right text-[13.5px] font-bold tabular-nums">
                    {lo === hi ? money(copy.symbol, lo) : `${money(copy.symbol, lo)}+`}
                    {n > 0 && <span className="ml-1.5 inline-grid h-[22px] min-w-[22px] place-items-center rounded-pill bg-brand px-1 text-[11.5px] font-extrabold text-brand-foreground">{qtyText(n)}</span>}
                  </span>
                </button>
              </li>
            )
          }
          const p = r.product
          const n = inCart(p.id)
          const stock = num(p.stockQty)
          return (
            <li key={p.id} className="relative">
              <button type="button" onClick={() => add(p)} className={cn('flex w-full items-center gap-2.5 rounded-[var(--radius-sm)] border border-border bg-card px-2.5 py-2 text-left shadow-sm', GLASS)}>
                <span className="grid size-[34px] shrink-0 place-items-center rounded-[var(--radius-sm)] bg-brand-soft text-[17px]">{p.emoji || p.name.slice(0, 1)}</span>
                <span className="min-w-0">
                  <span className="block truncate text-[13.5px] font-bold">{p.name}</span>
                  {!p.isService && (
                    <span className={cn('block text-[11.5px] text-muted-foreground', p.lowStock && !p.stockFrozen && 'font-semibold text-warning')}>
                      {p.stockFrozen ? 'Stock frozen' : <>Stock {live ? qtyText(stock) : `~${qtyText(stock)} (copy)`}{p.lowStock ? ' · low' : ''}</>}
                    </span>
                  )}
                </span>
                <span className="ml-auto shrink-0 text-right text-[13.5px] font-bold tabular-nums">
                  {money(copy.symbol, cart.saleType === 'wholesale' && num(p.wholesalePrice) > 0 ? p.wholesalePrice : p.sellingPrice)}
                  {n > 0 && <span className="ml-1.5 inline-grid h-[22px] min-w-[22px] place-items-center rounded-pill bg-brand px-1 text-[11.5px] font-extrabold text-brand-foreground">{qtyText(n)}</span>}
                </span>
                <span className="w-7 shrink-0" />
              </button>
              <button type="button" aria-label={`About ${p.name}`} onClick={() => setInfo(p)}
                className="absolute top-1/2 right-1.5 grid size-7 -translate-y-1/2 place-items-center rounded-full text-faint"><Info size={16} /></button>
            </li>
          )
        })}
        {!rows.length && <li className="py-8 text-center text-sm text-muted-foreground">Nothing matches “{text}”</li>}
      </ul>
      {menu && till && (
        <PluginPanel title={menu.root.label} onClose={() => setMenu(null)}>
          <menu.root.Panel till={till} product={menu.product} onDone={() => setMenu(null)} />
        </PluginPanel>
      )}
      {action && till && (
        <BarePanel><action.item.Panel till={till} text={action.text} onClose={() => setAction(null)} /></BarePanel>
      )}
      {scan && <Scanner onCode={code} onClose={() => setScan(false)} />}
      {unknown && (
        <UnknownCodeSheet code={unknown} copy={copy} live={live} onClose={() => setUnknown('')}
          onNew={() => { setQuick({ name: '', barcode: unknown }); setUnknown('') }}
          onGiven={(p) => { add(p); void refresh() }} />
      )}
      {quick && (
        <QuickItemSheet {...quick} live={live} onClose={() => setQuick(null)}
          onAdded={(p, qty) => { dispatch({ type: 'quickSet', product: p, qty }); setText(''); void refresh() }} />
      )}
      {fam && <VariantSheet family={fam} copy={copy} live={live} onClose={() => setFam(null)} onPick={(p) => { setFam(null); add(p) }} />}
      {info && <InfoSheet product={info} copy={copy} live={live} onAdd={() => add(info)} onClose={() => setInfo(null)} />}
      {pick?.kind === 'price' && <PriceSheet product={pick.product} lots={pick.lots} sym={copy.symbol} onPick={(l) => lotPicked(pick, l)} onClose={() => setPick(null)} />}
      {pick?.kind === 'pack' && (
        <PackSheet product={pick.product} lot={pick.lot} saleType={cart.saleType} sym={copy.symbol} onClose={() => setPick(null)}
          onUnits={(units) => { setPick(null); dispatch({ type: 'add', product: pick.product, lot: pick.lot, lots: pick.lots, units }) }} />
      )}
    </>
  )
}
