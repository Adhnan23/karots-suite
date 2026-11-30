import { num, r2 } from '@/lib/money'
import {
  actualChange, balanceDue, billDiscount, changeDue, itemDiscountTotal, keptAmount, lineDiscount, lineNet, paidTotal, roundable, saleTotal,
} from './totals'
import type { TillState } from './types'

/** One cart line as the customer should see it. group = its line group's label ('' if none). */
export type TillViewLine = { key: number; productId: number; name: string; qty: number; unitPrice: number; discount: number; net: number; group: string }
/** What the customer should see of the sale in progress: the till's own figures, never worked out again
 *  (CSC-3). Handed to slots.tillWatchers on every change. count = units, payouts left out. given / change / due =
 *  the Pay panel's money so far (the amount being typed too), the change it will give and what is still to pay. */
export type TillView = {
  lines: TillViewLine[]; count: number; lastKey: number; customer: string; saved: number; total: number
  given: number; change: number; due: number
}

export function tillView(s: TillState, customer: string): TillView {
  const goods = s.lines.filter((l) => !l.payout)
  const total = s.lines.length ? saleTotal(s) : 0
  // As the Pay panel's ChangeBanner reads them (CSC-13).
  const pays = [...s.tenders, ...(num(s.draft.amount) > 0 ? [s.draft] : [])]
  const change = changeDue(total, pays)
  return {
    lines: s.lines.map((l) => ({
      key: l.key, productId: l.productId, name: l.name, qty: num(l.qty), unitPrice: num(l.unitPrice),
      discount: lineDiscount(l), net: r2(lineNet(l)), group: l.group?.label ?? '',
    })),
    count: Math.round(goods.reduce((n, l) => n + num(l.qty), 0) * 1000) / 1000,
    lastKey: s.lastAddedKey,
    customer,
    saved: r2(itemDiscountTotal(goods) + billDiscount(s.lines, s.billDiscount, s.billDiscountType)),
    total,
    given: r2(paidTotal(pays)),
    change: actualChange(change, roundable(total, pays) ? keptAmount(s.keep, change) : 0),
    due: balanceDue(total, pays),
  }
}
