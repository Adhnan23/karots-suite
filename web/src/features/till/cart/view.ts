import { num, r2 } from '@/lib/money'
import { billDiscount, itemDiscountTotal, lineDiscount, lineNet, saleTotal } from './totals'
import type { TillState } from './types'

/** One cart line as the customer should see it. group = its line group's label ('' if none). */
export type TillViewLine = { key: number; name: string; qty: number; unitPrice: number; discount: number; net: number; group: string }
/** What the customer should see of the sale in progress: the till's own figures, never worked out again
 *  (CSC-3). Handed to slots.tillWatchers on every change. count = units, payouts left out. */
export type TillView = { lines: TillViewLine[]; count: number; lastKey: number; customer: string; saved: number; total: number }

export function tillView(s: TillState, customer: string): TillView {
  const goods = s.lines.filter((l) => !l.payout)
  return {
    lines: s.lines.map((l) => ({
      key: l.key, name: l.name, qty: num(l.qty), unitPrice: num(l.unitPrice),
      discount: lineDiscount(l), net: r2(lineNet(l)), group: l.group?.label ?? '',
    })),
    count: Math.round(goods.reduce((n, l) => n + num(l.qty), 0) * 1000) / 1000,
    lastKey: s.lastAddedKey,
    customer,
    saved: r2(itemDiscountTotal(goods) + billDiscount(s.lines, s.billDiscount, s.billDiscountType)),
    total: s.lines.length ? saleTotal(s) : 0,
  }
}
