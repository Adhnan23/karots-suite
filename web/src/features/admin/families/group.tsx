import type { ReactNode } from 'react'
import type { RowGroup } from '@/components/admin/DataList'
import { Tag } from '@/features/admin/products/ProductsPage'

type Fam = { familyId?: number; familyName?: string; variantValues?: string[]; name: string }

/** A list row's family fold (VAR-20): rows of one family sit under one head. */
export function familyGroup<T extends Fam>(r: T, extra?: (familyId: number) => { actions?: ReactNode; cells?: RowGroup['cells'] }): RowGroup | null {
  if (!r.familyId) return null
  const x = extra?.(r.familyId)
  return {
    key: r.familyId,
    head: <span className="flex flex-wrap items-center gap-1.5"><b>{r.familyName}</b><Tag tone="brand">family</Tag></span>,
    actions: x?.actions,
    cells: x?.cells,
  }
}

/** Inside a family fold a variant reads as its values ("S22 · Black"), or its name without
 * the family's in front (VAR-1: a variant's name is the family's + its values). */
export function variantName(r: Fam): string {
  if (!r.familyId) return r.name
  if (r.variantValues?.length) return r.variantValues.join(' · ')
  const f = r.familyName ?? ''
  return f && r.name.startsWith(`${f} `) ? r.name.slice(f.length + 1) : r.name
}

/** A family's total of one figure over the rows on screen (its fold's roll-up). */
export const familySum = <T extends { familyId?: number }>(rows: T[] | undefined, id: number, pick: (r: T) => number) =>
  (rows ?? []).reduce((t, r) => (r.familyId === id ? t + pick(r) : t), 0)
