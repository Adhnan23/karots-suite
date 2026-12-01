import { useEffect, useState } from 'react'
import type { CopyProduct, FamilyLevel, TillCopy, TillProduct, TillVariant } from '@/api/types.gen'
import { num } from '@/lib/money'
import { loadParts } from './store/copy'

/** A family as the phone's parts carry it (PKT-17): its shape only; stock and
 * prices are the copy's products. */
export type PhoneFamily = {
  id: number; name: string; barcode: string
  levels: { id: number; name: string; position: number; values: { id: number; parentId: number; text: string }[]; skips: { parentId: number; valueId: number }[] }[]
  variants: { productId: number; valueIds: number[] }[]
}

/** The families from the last good parts, read again whenever the copy changes. */
export function useFamilies(copy: TillCopy | null): PhoneFamily[] {
  const [fams, setFams] = useState<PhoneFamily[]>([])
  useEffect(() => { void loadParts().then((p) => setFams((p.families as PhoneFamily[] | undefined) ?? [])) }, [copy])
  return fams
}

/** A Sell row: a product, or a family folded over its variants on show. */
export type Row = { product: CopyProduct } | { family: PhoneFamily; variants: CopyProduct[] }

/** The PC's folding (VAR-18): a family's variants show as one row unless the words
 * typed match their values and leave 3 or fewer; with nothing typed, one shown
 * variant stays itself. */
export function foldRows(rows: CopyProduct[], fams: PhoneFamily[], text: string): Row[] {
  const of = new Map<number, { f: PhoneFamily; vals: string[] }>()
  for (const f of fams) {
    const texts = new Map(f.levels.flatMap((l) => l.values.map((v) => [v.id, v.text.toLocaleLowerCase()] as const)))
    for (const v of f.variants) of.set(v.productId, { f, vals: v.valueIds.map((id) => texts.get(id) ?? '') })
  }
  const toks = text.trim().toLocaleLowerCase().split(/\s+/).filter(Boolean)
  const count = new Map<number, number>()
  const hit = new Set<number>()
  for (const p of rows) {
    const x = of.get(p.id)
    if (!x) continue
    count.set(x.f.id, (count.get(x.f.id) ?? 0) + 1)
    if (x.vals.some((v) => toks.some((t) => v.startsWith(t)))) hit.add(x.f.id)
  }
  const keep = (id: number) => (toks.length ? hit.has(id) && (count.get(id) ?? 0) <= 3 : (count.get(id) ?? 0) < 2)
  const out: Row[] = []
  const at = new Map<number, { family: PhoneFamily; variants: CopyProduct[] }>()
  for (const p of rows) {
    const x = of.get(p.id)
    if (!x || keep(x.f.id)) { out.push({ product: p }); continue }
    let r = at.get(x.f.id)
    if (!r) { r = { family: x.f, variants: [] }; at.set(x.f.id, r); out.push(r) }
    r.variants.push(p)
  }
  return out
}

/** A family's live variants in the copy, as the PC's picker reads them. */
export function pickerData(f: PhoneFamily, copy: TillCopy): { levels: FamilyLevel[]; variants: TillVariant[] } {
  const byId = new Map(copy.products.map((p) => [p.id, p]))
  return {
    levels: f.levels as unknown as FamilyLevel[],
    variants: f.variants.flatMap((v) => {
      const p = byId.get(v.productId)
      return p ? [{ valueIds: v.valueIds, product: p as TillProduct }] : []
    }),
  }
}

/** The family a scanned code belongs to (VAR-9), or none. */
export const familyByBarcode = (fams: PhoneFamily[], code: string) => {
  const c = code.trim()
  return c ? fams.find((f) => f.barcode === c) : undefined
}

/** One price, or the lowest and highest of its variants. */
export function priceSpan(variants: CopyProduct[], wholesale: boolean): [number, number] {
  const n = variants.map((p) => num(wholesale && num(p.wholesalePrice) > 0 ? p.wholesalePrice : p.sellingPrice))
  return n.length ? [Math.min(...n), Math.max(...n)] : [0, 0]
}
