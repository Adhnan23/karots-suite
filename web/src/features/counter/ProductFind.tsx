import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query'
import { Search } from 'lucide-react'
import { useState } from 'react'
import type { TillProduct } from '@/api/types.gen'
import { decodeWeight, type WeightCode } from '@/features/print/labels/weightCode'
import { money, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { searchQuery } from '@/features/till/api'
import { tillFamilyQuery } from '@/features/till/variants/pick'
import { variantName } from '@/features/admin/families/group'
import { FIELD } from '@/features/till/ui'
import { PaneTitle } from './ui'

/** Find a product: type or scan, ↑/↓ to move, Enter to pick. */
export function ProductFind({ title, sym, picked, onPick, filter, onWeight, onFamily }: {
  title: string
  sym: string
  picked: number | null
  onPick: (p: TillProduct) => void
  filter?: (p: TillProduct) => boolean
  onWeight?: (w: WeightCode) => void // a scanned weight sticker (LBL-8); without it the code is just searched
  onFamily?: (family: TillProduct, variants: TillProduct[]) => void // an open family can be picked whole (a label for its own barcode)
}) {
  const [q, setQ] = useState('')
  const [cur, setCur] = useState(0)
  // A family picked (or its barcode scanned) opens in the list: its variants to pick from (VAR-20).
  const [fam, setFam] = useState<TillProduct | null>(null)
  const res = useQuery({ ...searchQuery(q, false, true), placeholderData: keepPreviousData })
  const variants = useQuery({ ...tillFamilyQuery(fam?.familyId ?? 0), enabled: !!fam }).data?.variants.map((v) => v.product)
  const ok = (p: TillProduct) => p.isFamily || !filter || filter(p)
  const items = fam ? (variants ?? []).filter(ok) : q.trim() ? (res.data?.items ?? []).filter(ok) : []
  const pick = (p: TillProduct | undefined) => {
    if (!p) return
    if (p.isFamily) { setFam(p); setCur(0); return }
    onPick(p)
  }
  const qc = useQueryClient()
  // A scan types the code and hits Enter before the list catches up: resolve the
  // top hit for exactly what's typed. ↑/↓ means the user chose from what they see.
  const pickEnter = async () => {
    const w = onWeight && decodeWeight(q)
    if (w) { setQ(''); return onWeight!(w) }
    if (cur > 0) return pick(items[cur])
    if (fam) return pick(items[0])
    const fresh = (await qc.query(searchQuery(q, false, true))).items.filter(ok)
    pick(fresh[0])
  }
  return (
    <>
      <PaneTitle title={title} />
      <div className="relative mx-3 mb-2">
        <Search size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-faint" />
        <input autoFocus aria-label="Find a product" placeholder="Scan or type a product name" autoComplete="off" value={q}
          onChange={(e) => { setQ(e.target.value); setCur(0); setFam(null) }}
          onKeyDown={(e) => {
            if (e.key === 'Escape' && fam) { e.preventDefault(); e.stopPropagation(); setFam(null); setCur(0) }
            else if (e.key === 'ArrowDown') { e.preventDefault(); setCur((i) => Math.min(i + 1, items.length - 1)) }
            else if (e.key === 'ArrowUp') { e.preventDefault(); setCur((i) => Math.max(i - 1, 0)) }
            else if (e.key === 'Enter' && (q.trim() || fam)) { e.preventDefault(); void pickEnter() }
          }}
          className={cn(FIELD, 'w-full pl-9')} />
      </div>
      <ul role="listbox" aria-label="Products" className="flex min-h-0 flex-1 flex-col gap-1 overflow-auto px-2.5 pb-2.5">
        {fam && (
          <li className="flex items-center gap-2 px-3 pt-1 pb-1.5 text-[13px] text-muted-foreground">
            <button type="button" onClick={() => { setFam(null); setCur(0) }} className="font-semibold text-brand hover:underline">← All results</button>
            <span className="min-w-0 truncate">Which <b className="text-foreground">{fam.name}</b>?</span>
            {onFamily && <button type="button" onClick={() => onFamily(fam, variants ?? [])} className="ml-auto flex-none rounded-pill border border-border px-2.5 py-1 font-semibold text-foreground hover:bg-muted">The whole family</button>}
          </li>
        )}
        {!q.trim() && !fam && <li className="m-auto p-8 text-center text-faint">Scan a barcode or type to find a product.</li>}
        {q.trim() && res.isFetched && items.length === 0 && <li className="m-auto p-8 text-center text-faint">No product matches “{q}”.</li>}
        {items.map((p, i) => (
          <li key={p.id} role="option" aria-selected={picked === p.id}>
            <button type="button" onClick={() => pick(p)} onMouseEnter={() => setCur(i)}
              className={cn('flex w-full items-center gap-3 rounded-[var(--radius-sm)] px-3 py-2 text-left',
                picked === p.id ? 'bg-selected text-selected-foreground' : i === cur ? 'bg-muted' : 'hover:bg-muted')}>
              <span className="min-w-0 flex-1">
                <b className="flex items-center gap-1.5 truncate text-[14px]">{fam ? variantName({ ...p, familyName: fam.name }) : p.name}{p.isFamily && <small className="rounded-pill bg-brand-soft px-1.5 text-[11px] font-semibold">family</small>}</b>
                <small className="opacity-70 tabular-nums">{p.isFamily ? 'pick which one' : p.barcode || 'no barcode'} · {money(sym, p.sellingPrice)}</small>
              </span>
              <span className="text-[13px] font-semibold tabular-nums">{qtyText(p.stockQty)} {p.unitAbbr}</span>
            </button>
          </li>
        ))}
      </ul>
    </>
  )
}
