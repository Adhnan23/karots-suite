import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { PackageSearch, X } from 'lucide-react'
import { useState } from 'react'
import { api } from '@/api/client'
import type { TillProduct } from '@/api/types.gen'
import { INPUT } from '@/components/admin/fields'
import { PageHead, SURFACE } from '@/components/admin/PageHead'
import { ProductPicker } from '@/features/admin/products/ProductPicker'
import { Designer, KindSwitch, WeightPanel, type LabelKindKey, type LabelProduct } from '@/features/counter/labels/LabelsTab'
import { WeightDesigner } from '@/features/counter/labels/WeightDesigner'
import { configQuery } from '@/features/till/api'
import { sellableByWeight } from '@/features/till/cart/lines'
import { cn } from '@/lib/utils'

/** Barcode labels: a product's label, or any custom
 * barcode, previewed as it prints — to the label printer or as a printable sheet. */
export function LabelsPage() {
  const cfg = useSuspenseQuery(configQuery).data
  const [p, setP] = useState<LabelProduct | null>(null)
  const [kind, setKind] = useState<LabelKindKey>('price')
  // The till's view of it says whether it sells by weight (LBL-6).
  const tp = useQuery({ queryKey: ['till', 'product', p?.id], queryFn: () => api<TillProduct>(`/till/products/${p!.id}`), enabled: !!p }).data
  const weighable = !!p && !!tp && tp.id === p.id && sellableByWeight(tp)
  const kinds = weighable ? <KindSwitch kind={kind} set={setKind} /> : undefined
  return (
    <>
      <PageHead title="Barcode labels" sub="Pick a product, or type any barcode for a custom label." />
      <div className="mx-auto flex max-w-2xl flex-col gap-3">
        <ProductPicker title="Label for a product" onPick={setP} trigger={(open) => (
          <span className="flex">
            <button type="button" onClick={open} className={cn(INPUT, 'flex h-14 flex-1 items-center gap-2.5 text-left', !p && 'text-faint')}>
              <PackageSearch size={18} className="flex-none" /> {p ? p.name : 'From a product — search or scan'}
            </button>
            {p && <button type="button" aria-label="Custom barcode instead" onClick={() => setP(null)} className="-ml-12 grid w-12 place-items-center text-faint hover:text-foreground"><X size={18} /></button>}
          </span>
        )} />
        <div className={cn(SURFACE, 'overflow-hidden')}>
          {weighable && kind === 'weight'
            ? <WeightPanel title={tp.name}>{kinds}<WeightDesigner key={tp.id} p={tp} sym={cfg.symbol} defSize={cfg.labelSize} path="/admin/labels/send" /></WeightPanel>
            : <Designer key={p?.id ?? 0} p={p} sym={cfg.symbol} defSize={cfg.labelSize} kinds={kinds} />}
        </div>
      </div>
    </>
  )
}
