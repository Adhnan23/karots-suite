import { describe, expect, it } from 'vitest'
import { COLOUR_KEYS } from '../screen/colours'
import { moved, resetColours, used } from './logic'

describe('customer screen admin', () => {
  it('says how much of the 500 MB the slideshow uses', () => {
    expect(used([{ size: 52_428_800 }, { size: 1_048_576 }])).toEqual({ text: '51 MB of 500 MB used', full: false })
    expect(used([])).toEqual({ text: '0 MB of 500 MB used', full: false })
    expect(used([{ size: 500 * 1024 * 1024 }]).full).toBe(true)
  })
  it('moving a file up or down sends every id in the new shown order', () => {
    expect(moved([1, 2, 3], 2, -1)).toEqual([1, 3, 2])
    expect(moved([1, 2, 3], 0, 1)).toEqual([2, 1, 3])
    expect(moved([1, 2, 3], 0, -1)).toEqual([1, 2, 3])
    expect(moved([1, 2, 3], 2, 1)).toEqual([1, 2, 3])
  })
  it('Reset to palette clears every colour', () => {
    const c = resetColours()
    expect(Object.keys(c)).toEqual([])
    expect(COLOUR_KEYS.every((k) => !(k in c))).toBe(true)
  })
})
