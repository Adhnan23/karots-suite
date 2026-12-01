import { describe, expect, it } from 'vitest'
import type { FamilyLevel, TillProduct, TillVariant } from '@/api/types.gen'
import { gridOf } from './variantGrid'

const val = (id: number, text: string, parentId = 0) => ({ id, text, parentId, price: '', whole: '', cost: '' })
const v = (...ids: number[]): TillVariant => ({ valueIds: ids, product: { id: Number(ids.join('')) } as TillProduct })

describe('buying grid (VAR-19)', () => {
  const two: FamilyLevel[] = [
    { id: 1, name: 'Colour', position: 1, skips: [], values: [val(10, 'Black'), val(11, 'White')] },
    { id: 2, name: 'Size', position: 2, skips: [], values: [val(20, '40'), val(21, '41'), val(30, '42', 11)] },
  ]
  it('two levels: rows by the first, columns by the last; a missing cell stays empty', () => {
    const g = gridOf(two, [v(10, 20), v(10, 21), v(11, 30)], '')
    expect(g.tabs).toEqual([])
    expect(g.cols).toEqual(['40', '41', '42'])
    expect(g.rows.map((r) => [r.label, r.cells.map((c) => (c ? c.product.id : 0))])).toEqual([['Black', [1020, 1021, 0]], ['White', [0, 0, 1130]]])
  })
  it('shared columns first, then a parent\'s own', () => {
    const lv: FamilyLevel[] = [two[0], { id: 2, name: 'Size', position: 2, skips: [], values: [val(20, '40'), val(30, '42', 11), val(21, '41')] }]
    expect(gridOf(lv, [v(10, 20), v(10, 21), v(11, 30)], '').cols).toEqual(['40', '41', '42'])
  })
  it('one level: one row', () => {
    const g = gridOf([two[0]], [v(10), v(11)], '')
    expect(g.rows).toHaveLength(1)
    expect(g.cols).toEqual(['Black', 'White'])
  })
  it('three levels: the first is tabs', () => {
    const three: FamilyLevel[] = [{ id: 0, name: 'For', position: 1, skips: [], values: [val(1, 'Men'), val(2, 'Kids')] }, ...two]
    const vs = [v(1, 10, 20), v(1, 11, 30), v(2, 10, 21)]
    const g = gridOf(three, vs, '2')
    expect(g.tabs.map((t) => t.label)).toEqual(['Men', 'Kids'])
    expect(g.rows.map((r) => r.label)).toEqual(['Black'])
    expect(g.cols).toEqual(['41'])
  })
})
