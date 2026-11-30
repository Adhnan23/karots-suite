import type { TillPaid, TillView } from './screen/types'

const line = (key: number, name: string, qty: number, unitPrice: number, discount: number, group = '') => ({ key, productId: key, name, qty, unitPrice, discount, net: qty * unitPrice - discount, group })

/** A sale to preview the screen with (the admin page, Appearance). */
export const SAMPLE_VIEW: TillView = {
  lines: [line(1, 'Panadol 500mg', 2, 120, 0), line(2, 'Ceylon Tea 100g', 1, 100, 25, 'Tea + Bun combo'), line(3, 'Fish bun', 1, 100, 25, 'Tea + Bun combo'), line(4, 'Anchor milk powder 400g', 1, 1250, 62.5)],
  count: 5, lastKey: 4, customer: 'Mr. Fazil', saved: 112.5, total: 1577.5, given: 2000, change: 422.5, due: 0,
}
export const SAMPLE_PAID: TillPaid = { total: 1577.5, given: 2000, change: 422.5, methods: ['cash'], customer: 'Mr. Fazil', saved: 112.5 }
export const SAMPLE_CASHIER = 'Nimal'
