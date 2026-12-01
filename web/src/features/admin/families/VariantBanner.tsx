import { useQueryClient } from '@tanstack/react-query'
import { Layers } from 'lucide-react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import type { AdminProduct } from '@/api/types.gen'
import { ConfirmButton } from '@/components/admin/ConfirmButton'
import { Toggle } from '@/components/admin/fields'
import { Button } from '@/components/ui/button'
import { errMsg } from '@/features/till/api'

/** On a variant's product form: whose family it is, what the family decides, and
 * its own price / own picture switches (VAR-4/5/7). Leave makes it a normal product (VAR-15). */
export function VariantBanner({ product, onFamily, onLeft }: { product: AdminProduct; onFamily?: (id: number) => void; onLeft: () => void }) {
  const qc = useQueryClient()
  const own = (body: { price?: boolean; picture?: boolean }, msg: string) =>
    void api(`/admin/products/${product.id}/family-own`, { method: 'PUT', json: body })
      .then(() => { toast.success(msg); void qc.invalidateQueries({ queryKey: ['admin'] }) })
      .catch((e) => toast.error(errMsg(e)))
  return (
    <div className="flex flex-col gap-2 rounded-[var(--radius-sm)] border border-border bg-brand-soft p-3 text-[13px]">
      <p className="flex items-start gap-2">
        <Layers size={16} className="mt-0.5 flex-none" />
        <span>
          A variant of <b>{product.familyName}</b> ({product.variantValues?.join(' · ')}). Its name, category, unit, tax, supplier,
          serials and warranty are the family's.
        </span>
      </p>
      <Toggle label="Own price" hint={product.ownPrice ? 'Kept when the family price changes.' : 'Off: it sells at the family price.'}
        checked={!!product.ownPrice} onChange={(price) => own({ price }, price ? 'It keeps its own price now' : 'Back on the family price')} />
      {product.ownPicture && (
        <Toggle label="Own picture" hint="Off: it shows the family's picture." checked onChange={() => own({ picture: false }, "It shows the family's picture again")} />
      )}
      <div className="flex flex-wrap justify-end gap-2">
        {onFamily && product.familyId && <Button type="button" variant="outline" className="h-9 px-3" onClick={() => onFamily(product.familyId ?? 0)}>Edit family</Button>}
        <ConfirmButton plain className="h-9 px-3" label="Leave the family" title={`Take ${product.name} out of ${product.familyName}?`} confirm="Leave"
          body="It stays a normal product with the same name, price, stock and history."
          onConfirm={() => api(`/admin/products/${product.id}/leave-family`, { method: 'POST' }).then(() => { toast.success(`${product.name} left the family`); void qc.invalidateQueries({ queryKey: ['admin'] }); onLeft() })} />
      </div>
    </div>
  )
}
