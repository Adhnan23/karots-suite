import type { DetailRow, Lot } from '@/api/types.gen'
import { num } from '@/lib/money'

/** Label sizes offered everywhere (mm, WxH); the shop default goes first. */
export const LABEL_SIZES = ['50x25', '50x30', '40x30', '38x25', '100x50']

/** A weight sticker's 20-digit code needs 50 mm (LBL-1): narrower sizes aren't offered for it. */
export const weightSizes = (def: string) => [...new Set([def, ...LABEL_SIZES])].filter((s) => Number(s.split('x')[0]) >= 50)

// The top/bottom field choice sticks per device, shared by the counter, admin
// labels and stock intake.
export const slotDefault = (which: 'top' | 'bottom' | 'weight' | 'weightOther', fallback: string) => {
  try { return localStorage.getItem(`label.slot.${which}`) || fallback } catch { return fallback }
}
export const saveSlot = (which: 'top' | 'bottom' | 'weight' | 'weightOther', v: string) => {
  try { localStorage.setItem(`label.slot.${which}`, v) } catch { /* private window: just don't remember */ }
}

export type SlotOption = { key: string; label: string; value: string; disabled?: boolean }

/** What only the page knows: the shop's name, today (YYYY-MM-DD), and the expiry
 * date to print (null = the product doesn't track expiry; '' = tracked, no date in stock). */
export type LabelExtras = { shop: string; today: string; expiry: string | null }

/** 29 Nov 2026 — the shop's usual way of writing a date on a label. */
export const labelDate = (iso: string) => {
  const [y, m, d] = iso.split('-').map(Number)
  return new Date(y, m - 1, d).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })
}

/** What a label line can show: name, price (not on a weight label: price null), each
 * "print on label" field, the shop's name, packed and expiry dates (LBL-3, LBL-4), or nothing. */
export const slotOptions = (name: string, price: string | null, fields: DetailRow[], x?: LabelExtras): SlotOption[] => [
  { key: 'name', label: 'Name', value: name },
  ...(price === null ? [] : [{ key: 'price', label: 'Price', value: price }]),
  ...fields.map((f) => ({ key: `f:${f.label}`, label: f.label, value: f.value })),
  ...(x ? [
    { key: 'shop', label: 'Shop name', value: x.shop },
    { key: 'packed', label: 'Packed date', value: `Packed ${labelDate(x.today)}` },
    x.expiry === null
      ? { key: 'expiry', label: 'Expiry date — not tracked', value: '', disabled: true }
      : { key: 'expiry', label: 'Expiry date', value: x.expiry ? `Exp ${labelDate(x.expiry)}` : '' },
  ] : []),
  { key: 'none', label: '— none —', value: '' },
]

/** Which batch's expiry a label prints (LBL-3): one date in stock → that lot; several →
 * ask, soonest first (the one sold first); none → neither. */
export function expiryChoice(lots: Lot[]): { lot?: Lot; ask: Lot[] } {
  const dated = lots.filter((l) => l.expiryDate && num(l.qtyRemaining) > 0).sort((a, b) => a.expiryDate.localeCompare(b.expiryDate))
  if (!dated.length) return { ask: [] }
  if (new Set(dated.map((l) => l.expiryDate)).size === 1) return { lot: dated[0], ask: [] }
  return { ask: dated }
}

export const slotValue = (opts: SlotOption[], key: string) => opts.find((o) => o.key === key)?.value ?? ''

/** Stickers for a quantity: whole, 1..200. */
export const labelCount = (qty: number) => (Number.isFinite(qty) && qty >= 1 ? Math.min(200, Math.floor(qty)) : 1)
