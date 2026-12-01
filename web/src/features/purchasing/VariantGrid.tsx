import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import type { TillProduct } from '@/api/types.gen'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Seg } from '@/features/till/bits'
import { FIELD } from '@/features/till/ui'
import { tillFamilyQuery } from '@/features/till/variants/pick'
import { num, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { gridOf } from './variantGrid'

/** How many of each variant (VAR-19): every quantity above zero becomes its own line. */
export function VariantGrid({ familyId, name, onAdd, onClose }: { familyId: number; name: string; onAdd: (got: { product: TillProduct; qty: number }[]) => void; onClose: () => void }) {
  const fam = useQuery(tillFamilyQuery(familyId)).data
  const [tab, setTab] = useState('')
  const [qty, setQty] = useState<Record<number, string>>({})
  const g = fam ? gridOf(fam.levels, fam.variants, tab) : null
  const chosen = (fam?.variants ?? []).filter((v) => num(qty[v.product.id] ?? '') > 0)
  const total = chosen.reduce((n, v) => n + num(qty[v.product.id]), 0)

  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="flex max-h-[88vh] flex-col gap-3 sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{fam?.name ?? name}</DialogTitle>
          <DialogDescription>How many of each? Leave the rest empty.</DialogDescription>
        </DialogHeader>
        {g && g.tabs.length > 0 && <Seg label="Which" value={tab || g.tabs[0].key} onChange={setTab} options={g.tabs.map((t): [string, string] => [t.key, t.label])} />}
        {g && (
          <div className="min-h-0 overflow-auto">
            <table className="w-full border-separate border-spacing-1 text-[13px]">
              <thead>
                <tr>
                  <th />
                  {g.cols.map((c) => <th key={c} className="px-1 text-center font-bold text-muted-foreground">{c}</th>)}
                </tr>
              </thead>
              <tbody>
                {g.rows.map((r) => (
                  <tr key={r.key}>
                    <th className="pr-2 text-left font-bold whitespace-nowrap">{r.label}</th>
                    {r.cells.map((v, i) => (
                      <td key={i} className="min-w-16">
                        {v ? (
                          <span className="flex flex-col items-center gap-0.5">
                            <input aria-label={`${v.product.name} quantity`} inputMode="decimal" placeholder="0" value={qty[v.product.id] ?? ''}
                              onChange={(e) => setQty({ ...qty, [v.product.id]: e.target.value.replace(/[^\d.]/g, '') })}
                              className={cn(FIELD, 'h-9 w-full min-w-14 px-1 text-center tabular-nums')} />
                            <small className="text-faint tabular-nums">has {qtyText(v.product.stockQty)}</small>
                          </span>
                        ) : <span className="block text-center text-faint">—</span>}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        <div className="flex items-center justify-end gap-2">
          <Button type="button" variant="ghost" className="h-10 px-4" onClick={onClose}>Cancel</Button>
          <Button type="button" disabled={!chosen.length} className="h-10 px-4 font-bold"
            onClick={() => { onAdd(chosen.map((v) => ({ product: v.product, qty: num(qty[v.product.id]) }))); onClose() }}>
            {chosen.length ? `Add ${chosen.length} line${chosen.length > 1 ? 's' : ''} · ${qtyText(String(total))}` : 'Add'}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
