import type { Kind } from './api'

// A review's period in the shop's days, as YYYY-MM-DD: a Monday week or a calendar month.

const iso = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
const parse = (s: string) => { const [y, m, d] = s.split('-').map(Number); return new Date(y, m - 1, d) }

/** The period of `kind` holding `day`. to is its last day (inclusive). */
export function periodOf(kind: Kind, day: string): { from: string; to: string } {
  const d = parse(day)
  if (kind === 'month') return { from: iso(new Date(d.getFullYear(), d.getMonth(), 1)), to: iso(new Date(d.getFullYear(), d.getMonth() + 1, 0)) }
  const mon = new Date(d.getFullYear(), d.getMonth(), d.getDate() - ((d.getDay() + 6) % 7))
  return { from: iso(mon), to: iso(new Date(mon.getFullYear(), mon.getMonth(), mon.getDate() + 6)) }
}

/** The period n periods after (or before, n < 0) the one starting at from. */
export function step(kind: Kind, from: string, n: number): { from: string; to: string } {
  const d = parse(from)
  return periodOf(kind, iso(kind === 'month' ? new Date(d.getFullYear(), d.getMonth() + n, 1) : new Date(d.getFullYear(), d.getMonth(), d.getDate() + 7 * n)))
}

/** Whether a period is over: its last day is before today. */
export const isOver = (to: string, today: string) => to < today

export const today = () => iso(new Date())

/** "Nov 23 – 29" (or "23–29 Nov", as the shop's language writes a range) / "November 2026". */
export function periodLabel(kind: Kind, from: string, to: string): string {
  const a = parse(from), b = parse(to)
  if (kind === 'month') return a.toLocaleDateString([], { month: 'long', year: 'numeric' })
  return new Intl.DateTimeFormat([], { day: 'numeric', month: 'short' }).formatRange(a, b)
}

/** A trend bar's label: the week's first day (its month too when the week crosses one) / the month. */
export function periodShort(kind: Kind, from: string, to: string): string {
  const a = parse(from), b = parse(to)
  if (kind === 'month') return a.toLocaleDateString([], { month: 'short' })
  return a.toLocaleDateString([], a.getMonth() !== b.getMonth() ? { day: 'numeric', month: 'short' } : { day: 'numeric' })
}
