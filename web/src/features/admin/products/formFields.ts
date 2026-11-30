import type { ProductFormDefaults, ProductRequest } from '@/api/types.gen'
import { num } from '@/lib/money'

/** The product form's optional fields a shop can hide (FORM-1). Name, category, unit,
 * prices and barcode always show (FORM-5). Plugin sections are switched by their slot key. */
export const CORE_FIELDS = [
  { key: 'picture', label: 'Picture' },
  { key: 'local', label: 'Local name' },
  { key: 'wholesale', label: 'Wholesale price' },
  { key: 'tax', label: 'Tax %' },
  { key: 'supplier', label: 'Preferred supplier', stock: true },
  { key: 'reorder', label: 'Reorder level', stock: true },
  { key: 'barcodes', label: 'Other barcodes' },
  { key: 'packs', label: 'Packs', stock: true },
  { key: 'serial', label: 'Serial numbers + warranty', stock: true },
  { key: 'notForSale', label: 'Not for sale', stock: true },
] as const

export const NO_DEFAULTS: ProductFormDefaults = { taxRate: '', supplierId: 0, reorderAuto: true, reorderLevel: 0, trackSerial: false, warrantyMonths: 0, notForSale: false }

/** FORM-2: a new product starts at the shop's defaults, shown or hidden. */
export function applyDefaults(f: ProductRequest, d: ProductFormDefaults): ProductRequest {
  const level = d.reorderLevel // Auto: the starting guess
  return {
    ...f, taxRate: num(d.taxRate) ? d.taxRate : f.taxRate, supplierId: d.supplierId || f.supplierId,
    reorderAuto: d.reorderAuto, reorderLevel: level, reorderStart: level,
    trackSerial: d.trackSerial, warrantyMonths: d.warrantyMonths, notForSale: d.notForSale,
  }
}

/** FORM-4: the optional core fields that hold a value that is neither empty nor the shop's default. */
export function filledCore(p: ProductRequest, has: { barcodes: number; packs: number }, d: ProductFormDefaults): Set<string> {
  const auto = p.reorderAuto ?? true
  const on: Record<string, boolean> = {
    picture: !!p.picture,
    local: !!p.nameLocal.trim(),
    wholesale: num(p.wholesalePrice) > 0,
    tax: num(p.taxRate) > 0 && num(p.taxRate) !== num(d.taxRate),
    supplier: p.supplierId > 0 && p.supplierId !== d.supplierId,
    reorder: !auto && (d.reorderAuto || p.reorderLevel !== d.reorderLevel),
    barcodes: has.barcodes > 0,
    packs: has.packs > 0,
    serial: (p.trackSerial || p.warrantyMonths > 0) && (p.trackSerial !== d.trackSerial || p.warrantyMonths !== d.warrantyMonths),
    notForSale: !!p.notForSale && !d.notForSale,
  }
  return new Set(Object.keys(on).filter((k) => on[k]))
}

/** A field shows unless the shop hides it and it holds nothing of its own. */
export const visible = (key: string, hidden: readonly string[], filled: Set<string>) => !hidden.includes(key) || filled.has(key)
