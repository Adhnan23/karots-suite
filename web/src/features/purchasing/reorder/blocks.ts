import type { ReorderRow } from '@/api/types.gen'
import { variantName } from '@/features/admin/families/group'

/** One stretch of the low-stock list: a set of rows a plugin says belong together, or a single row. */
export type RowBlock = { key: string; name: string; line: string; rows: ReorderRow[] }

/** Rows sharing a block sit together at the first one's place; every other row stands alone.
 * A product family is a block too (VAR-20) unless a plugin put the row in its own. */
export function blocks(rows: ReorderRow[]): RowBlock[] {
  const out: RowBlock[] = []
  const at = new Map<string, RowBlock>()
  for (const r of rows) {
    const name = r.block || r.familyName
    if (!name) {
      out.push({ key: `p${r.productId}`, name: '', line: '', rows: [r] })
      continue
    }
    const id = r.block ? `b${r.blockKey || r.block}` : `f${r.familyId}`
    let b = at.get(id)
    if (!b) {
      b = { key: id, name, line: r.block ? r.blockLine ?? '' : '', rows: [] }
      at.set(id, b)
      out.push(b)
    }
    b.rows.push(r)
  }
  return out
}

/** A row's name inside its block: a variant without its family's name in front (a plugin's block keeps it whole). */
export const rowName = (r: ReorderRow) => (r.block ? r.name : variantName(r))
