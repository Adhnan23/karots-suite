import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TillView } from '../slots'
import { createPusher } from './push'

const view = (total: number): TillView => ({ lines: [], count: 0, lastKey: 0, customer: '', saved: 0, total, given: 0, change: 0, due: 0 })
const paid = { total: 100, given: 150, change: 50, methods: ['cash'], customer: '', saved: 0 }
const flush = () => vi.advanceTimersByTimeAsync(0)

describe('the till side of the customer screen (CSC-4)', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('five views within 120 ms send one PUT with the last', async () => {
    const send = vi.fn(async () => {})
    const p = createPusher(send, async () => true)
    for (let i = 1; i <= 5; i++) p.onView(view(i))
    await vi.advanceTimersByTimeAsync(120)
    expect(send).toHaveBeenCalledTimes(1)
    expect(send).toHaveBeenCalledWith('/x/customerscreen/view', 'PUT', view(5))
  })

  it('paid goes at once and a waiting view is dropped', async () => {
    const send = vi.fn(async () => {})
    const p = createPusher(send, async () => true)
    await flush()
    p.onView(view(1))
    p.onPaid(paid)
    await vi.advanceTimersByTimeAsync(500)
    expect(send.mock.calls).toEqual([['/x/customerscreen/paid', 'POST', paid]])
  })

  it('a send that fails or never answers throws nothing and the next view still goes', async () => {
    let n = 0
    const send = vi.fn(() => (++n === 1 ? Promise.reject(new Error('down')) : new Promise<void>(() => {})))
    const p = createPusher(send, async () => true)
    expect(() => p.onView(view(1))).not.toThrow()
    await vi.advanceTimersByTimeAsync(120)
    p.onView(view(2))
    await vi.advanceTimersByTimeAsync(120)
    expect(send).toHaveBeenCalledTimes(2)
    p.onView(view(3)) // the second never answered: it is given up after 2 s
    await vi.advanceTimersByTimeAsync(2200)
    expect(send).toHaveBeenLastCalledWith('/x/customerscreen/view', 'PUT', view(3))
  })

  it('views made while a send is out go as one follow-up', async () => {
    let done = () => {}
    const send = vi.fn(() => new Promise<void>((r) => { done = r }))
    const p = createPusher(send, async () => true)
    p.onView(view(1))
    await vi.advanceTimersByTimeAsync(120)
    p.onView(view(2))
    p.onView(view(3))
    await vi.advanceTimersByTimeAsync(500)
    expect(send).toHaveBeenCalledTimes(1)
    done()
    await vi.advanceTimersByTimeAsync(200)
    expect(send).toHaveBeenCalledTimes(2)
    expect(send).toHaveBeenLastCalledWith('/x/customerscreen/view', 'PUT', view(3))
  })

  it('a till with no linked screen sends nothing, and asks again a minute later', async () => {
    const send = vi.fn(async () => {})
    let linked = false
    const isLinked = vi.fn(async () => linked)
    const p = createPusher(send, isLinked)
    p.onView(view(1))
    p.onPaid(paid)
    await vi.advanceTimersByTimeAsync(500)
    expect(send).not.toHaveBeenCalled()
    linked = true
    await vi.advanceTimersByTimeAsync(60_000)
    p.onView(view(2))
    await vi.advanceTimersByTimeAsync(200)
    expect(send).toHaveBeenCalledWith('/x/customerscreen/view', 'PUT', view(2))
  })

  it('after pairing it sends the latest view straight away', async () => {
    const send = vi.fn(async () => {})
    let linked = false
    const p = createPusher(send, async () => linked)
    p.onView(view(7))
    await vi.advanceTimersByTimeAsync(200)
    linked = true
    p.relink()
    await vi.advanceTimersByTimeAsync(200)
    expect(send).toHaveBeenCalledWith('/x/customerscreen/view', 'PUT', view(7))
  })
})
