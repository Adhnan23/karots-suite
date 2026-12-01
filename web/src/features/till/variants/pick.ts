import { api } from '@/api/client'
import type { FamilyLevel, TillFamily, TillVariant } from '@/api/types.gen'
import { num } from '@/lib/money'

/** One choice at a level of the picker: the value, its variants' stock, and the
 * variant itself when this is the last level. */
export type Choice = { id: number; text: string; stock: number; variant?: TillVariant }

const starts = (ids: number[], path: number[]) => path.every((p, i) => ids[i] === p)

/** The choices after picking `path` (value ids, one per level so far), VAR-18: a
 * parent's own values when it has them, else the shared ones; only values some
 * live variant has. */
export function choicesAt(levels: FamilyLevel[], variants: TillVariant[], path: number[]): Choice[] {
  const l = levels[path.length]
  if (!l) return []
  const parent = path.at(-1) ?? 0
  // VAR-2: the shared values this parent doesn't leave out, then its own extras.
  const left = new Set(l.skips.filter((k) => k.parentId === parent).map((k) => k.valueId))
  const vals = [...l.values.filter((v) => !v.parentId && !left.has(v.id)), ...(parent ? l.values.filter((v) => v.parentId === parent) : [])]
  const last = path.length === levels.length - 1
  return vals.flatMap((v) => {
    const under = variants.filter((x) => starts(x.valueIds, [...path, v.id]))
    if (!under.length) return []
    return [{ id: v.id, text: v.text, stock: under.reduce((n, x) => n + num(x.product.stockQty), 0), variant: last ? under[0] : undefined }]
  })
}

/** Walks on while a level has one choice only (VAR-18: skipped); returns the new
 * path and, when it reached the end, the variant. */
export function skipSingles(levels: FamilyLevel[], variants: TillVariant[], path: number[]): { path: number[]; variant?: TillVariant } {
  let p = path
  for (;;) {
    const cs = choicesAt(levels, variants, p)
    if (cs.length !== 1) return { path: p }
    if (cs[0].variant) return { path: p, variant: cs[0].variant }
    p = [...p, cs[0].id]
  }
}

export const tillFamilyQuery = (id: number) => ({ queryKey: ['till', 'family', id], queryFn: () => api<TillFamily>(`/till/families/${id}`) })
