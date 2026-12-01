import { keepPreviousData, useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { Search } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import type { AdminProductRow, TillProduct } from '@/api/types.gen'
import { INPUT } from '@/components/admin/fields'
import { PickerShell } from '@/components/admin/PickerShell'
import { configQuery, searchQuery } from '@/features/till/api'
import { tillFamilyQuery } from '@/features/till/variants/pick'
import { groupRows } from '@/components/admin/DataList'
import { familyGroup, variantName } from '@/features/admin/families/group'
import { hasBarcode } from '@/lib/barcode'
import { money, qtyText } from '@/lib/money'
import { useDebounced } from '@/lib/useDebounced'
import { cn } from '@/lib/utils'
import { productsQuery } from './queries'

/** Find a stocked product by name or barcode. `trigger` renders the button that
 * opens it; Enter picks the top hit (a scanner types the code then Enter).
 * hint adds a short note under a row (e.g. where it already sits). */
export function ProductPicker({ title, onPick, trigger, exclude, hint, onFamily }: {
  title: string
  onFamily?: (family: TillProduct, variants: TillProduct[]) => void // a family can be picked whole (a label for its own barcode)
  onPick: (p: AdminProductRow) => void
  trigger: (open: () => void) => ReactNode
  exclude?: ReadonlySet<number>
  hint?: (p: AdminProductRow) => string | undefined
}) {
  const [open, setOpen] = useState(false)
  const [q, setQ] = useState('')
  const dq = useDebounced(q.trim(), 200)
  const sym = useSuspenseQuery(configQuery).data.symbol
  const rows = (useQuery({ ...productsQuery({ q: dq, category: 0, low: false, disabled: false, page: 1 }), enabled: open, placeholderData: keepPreviousData }).data?.items ?? [])
    .filter((p) => !exclude?.has(p.id))
  const qc = useQueryClient()
  const pick = (p: AdminProductRow) => { onPick(p); setOpen(false); setQ('') }
  // Enter searches exactly what's typed (a scanner types the code and hits Enter
  // before the debounced list catches up): an exact barcode wins, else the top hit.
  async function pickTyped() {
    const term = q.trim()
    if (!term) return
    const found = (await qc.fetchQuery(productsQuery({ q: term, category: 0, low: false, disabled: false, page: 1 }))).items.filter((p) => !exclude?.has(p.id))
    const hit = found.find((p) => hasBarcode(p, term)) ?? found[0]
    if (hit) return pick(hit)
    // A family's own barcode (VAR-9): show its variants to pick from.
    const fam = (await qc.fetchQuery(searchQuery(term, false, true))).items.find((p) => p.isFamily)
    if (fam) setQ(fam.name)
  }
  // The family itself (its own barcode, name and price), for a screen that can use it whole.
  async function family(v: AdminProductRow) {
    const f = (await qc.fetchQuery(searchQuery(v.familyName ?? '', false, true))).items.find((p) => p.isFamily && p.familyId === v.familyId)
    if (!f) return
    const vs = (await qc.fetchQuery(tillFamilyQuery(f.familyId ?? 0))).variants.map((x) => x.product)
    onFamily?.(f, vs)
    setOpen(false)
    setQ('')
  }
  const row = (p: AdminProductRow) => (
    <li key={p.id} className={cn(p.familyId && 'pl-4')}>
      <button type="button" onClick={() => pick(p)} className="flex w-full items-center gap-3 rounded-[var(--radius-sm)] px-2.5 py-2 text-left text-sm hover:bg-muted">
        <span className="min-w-0 flex-1">
          <b className="block truncate">{variantName(p)}</b>
          <small className="text-faint tabular-nums">{p.barcode || p.categoryName}</small>
          {hint?.(p) && <small className="block font-semibold text-warning">{hint(p)}</small>}
        </span>
        <span className="text-right text-[13px] tabular-nums">
          <span className="block">{money(sym, p.sellingPrice)}</span>
          <small className="text-faint">{qtyText(p.stockQty)} {p.unitAbbr}</small>
        </span>
      </button>
    </li>
  )
  return (
    <>
      {trigger(() => setOpen(true))}
      <PickerShell open={open} onOpenChange={setOpen} title={title}>
        <div className="relative">
          <Search size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-faint" />
          <input autoFocus aria-label="Find a product" placeholder="Name or barcode" value={q} onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); void pickTyped() } }} className={cn(INPUT, 'pl-9')} />
        </div>
        <ul aria-label="Products" className="-mx-1 min-h-0 flex-1 overflow-auto">
          {groupRows(rows, (p) => familyGroup(p)).flatMap((it) => 'row' in it ? [row(it.row)] : [
            <li key={`f${it.group.key}`} className="flex items-center gap-2 px-2.5 pt-2.5 pb-1 text-[13px]">
              <span className="min-w-0 flex-1">{it.group.head}</span>
              {onFamily && <button type="button" onClick={() => void family(it.rows[0])} className="flex-none rounded-pill border border-border px-2.5 py-1 font-semibold hover:bg-muted">The whole family</button>}
            </li>,
            ...it.rows.map(row),
          ])}
          {rows.length === 0 && <li className="p-6 text-center text-sm text-faint">{dq ? `No product matches “${dq}”.` : 'Type to search.'}</li>}
        </ul>
      </PickerShell>
    </>
  )
}
