import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { SAMPLE_CASHIER, SAMPLE_VIEW } from '../../sample'
import type { Look, Offer } from '../types'
import { DESIGNS } from '.'

const look = (ticker: string[], offers: Offer[] = []): Look => ({
  settings: { design: 'split', colours: {}, idleBig: '', idleSmall: '', paidBig: '', paidSmall: '', ticker, adsWhileSelling: true, paidSeconds: 6, offersOff: [] },
  media: [],
  shop: { name: 'Iman Pharmacy', nameLocal: '', address: 'Kalpitiya', phone: '032 000 0000', logo: '', palette: '' },
  offers, offerSources: [],
})
// Panadol (product 1 in the sample sale) + Vitamin C: a combo the sample cart holds half of.
const deal: Offer = { key: 'combos-1', kind: 'Deal', title: 'Cold care pack', was: '440.00', now: '380.00', save: '60.00', ends: '',
  items: [{ productId: 1, name: 'Panadol 500mg', qty: '2' }, { productId: 99, name: 'Vitamin C', qty: '1' }] }

Element.prototype.scrollIntoView ??= () => {} // jsdom has none; the cart scrolls to its last line

describe('every design', () => {
  afterEach(cleanup)

  for (const d of DESIGNS) {
    it(`${d.label}: the moving adverts run along the bottom; none written, no strip (CSC-14)`, () => {
      const { unmount } = render(<d.Draw look={look(['Fresh bread daily'])} phase={{ kind: 'idle' }} cashier="" />)
      expect(screen.getByText(/Fresh bread daily/)).toBeTruthy()
      unmount()
      render(<d.Draw look={look([])} phase={{ kind: 'idle' }} cashier="" />)
      expect(screen.queryByText(/★/)).toBeNull()
    })

    it(`${d.label}: the money typed at Pay shows live — Given and the change, or what is still to pay (CSC-13)`, () => {
      const { unmount } = render(<d.Draw look={look([])} phase={{ kind: 'selling', view: SAMPLE_VIEW }} cashier={SAMPLE_CASHIER} />)
      expect(screen.getByText('2,000.00')).toBeTruthy()
      expect(screen.getByText(/Your change/)).toBeTruthy()
      expect(screen.getByText('422.50')).toBeTruthy()
      unmount()
      render(<d.Draw look={look([])} phase={{ kind: 'selling', view: { ...SAMPLE_VIEW, given: 1000, change: 0, due: 577.5 } }} cashier="" />)
      expect(screen.getByText(/Still to pay/)).toBeTruthy()
      expect(screen.getByText('577.50')).toBeTruthy()
      expect(screen.queryByText(/Your change/)).toBeNull()
    })

    it(`${d.label}: nothing typed yet shows neither (CSC-13)`, () => {
      render(<d.Draw look={look([])} phase={{ kind: 'selling', view: { ...SAMPLE_VIEW, given: 0, change: 0, due: 1577.5 } }} cashier="" />)
      expect(screen.queryByText(/Given/)).toBeNull()
      expect(screen.queryByText(/Still to pay/)).toBeNull()
    })
  }

  for (const d of DESIGNS.filter((x) => x.key !== 'clock')) {
    it(`${d.label}: with no pictures the shop fills their place, never an empty block (CSC-14)`, () => {
      const { unmount } = render(<d.Draw look={look([])} phase={{ kind: 'idle' }} cashier="" />)
      expect(screen.getByLabelText('The shop').textContent).toContain('Welcome') // its name is beside it already
      unmount()
      if (d.key === 'split') return // its lines fill the pictures' side while selling
      render(<d.Draw look={look([])} phase={{ kind: 'selling', view: SAMPLE_VIEW }} cashier="" />)
      const card = screen.getByLabelText('The shop')
      expect(card.textContent).toContain('Iman Pharmacy')
      expect(card.textContent).toContain('Kalpitiya · 032 000 0000')
    })
  }

  for (const d of DESIGNS) {
    it(`${d.label}: the shop's offers show when nobody is buying (CSC-15)`, () => {
      render(<d.Draw look={look([], [deal])} phase={{ kind: 'idle' }} cashier="" />)
      expect(screen.getAllByText(/Cold care pack/).length).toBeGreaterThan(0)
      expect(screen.getAllByText(/380\.00/).length).toBeGreaterThan(0)
    })

    it(`${d.label}: a cart holding part of a combo says what to add and what it saves (CSC-16)`, () => {
      const { unmount } = render(<d.Draw look={look([], [deal])} phase={{ kind: 'selling', view: SAMPLE_VIEW }} cashier="" />)
      const note = screen.getByRole('note')
      expect(note.textContent).toContain('Add Vitamin C and save 60.00')
      unmount()
      render(<d.Draw look={look([], [])} phase={{ kind: 'selling', view: SAMPLE_VIEW }} cashier="" />)
      expect(screen.queryByRole('note')).toBeNull()
    })
  }

  it('Clock & ticker: the clock alone with no pictures or offers; a panel beside it with either (CSC-15)', () => {
    const clock = DESIGNS.find((x) => x.key === 'clock')!
    const { unmount } = render(<clock.Draw look={look([])} phase={{ kind: 'idle' }} cashier="" />)
    expect(screen.queryByLabelText(/^Offer:/)).toBeNull()
    expect(screen.queryByLabelText('The shop')).toBeNull()
    unmount()
    render(<clock.Draw look={look([], [deal])} phase={{ kind: 'idle' }} cashier="" />)
    expect(screen.getByLabelText('Offer: Cold care pack')).toBeTruthy()
  })
})
