import { ChevronRight } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { cn } from '@/lib/utils'
import { SURFACE } from './PageHead'

export type Column<T> = {
  key: string
  header: string
  cell: (row: T) => ReactNode
  /** Right-aligned, tabular (money, qty). */
  num?: boolean
  /** Hidden from the phone card (the card shows the first column as its title). */
  wide?: boolean
  /** Holds its own buttons: sits above the row's stretched click target. */
  interactive?: boolean
  className?: string
}

/** Rows that belong together (a product family's variants, VAR-20) fold under one
 * expandable row: head is its title line, actions its own buttons, cells its own figures
 * under the other columns (by column key: a family's total on hand, its buttons under the
 * actions column — with cells, `actions` isn't used). */
export type RowGroup = { key: string | number; head: ReactNode; actions?: ReactNode; cells?: Partial<Record<string, ReactNode>> }

type Item<T> = { row: T } | { group: RowGroup; rows: T[] }

/** Rows in order; a group sits where its first row was. */
export function groupRows<T>(rows: T[], group?: (row: T) => RowGroup | null): Item<T>[] {
  const out: Item<T>[] = []
  const at = new Map<string | number, { group: RowGroup; rows: T[] }>()
  for (const r of rows) {
    const g = group?.(r)
    if (!g) { out.push({ row: r }); continue }
    let it = at.get(g.key)
    if (!it) { it = { group: g, rows: [] }; at.set(g.key, it); out.push(it) }
    it.rows.push(r)
  }
  return out
}

/** A list that is a table from 768px and a stack of cards below it (spec §6.3).
 * The first column is the card's title; the rest become label · value lines.
 * `group` folds rows under expandable heads (open from the start when `opened`). */
export function DataList<T>({ rows, columns, rowKey, onRow, empty, label, footer, group, opened }: {
  rows: T[]
  columns: Column<T>[]
  rowKey: (row: T) => string | number
  onRow?: (row: T) => void
  empty?: ReactNode
  label: string
  footer?: ReactNode
  group?: (row: T) => RowGroup | null
  opened?: boolean
}) {
  const [first, ...rest] = columns
  const [toggled, setToggled] = useState<ReadonlySet<string | number>>(new Set())
  const isOpen = (k: string | number) => toggled.has(k) !== !!opened
  const flip = (k: string | number) => setToggled((s) => { const n = new Set(s); if (!n.delete(k)) n.add(k); return n })
  const items = groupRows(rows, group)

  const tr = (r: T, inGroup: boolean) => (
    <tr key={rowKey(r)} className={cn('relative border-b border-border last:border-0', onRow && 'cursor-pointer hover:bg-muted focus-within:bg-muted')}>
      {columns.map((c, i) => (
        <td key={c.key} className={cn('px-4 py-2.5', i === 0 && inGroup && 'pl-11', c.num && 'text-right tabular-nums', c.interactive && 'relative z-10', c.className)}>
          {i === 0 && onRow ? (
            // Stretched over the row: the whole row clicks, and it's one Tab stop with Enter.
            <button type="button" onClick={() => onRow(r)} className="text-left outline-none after:absolute after:inset-0 focus-visible:underline">{c.cell(r)}</button>
          ) : c.cell(r)}
        </td>
      ))}
    </tr>
  )
  const card = (r: T, inGroup: boolean) => (
    <li key={rowKey(r)} className={cn(inGroup && 'pl-5')}>
      <button type="button" disabled={!onRow} onClick={onRow && (() => onRow(r))}
        className="flex w-full flex-col gap-1 px-4 pt-3 pb-3 text-left enabled:active:bg-muted">
        <span className="font-semibold">{first.cell(r)}</span>
        {rest.filter((c) => !c.wide && !c.interactive).map((c) => (
          <span key={c.key} className="flex justify-between gap-3 text-[13px]">
            <span className="text-faint">{c.header}</span>
            <span className={cn('text-right', c.num && 'tabular-nums')}>{c.cell(r)}</span>
          </span>
        ))}
      </button>
      {/* Action columns (Run, Adjust, Looks fine…) stay reachable on a phone. */}
      {rest.some((c) => c.interactive) && (
        <div className="flex justify-end px-3 pb-2.5">{rest.filter((c) => c.interactive).map((c) => <span key={c.key}>{c.cell(r)}</span>)}</div>
      )}
    </li>
  )
  const head = (g: RowGroup, n: number) => (
    <span className="flex w-full items-center gap-2">
      <button type="button" aria-expanded={isOpen(g.key)} onClick={() => flip(g.key)}
        className="flex min-w-0 flex-1 items-center gap-2 text-left outline-none focus-visible:underline">
        <ChevronRight size={16} className={cn('flex-none text-faint transition-transform duration-(--dur)', isOpen(g.key) && 'rotate-90')} />
        <span className="min-w-0 flex-1">{g.head}</span>
        <small className="flex-none rounded-pill bg-muted px-2 py-0.5 text-[11.5px] font-semibold text-muted-foreground">{n} {n === 1 ? 'variant' : 'variants'}</small>
      </button>
      {g.actions}
    </span>
  )
  const groupTr = (g: RowGroup, n: number) => (
    <tr key={`g-${g.key}`} className="border-b border-border bg-[color-mix(in_srgb,var(--muted)_50%,transparent)]">
      {g.cells
        ? columns.map((c, i) => <td key={c.key} className={cn('px-4 py-2', c.num && 'text-right tabular-nums', c.className)}>{i === 0 ? head({ ...g, actions: undefined }, n) : g.cells?.[c.key]}</td>)
        : <td colSpan={columns.length} className="px-4 py-2">{head(g, n)}</td>}
    </tr>
  )
  const groupCard = (g: RowGroup, n: number) => (
    <li key={`g-${g.key}`} className="flex flex-col gap-1 bg-[color-mix(in_srgb,var(--muted)_50%,transparent)] px-4 py-2.5 text-[15px]">
      {head(g.cells ? { ...g, actions: undefined } : g, n)}
      {g.cells && rest.filter((c) => !c.wide && !c.interactive && g.cells?.[c.key] != null).map((c) => (
        <span key={c.key} className="flex justify-between gap-3 pl-6 text-[13px]">
          <span className="text-faint">{c.header}</span>
          <span className={cn('text-right', c.num && 'tabular-nums')}>{g.cells?.[c.key]}</span>
        </span>
      ))}
      {g.cells && rest.some((c) => c.interactive && g.cells?.[c.key] != null) && (
        <div className="flex justify-end">{rest.filter((c) => c.interactive).map((c) => <span key={c.key}>{g.cells?.[c.key]}</span>)}</div>
      )}
    </li>
  )

  return (
    <div className={cn(SURFACE, 'overflow-hidden')}>
      {rows.length === 0 ? empty : (
        <>
          <table aria-label={label} className="hidden w-full text-sm md:table">
            <thead>
              <tr className="border-b border-border text-left text-[12px] font-bold uppercase tracking-wide text-faint">
                {columns.map((c) => <th key={c.key} className={cn('px-4 py-2.5 font-bold', c.num && 'text-right', c.className)}>{c.header}</th>)}
              </tr>
            </thead>
            <tbody>
              {items.map((it) => 'row' in it ? tr(it.row, false) : [
                groupTr(it.group, it.rows.length),
                ...(isOpen(it.group.key) ? it.rows.map((r) => tr(r, true)) : []),
              ])}
            </tbody>
          </table>
          <ul aria-label={label} className="divide-y divide-border md:hidden">
            {items.map((it) => 'row' in it ? card(it.row, false) : [
              groupCard(it.group, it.rows.length),
              ...(isOpen(it.group.key) ? it.rows.map((r) => card(r, true)) : []),
            ])}
          </ul>
        </>
      )}
      {footer}
    </div>
  )
}
