import { describe, expect, it } from 'vitest'
import { comboPrice, combos, inheritAt, commonName, guessValues, type DraftLevel, type DraftValue } from './levels'

const vs = (...t: string[]): DraftValue[] => t.map((text) => ({ text, price: '', whole: '', cost: '' }))

const name = (c: DraftValue[]) => ['Case', ...c.map((v) => v.text)].join(' ')

describe('combos (same cases as the server, families/tree_test.go)', () => {
  it('VAR-1/2: shared colours, except a parent with its own', () => {
    const levels: DraftLevel[] = [
      { name: 'Model', values: vs('S21', 'S22', 'S23', 'iPhone 14'), own: [] },
      { name: 'Colour', values: vs('Black', 'Blue', 'Red'), own: [{ parent: 'iphone 14', skip: ['Black', 'Blue', 'Red'], values: vs('Black', 'Pink', 'Gold') }] },
    ]
    const got = combos(levels).map(name)
    expect(got).toHaveLength(12)
    expect(got[0]).toBe('Case S21 Black')
    expect(got[11]).toBe('Case iPhone 14 Gold')
    expect(got).not.toContain('Case iPhone 14 Red')
  })
  it('three levels, an override at the second only', () => {
    const got = combos([
      { name: 'For', values: vs('Men', 'Kids'), own: [] },
      { name: 'Colour', values: vs('Black', 'White'), own: [] },
      { name: 'Size', values: vs('40', '41'), own: [{ parent: 'White', skip: ['40', '41'], values: vs('42') }] },
    ]).map(name)
    expect(got).toEqual(['Case Men Black 40', 'Case Men Black 41', 'Case Men White 42', 'Case Kids Black 40', 'Case Kids Black 41', 'Case Kids White 42'])
  })
  it('an empty own set falls back to the shared values', () => {
    expect(combos([{ name: 'A', values: vs('x'), own: [] }, { name: 'B', values: vs('1'), own: [{ parent: 'x', skip: [], values: vs() }] }]).map(name)).toEqual(['Case x 1'])
  })
  it('nothing without levels or values', () => {
    expect(combos([])).toEqual([])
    expect(combos([{ name: 'A', values: vs(), own: [] }])).toEqual([])
  })
})

describe('extras and left out (VAR-2)', () => {
  it('own values add to the shared ones; a ticked-off one is left out', () => {
    const got = combos([
      { name: 'Size', values: vs('S', 'L'), own: [] },
      { name: 'Colour', values: vs('Red', 'Black'), own: [{ parent: 'S', skip: [], values: vs('Green') }, { parent: 'L', skip: ['Red'], values: [] }] },
    ]).map(name)
    expect(got).toEqual(['Case S Red', 'Case S Black', 'Case S Green', 'Case L Black'])
  })
})

describe('prices (VAR-5)', () => {
  it('the last priced value wins, else the family price', () => {
    const levels: DraftLevel[] = [
      { name: 'Size', values: [{ text: 'S', price: '120', whole: '', cost: '' }, { text: 'M', price: '', whole: '', cost: '' }], own: [] },
      { name: 'Colour', values: vs('Black'), own: [] },
    ]
    expect(combos(levels).map((c) => comboPrice(c, '150'))).toEqual(['120', '150'])
  })
})

describe('Make a family guesses', () => {
  it('names the family by the words every product starts with', () => {
    expect(commonName(['Shoe X 40', 'shoe x 41', 'Shoe X 42 big'])).toBe('Shoe X')
    expect(commonName(['Tape'])).toBe('')
    expect(commonName(['Phone case S21', 'Phone cover'])).toBe('Phone')
  })
  it('reads values from the end of a name', () => {
    expect(guessValues('Case iPhone 14 Gold', 'Case', 2)).toEqual(['iPhone 14', 'Gold'])
    expect(guessValues('shoe x 41', 'Shoe X', 1)).toEqual(['41'])
    expect(guessValues('Case', 'Case', 2)).toEqual(['', ''])
  })
})

describe('the grey hint of an empty box (VAR-5)', () => {
  const fam = { price: '150', whole: '', cost: '90' }
  const size = { name: 'Size', values: [{ price: '120', whole: '', cost: '' }, { price: '', whole: '', cost: '' }] }
  const colour = { name: 'Colour', values: [{ price: '', whole: '', cost: '' }] }
  it('level 1: the family\'s', () => expect(inheritAt([size, colour], 0, fam)).toEqual(fam))
  it('after a priced level: as that level', () => expect(inheritAt([size, colour], 1, fam)).toEqual({ price: 'as Size', whole: '', cost: '90' }))
  it('a parent\'s own values: the parent\'s amount', () => expect(inheritAt([size, colour], 1, fam, { price: '180', whole: '', cost: '' }).price).toBe('180'))
})
