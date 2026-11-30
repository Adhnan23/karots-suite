import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { TillProduct } from '@/api/types.gen'
import { ProductRow } from './ProductRow'
import { ProductTile } from './ProductTile'

const p: TillProduct = {
  id: 7, name: 'Red shoe', nameLocal: '', barcode: '', sellingPrice: '2500.00', wholesalePrice: '0.00', taxRate: '0', stockQty: '4',
  unitAbbr: 'pcs', unitAllowDecimal: false, isService: false, trackSerial: false, warrantyMonths: 0, lowStock: false, emoji: '',
  picture: '/uploads/products/ab.jpg', badges: [], packs: [],
}
const tile = (over: Partial<TillProduct>, pic?: 'top' | 'side' | 'off', size: 'L' | 'M' | 'S' = 'L') =>
  render(<ProductTile p={{ ...p, ...over }} sym="Rs." note={null} onAdd={vi.fn()} onInfo={vi.fn()} size={size} pic={pic} />).container

describe('PIC-3 a product card shows its picture as the layout says', () => {
  it('on top', () => expect(tile({}, 'top').querySelector('img.aspect-\\[4\\/3\\]')).not.toBeNull())
  it('beside the name, the default (a layout saved before pictures)', () => expect(tile({}, undefined, 'M').querySelector('img.h-10')).not.toBeNull())
  it('off: no picture, the first-letter mark as always', () => {
    const c = tile({}, 'off')
    expect(c.querySelector('img')).toBeNull()
    expect(c.textContent).toContain('R')
  })
  it('no picture: the card it always had', () => expect(tile({ picture: '' }, 'top').querySelector('img')).toBeNull())
  it("a file that won't load hides itself and the mark comes back", () => {
    const c = tile({ emoji: '👟' }, 'top')
    fireEvent.error(c.querySelector('img')!)
    expect(c.querySelector('img')).toBeNull()
    expect(screen.getByText('👟')).toBeTruthy()
  })
  it('a List row shows a small one unless off', () => {
    const row = (pic: 'side' | 'off') => render(<ProductRow p={p} sym="Rs." note={null} onAdd={vi.fn()} onInfo={vi.fn()} pic={pic} />).container
    expect(row('side').querySelector('img')).not.toBeNull()
    expect(row('off').querySelector('img')).toBeNull()
  })
})
