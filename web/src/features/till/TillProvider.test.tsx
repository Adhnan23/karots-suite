import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, render } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { slots } from '@/plugins/slots'
import type { TillView } from './cart/view'
import { TillProvider, useTill } from './TillProvider'

let till: ReturnType<typeof useTill> | null = null
function Grab() { till = useTill(); return null }

function mount() {
  const qc = new QueryClient()
  qc.setQueryData(['till', 'customers'], [{ id: 9, name: 'Mr. Fazil' }])
  return render(<QueryClientProvider client={qc}><TillProvider userId={Math.random()} saleType="retail"><Grab /></TillProvider></QueryClientProvider>)
}

const product = { id: 1, name: 'Panadol', nameLocal: '', barcode: '', sellingPrice: '120', wholesalePrice: '0', taxRate: '0', stockQty: '10', unitAbbr: 'pc', unitAllowDecimal: false, isService: false, trackSerial: false, warrantyMonths: 0, lowStock: false, emoji: '', badges: [] }

describe('till watchers (CSC-3, CSC-4, CSC-11)', () => {
  afterEach(() => { slots.tillWatchers.length = 0; till = null; sessionStorage.clear() })

  it('hands every watcher the view on each change, with the picked customer’s name', () => {
    const seen: TillView[] = []
    slots.tillWatchers.push({ key: 't', onView: (v) => seen.push(v), onPaid: () => {} })
    mount()
    act(() => till!.dispatch({ type: 'add', product: product as never, lots: [] }))
    act(() => till!.dispatch({ type: 'customer', id: 9 }))
    expect(seen.at(-1)!.lines).toHaveLength(1)
    expect(seen.at(-1)!.total).toBe(120)
    expect(seen.at(-1)!.customer).toBe('Mr. Fazil')
  })

  it('a watcher that throws stops neither the till nor the other watchers', () => {
    const seen: TillView[] = []
    slots.tillWatchers.push({ key: 'bad', onView: () => { throw new Error('boom') }, onPaid: () => {} })
    slots.tillWatchers.push({ key: 'ok', onView: (v) => seen.push(v), onPaid: () => {} })
    mount()
    act(() => till!.dispatch({ type: 'add', product: product as never, lots: [] }))
    expect(till!.state.lines).toHaveLength(1)
    expect(seen.at(-1)!.lines).toHaveLength(1)
  })

  it('leaving the till (sign out, lock) sends an empty view', () => {
    const seen: TillView[] = []
    slots.tillWatchers.push({ key: 't', onView: (v) => seen.push(v), onPaid: () => {} })
    const r = mount()
    act(() => till!.dispatch({ type: 'add', product: product as never, lots: [] }))
    r.unmount()
    expect(seen.at(-1)!.lines).toHaveLength(0)
  })
})
