import type { FamilyLevel, TillVariant } from '@/api/types.gen'

/** The buying grid of a family (VAR-19): the last level across, the one before it
 * down, and any earlier levels as tabs. A row is one parent; a cell is one variant
 * (missing where that parent has no such value). */
export type Grid = {
  tabs: { key: string; label: string }[]
  cols: string[]
  rows: { key: string; label: string; cells: (TillVariant | undefined)[] }[]
}

const textOf = (levels: FamilyLevel[], i: number, id: number) => levels[i]?.values.find((v) => v.id === id)?.text ?? ''

export function gridOf(levels: FamilyLevel[], variants: TillVariant[], tab: string): Grid {
  const n = levels.length
  const tabKey = (v: TillVariant) => v.valueIds.slice(0, Math.max(0, n - 2)).join(',')
  const tabs: Grid['tabs'] = []
  for (const v of variants) {
    const k = tabKey(v)
    if (!tabs.some((t) => t.key === k)) tabs.push({ key: k, label: v.valueIds.slice(0, Math.max(0, n - 2)).map((id, i) => textOf(levels, i, id)).join(' ') })
  }
  const shown = variants.filter((v) => tabKey(v) === (tab || tabs[0]?.key || ''))
  // Columns in the level's own order: shared values first, then each parent's own.
  const last = levels[n - 1]?.values ?? []
  const order = new Map<string, number>()
  for (const v of [...last.filter((x) => !x.parentId), ...last.filter((x) => x.parentId)]) if (!order.has(v.text.toLowerCase())) order.set(v.text.toLowerCase(), order.size)
  const cols = [...new Set(shown.map((v) => textOf(levels, n - 1, v.valueIds[n - 1])))].sort((a, b) => (order.get(a.toLowerCase()) ?? 0) - (order.get(b.toLowerCase()) ?? 0))
  const rows: Grid['rows'] = []
  for (const v of shown) {
    const key = n > 1 ? String(v.valueIds[n - 2]) : ''
    let r = rows.find((x) => x.key === key)
    if (!r) { r = { key, label: n > 1 ? textOf(levels, n - 2, v.valueIds[n - 2]) : '', cells: cols.map(() => undefined) }; rows.push(r) }
    r.cells[cols.indexOf(textOf(levels, n - 1, v.valueIds[n - 1]))] = v
  }
  return { tabs: tabs.length > 1 ? tabs : [], cols, rows }
}
