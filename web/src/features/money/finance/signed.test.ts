import { describe, expect, it } from 'vitest'
import { signed } from './signed'

describe('RPT-39 a plugin P&L line keeps its sign', () => {
  it('a cost line shows a minus and its size, never "+ −"', () => {
    expect(signed('-1200.00')).toEqual({ sign: '−', amount: '1200.00' })
    expect(signed('300.00')).toEqual({ sign: '+', amount: '300.00' })
    expect(signed('0')).toEqual({ sign: '+', amount: '0' })
  })
})
