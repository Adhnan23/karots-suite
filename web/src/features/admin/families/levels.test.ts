import { describe, expect, it } from 'vitest'
import { combos, commonName, guessValues, type DraftLevel } from './levels'

const name = (c: string[]) => ['Case', ...c].join(' ')

describe('combos (same cases as the server, families/tree_test.go)', () => {
  it('VAR-1/2: shared colours, except a parent with its own', () => {
    const levels: DraftLevel[] = [
      { name: 'Model', values: ['S21', 'S22', 'S23', 'iPhone 14'], own: [] },
      { name: 'Colour', values: ['Black', 'Blue', 'Red'], own: [{ parent: 'iphone 14', values: ['Black', 'Pink', 'Gold'] }] },
    ]
    const got = combos(levels).map(name)
    expect(got).toHaveLength(12)
    expect(got[0]).toBe('Case S21 Black')
    expect(got[11]).toBe('Case iPhone 14 Gold')
    expect(got).not.toContain('Case iPhone 14 Red')
  })
  it('three levels, an override at the second only', () => {
    const got = combos([
      { name: 'For', values: ['Men', 'Kids'], own: [] },
      { name: 'Colour', values: ['Black', 'White'], own: [] },
      { name: 'Size', values: ['40', '41'], own: [{ parent: 'White', values: ['42'] }] },
    ]).map(name)
    expect(got).toEqual(['Case Men Black 40', 'Case Men Black 41', 'Case Men White 42', 'Case Kids Black 40', 'Case Kids Black 41', 'Case Kids White 42'])
  })
  it('an empty own set falls back to the shared values', () => {
    expect(combos([{ name: 'A', values: ['x'], own: [] }, { name: 'B', values: ['1'], own: [{ parent: 'x', values: [] }] }])).toEqual([['x', '1']])
  })
  it('nothing without levels or values', () => {
    expect(combos([])).toEqual([])
    expect(combos([{ name: 'A', values: [], own: [] }])).toEqual([])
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
