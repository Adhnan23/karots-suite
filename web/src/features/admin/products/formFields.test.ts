import { describe, expect, it } from 'vitest'
import type { ProductFormDefaults, ProductRequest } from '@/api/types.gen'
import { applyDefaults, filledCore, visible } from './formFields'

const none: ProductFormDefaults = { taxRate: '', supplierId: 0, reorderAuto: true, reorderLevel: 0, trackSerial: false, warrantyMonths: 0, notForSale: false }
const blank: ProductRequest = {
  name: 'Tape', nameLocal: '', barcode: '', categoryId: 1, unitId: 1, costPrice: '', sellingPrice: '', wholesalePrice: '', taxRate: '',
  reorderLevel: 0, reorderAuto: true, reorderStart: 0, trackSerial: false, warrantyMonths: 0, supplierId: 0, repriceStock: false, dupSourceName: '',
}
const shop: ProductFormDefaults = { taxRate: '18', supplierId: 7, reorderAuto: false, reorderLevel: 5, trackSerial: true, warrantyMonths: 12, notForSale: true }

describe('FORM-2 a new product starts at the shop defaults', () => {
  it('fills every default', () =>
    expect(applyDefaults(blank, shop)).toMatchObject({ taxRate: '18', supplierId: 7, reorderAuto: false, reorderLevel: 5, reorderStart: 5, trackSerial: true, warrantyMonths: 12, notForSale: true }))
  it('Auto keeps its starting guess', () =>
    expect(applyDefaults(blank, { ...none, reorderLevel: 3 })).toMatchObject({ reorderAuto: true, reorderLevel: 3, reorderStart: 3 }))
  it('no defaults leaves the blank form', () => expect(applyDefaults(blank, none)).toEqual({ ...blank, notForSale: false }))
})

describe('FORM-4 a hidden field shows when it holds a non-default value', () => {
  const p = { ...blank, wholesalePrice: '90', taxRate: '18', supplierId: 7, reorderAuto: false, reorderLevel: 5, trackSerial: true, warrantyMonths: 12 }
  it('wholesale set → filled; values equal to the defaults → not', () =>
    expect([...filledCore(p, { barcodes: 0, packs: 0 }, shop)].sort()).toEqual(['wholesale']))
  it('with no defaults, every set value is filled', () =>
    expect([...filledCore(p, { barcodes: 1, packs: 2 }, none)].sort()).toEqual(['barcodes', 'packs', 'reorder', 'serial', 'supplier', 'tax', 'wholesale']))
  it('empty values are never filled', () => expect(filledCore(blank, { barcodes: 0, packs: 0 }, shop).size).toBe(0))
  it('a local name, a picture and not for sale count', () =>
    expect([...filledCore({ ...blank, nameLocal: 'ටේප්', picture: '/uploads/products/ab.jpg', notForSale: true }, { barcodes: 0, packs: 0 }, none)].sort()).toEqual(['local', 'notForSale', 'picture']))
  it('a tax of 0 is empty', () => expect(filledCore({ ...blank, taxRate: '0' }, { barcodes: 0, packs: 0 }, none).has('tax')).toBe(false))
  it('visible: shown, or hidden but filled', () => {
    expect(visible('wholesale', [], new Set())).toBe(true)
    expect(visible('wholesale', ['wholesale'], new Set())).toBe(false)
    expect(visible('wholesale', ['wholesale'], new Set(['wholesale']))).toBe(true)
  })
})
