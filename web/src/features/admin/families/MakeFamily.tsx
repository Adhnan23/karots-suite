import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { Plus, X } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import type { AdminProductRow, FamilyDetail, FamilyGroupRequest, FamilyPreview } from '@/api/types.gen'
import { Field, INPUT } from '@/components/admin/fields'
import { FormSheet } from '@/components/admin/FormSheet'
import { Button } from '@/components/ui/button'
import { Tag } from '@/features/admin/products/ProductsPage'
import { ProductPicker } from '@/features/admin/products/ProductPicker'
import { productQuery } from '@/features/admin/products/queries'
import { configQuery, errMsg } from '@/features/till/api'
import { money } from '@/lib/money'
import { cn } from '@/lib/utils'
import { commonName, guessValues } from './levels'

type Member = { p: AdminProductRow; values: string[] }

/** Make a family from products that already exist (VAR-14): they keep their stock,
 * barcodes and history, take the family's name + their values, and a price that
 * differs stays their own. The preview shows every change before it is saved. */
export function MakeFamily({ onClose }: { onClose: () => void }) {
  const qc = useQueryClient()
  const sym = useSuspenseQuery(configQuery).data.symbol
  const [members, setMembers] = useState<Member[]>([])
  const [levelNames, setLevelNames] = useState<string[]>(['Size'])
  const [name, setName] = useState('')
  const [selling, setSelling] = useState('')
  const [preview, setPreview] = useState<FamilyPreview | null>(null)
  const [busy, setBusy] = useState(false)
  const first = useQuery({ ...productQuery(members[0]?.p.id ?? 0), enabled: members.length > 0 }).data
  const famName = name || commonName(members.map((m) => m.p.name))
  const price = selling || members[0]?.p.sellingPrice || ''

  const reguess = (ms: Member[], fam: string, n: number) => ms.map((m) => ({ ...m, values: guessValues(m.p.name, fam, n) }))
  const changed = <T,>(f: (v: T) => void) => (v: T) => { f(v); setPreview(null) }
  const addMember = changed((p: AdminProductRow) => {
    const next = [...members, { p, values: [] }]
    setMembers(reguess(next, name || commonName(next.map((m) => m.p.name)), levelNames.length))
  })
  const setLevels = changed((n: string[]) => { setLevelNames(n); setMembers(reguess(members, famName, n.length)) })
  const setValue = changed(([i, l, v]: [number, number, string]) => setMembers(members.map((m, j) => (j === i ? { ...m, values: m.values.map((x, k) => (k === l ? v : x)) } : m))))

  function body(): FamilyGroupRequest | null {
    if (!first) return null
    return {
      family: { name: famName, categoryId: first.categoryId, unitId: first.unitId, taxRate: first.taxRate, supplierId: first.supplierId,
        hasExpiry: first.hasExpiry, trackSerial: first.trackSerial, warrantyMonths: first.warrantyMonths, picture: first.picture ?? '',
        sellingPrice: price, wholesalePrice: first.wholesalePrice, costPrice: first.costPrice, barcode: '' },
      levelNames, members: members.map((m) => ({ productId: m.p.id, values: m.values })),
    }
  }
  async function run() {
    const b = body()
    if (!b) return
    setBusy(true)
    try {
      if (!preview) {
        setPreview(await api<FamilyPreview>('/admin/families/group/preview', { json: b }))
        return
      }
      const f = await api<FamilyDetail>('/admin/families/group', { json: b })
      toast.success(`${f.name}: ${f.variants.length} variants`)
      void qc.invalidateQueries({ queryKey: ['admin'] })
      onClose()
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <FormSheet open wide onOpenChange={(o) => !o && onClose()} title="Make a family from products" busy={busy || members.length < 1 || !first || !!preview?.refused.length}
      onSubmit={run} submit={preview ? (preview.refused.length ? 'Fix the list first' : 'Make the family') : 'Check what changes'}>
      <p className="text-[13px] text-muted-foreground">Pick the products that are one item in different sizes or colours. Each keeps its stock, barcodes and sales; it takes the family's name and settings.</p>
      <div className="grid gap-3 md:grid-cols-2">
        <Field label="Family name"><input value={famName} onChange={(e) => changed(setName)(e.target.value)} className={INPUT} placeholder="e.g. Shoe X" /></Field>
        <Field label="Family price" hint="A product at another price keeps its own.">
          <input inputMode="decimal" value={price} onChange={(e) => changed(setSelling)(e.target.value.replace(/[^\d.]/g, ''))} className={cn(INPUT, 'tabular-nums')} />
        </Field>
      </div>
      <div className="flex flex-wrap items-end gap-2">
        {levelNames.map((l, i) => (
          <Field key={i} label={`Level ${i + 1}`} className="w-36">
            <span className="flex gap-1">
              <input value={l} aria-label={`Level ${i + 1} name`} onChange={(e) => setLevels(levelNames.map((x, j) => (j === i ? e.target.value : x)))} className={INPUT} />
              {levelNames.length > 1 && <Button type="button" variant="ghost" aria-label={`Remove level ${i + 1}`} className="h-[var(--control-h)] px-2" onClick={() => setLevels(levelNames.filter((_, j) => j !== i))}><X size={14} /></Button>}
            </span>
          </Field>
        ))}
        <Button type="button" variant="outline" className="h-[var(--control-h)] gap-1 px-3" onClick={() => setLevels([...levelNames, ''])}><Plus size={14} /> Level</Button>
      </div>
      <ul aria-label="Products in the family" className="flex flex-col gap-2">
        {members.map((m, i) => (
          <li key={m.p.id} className="flex flex-col gap-1.5 rounded-[var(--radius-sm)] border border-border p-2.5">
            <span className="flex items-center justify-between gap-2 text-[14px]">
              <b className="min-w-0 truncate">{m.p.name}</b>
              <span className="flex items-center gap-2 text-[13px] tabular-nums text-muted-foreground">{money(sym, m.p.sellingPrice)}
                <Button type="button" variant="ghost" aria-label={`Take ${m.p.name} out`} className="h-8 px-2" onClick={() => changed(setMembers)(members.filter((_, j) => j !== i))}><X size={14} /></Button>
              </span>
            </span>
            <span className="flex flex-wrap gap-1.5">
              {levelNames.map((l, k) => (
                <input key={k} aria-label={`${m.p.name} ${l || `level ${k + 1}`}`} placeholder={l || `Level ${k + 1}`} value={m.values[k] ?? ''}
                  onChange={(e) => setValue([i, k, e.target.value])} className={cn(INPUT, 'h-9 w-32 text-[14px]')} />
              ))}
            </span>
          </li>
        ))}
      </ul>
      <ProductPicker title="Add a product" exclude={new Set(members.map((m) => m.p.id))} onPick={addMember}
        hint={(p) => (p.familyName ? `already in ${p.familyName}` : undefined)}
        trigger={(open) => <Button type="button" variant="outline" className="h-10 gap-1.5 self-start px-3" onClick={open}><Plus size={15} /> Add a product</Button>} />
      {preview && <PreviewList preview={preview} />}
    </FormSheet>
  )
}

function PreviewList({ preview }: { preview: FamilyPreview }) {
  return (
    <div className="flex flex-col gap-1.5 rounded-[var(--radius-sm)] border border-border bg-muted p-3 text-[13px]">
      <b>What will change</b>
      {preview.refused.map((r) => <span key={r.productId} className="text-danger">{r.name} can't join: {r.why}.</span>)}
      {preview.members.map((m) => (
        <span key={m.productId} className="flex flex-wrap items-center gap-1.5">
          {m.name === m.newName ? <b>{m.name}</b> : <><span className="text-faint line-through">{m.name}</span> → <b>{m.newName}</b></>}
          {m.ownPrice && <Tag tone="brand">keeps its price</Tag>}
          {m.changes.length > 0 && <small className="text-faint">takes the family's {m.changes.join(', ')}</small>}
        </span>
      ))}
      {preview.new.length > 0 && <span className="text-warning">Also makes {preview.new.length} new variant{preview.new.length > 1 ? 's' : ''} (no stock): {preview.new.join(', ')}</span>}
    </div>
  )
}
