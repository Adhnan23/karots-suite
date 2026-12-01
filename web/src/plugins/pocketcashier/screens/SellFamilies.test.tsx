import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import type { CopyProduct, TillCopy } from '@/api/types.gen'
import { initialState } from '@/features/till/cart/store'
import { search } from '../catalog'
import { foldRows, type PhoneFamily } from '../families'
import { Sell } from './Sell'

// PKT-17: Phone case — Model S21 / iPhone 14; Colour Black, Blue, and the iPhone's own Gold (no Blue).
const prod = (id: number, name: string, stock = '3') => ({
  id, name, nameLocal: '', barcode: '', sellingPrice: '1500.00', wholesalePrice: '0.00', taxRate: '0', stockQty: stock,
  unitAbbr: 'pcs', unitAllowDecimal: false, isService: false, trackSerial: false, warrantyMonths: 0, lowStock: false, emoji: '',
  badges: [], packs: [], categoryId: 1, barcodes: [], packCodes: [],
}) as unknown as CopyProduct
const products = [prod(1, 'Phone case S21 Black'), prod(2, 'Phone case S21 Blue', '0'), prod(3, 'Phone case iPhone 14 Black'), prod(4, 'Phone case iPhone 14 Gold'), prod(9, 'Charger')]
const fam: PhoneFamily = {
  id: 7, name: 'Phone case', barcode: 'FAM-7',
  levels: [
    { id: 1, name: 'Model', position: 1, values: [{ id: 11, parentId: 0, text: 'S21' }, { id: 12, parentId: 0, text: 'iPhone 14' }], skips: [] },
    { id: 2, name: 'Colour', position: 2, values: [{ id: 21, parentId: 0, text: 'Black' }, { id: 22, parentId: 0, text: 'Blue' }, { id: 23, parentId: 12, text: 'Gold' }], skips: [{ parentId: 12, valueId: 22 }] },
  ],
  variants: [{ productId: 1, valueIds: [11, 21] }, { productId: 2, valueIds: [11, 22] }, { productId: 3, valueIds: [12, 21] }, { productId: 4, valueIds: [12, 23] }],
}
const copy = { symbol: 'Rs.', priceOptions: {}, products, categories: [], customers: [] } as unknown as TillCopy

function sell() {
  const seen: { type: string; product?: CopyProduct }[] = []
  render(<Sell copy={copy} cart={initialState('retail')} dispatch={(a) => seen.push(a as never)} live={false} families={[fam]} />)
  return seen
}
const typed = (text: string) => fireEvent.change(screen.getByLabelText('Search or scan'), { target: { value: text } })

describe('families on the phone (PKT-17)', () => {
  afterEach(cleanup)

  it('folds like the PC: one row, unless the words narrow it to 3 or fewer', () => {
    const names = (text: string) => foldRows(search(copy, text), [fam], text).map((r) => ('family' in r ? `F:${r.family.name}` : r.product.name))
    expect(names('')).toEqual(['F:Phone case', 'Charger'])
    expect(names('case')).toEqual(['F:Phone case'])
    expect(names('case iphone')).toEqual(['Phone case iPhone 14 Black', 'Phone case iPhone 14 Gold'])
  })

  it('tapping the family asks one level at a time and adds the variant; the iPhone has its own colours', () => {
    const seen = sell()
    const list = screen.getByRole('list', { name: 'Products' })
    fireEvent.click(within(list).getByRole('button', { name: /Phone case/ }))
    fireEvent.click(screen.getByRole('button', { name: /iPhone 14/ }))
    const colours = screen.getByRole('list', { name: 'Colour' })
    expect(within(colours).queryByText('Blue')).toBeNull()
    fireEvent.click(within(colours).getByRole('button', { name: /Gold/ }))
    expect(seen.at(-1)).toMatchObject({ type: 'add', product: { id: 4 } })
  })

  it('sold out shows but still sells', () => {
    const seen = sell()
    fireEvent.click(within(screen.getByRole('list', { name: 'Products' })).getByRole('button', { name: /Phone case/ }))
    fireEvent.click(screen.getByRole('button', { name: /S21/ }))
    const blue = within(screen.getByRole('list', { name: 'Colour' })).getByRole('button', { name: /Blue/ })
    expect(blue.textContent).toContain('sold out')
    fireEvent.click(blue)
    expect(seen.at(-1)).toMatchObject({ type: 'add', product: { id: 2 } })
  })

  it("the family's barcode opens its picker", () => {
    sell()
    typed('FAM-7')
    fireEvent.submit(screen.getByLabelText('Search or scan').closest('form')!)
    expect(screen.getByText('Which model?')).toBeTruthy()
  })
})
