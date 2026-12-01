import type { FamilyDetail } from '@/api/types.gen'
import { Tag } from '@/features/admin/products/ProductsPage'
import { money, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'

/** The family's variants; tap one to open it as a product (own price, barcode, reorder, packs…). */
export function VariantsTable({ family, sym, onOpen }: { family: FamilyDetail; sym: string; onOpen: (id: number) => void }) {
  return (
    <div className="flex flex-col gap-1.5">
      <h3 className="text-[12px] font-bold uppercase tracking-wide text-faint">{family.variants.filter((v) => v.active).length} variants</h3>
      <ul aria-label="Variants" className="divide-y divide-border rounded-[var(--radius-sm)] border border-border">
        {family.variants.map((v) => (
          <li key={v.productId}>
            <button type="button" onClick={() => onOpen(v.productId)}
              className="flex w-full items-center gap-3 px-3 py-2 text-left text-[14px] hover:bg-muted focus-visible:bg-muted outline-none">
              <span className="flex min-w-0 flex-1 flex-col">
                <span className={cn('flex flex-wrap items-center gap-1.5 font-semibold', !v.active && 'text-faint line-through')}>
                  {v.values.join(' · ')}
                  {v.ownPrice && <Tag tone="brand">own price</Tag>}
                  {!v.active && <Tag tone="muted">off</Tag>}
                </span>
                <small className="text-faint tabular-nums">{v.barcode || 'no barcode'}</small>
              </span>
              <span className="text-right tabular-nums text-muted-foreground">{qtyText(v.stock)}</span>
              <b className="w-24 text-right tabular-nums">{money(sym, v.sellingPrice)}</b>
            </button>
          </li>
        ))}
      </ul>
    </div>
  )
}
