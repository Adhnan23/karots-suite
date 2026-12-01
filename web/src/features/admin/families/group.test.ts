import { describe, expect, it } from 'vitest'
import { familySum, variantName } from './group'

describe('family folds (VAR-20)', () => {
  it('a variant reads as its values, or its name without the family in front', () => {
    expect(variantName({ name: 'Phone case S22 Black', familyId: 1, variantValues: ['S22', 'Black'] })).toBe('S22 · Black')
    expect(variantName({ name: 'Phone case S22 Black', familyId: 1, familyName: 'Phone case' })).toBe('S22 Black')
    expect(variantName({ name: 'Phone cases', familyId: 1, familyName: 'Phone case' })).toBe('Phone cases')
    expect(variantName({ name: 'Charger' })).toBe('Charger')
  })
  it('sums only that family', () => {
    const rows = [{ familyId: 1, v: 2 }, { v: 5 }, { familyId: 1, v: 3 }, { familyId: 2, v: 9 }]
    expect(familySum(rows, 1, (r) => r.v)).toBe(5)
  })
})
