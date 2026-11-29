import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Lot, TillConfig, TillProduct } from '@/api/types.gen'
import { configQuery, priceOptionsQuery } from '../api'
import { TillProvider, useTill } from '../TillProvider'
import { TillUiProvider, useTillUi } from '../TillUi'
import { useAddWeight } from './useAddWeight'

const toastError = vi.fn()
vi.mock('sonner', () => ({ toast: Object.assign(vi.fn(), { error: (m: string) => toastError(m), success: vi.fn(), info: vi.fn(), warning: vi.fn() }) }))

const cfg = { symbol: 'Rs.', defaultSaleType: 'retail', askToPrint: false, shop: { name: 'Shop', address: '', phone: '', footer: '' } } as unknown as TillConfig
const rice: TillProduct = {
  id: 12, name: 'Red Rice', nameLocal: '', barcode: '', sellingPrice: '200.00', wholesalePrice: '0', taxRate: '0',
  stockQty: '10', unitAbbr: 'kg', unitAllowDecimal: true, isService: false, stockFrozen: false, trackSerial: false,
  warrantyMonths: 0, lowStock: false, emoji: '', badges: [], packs: [],
}
const lot = (batchId: number, price: string, qty: string): Lot => ({ batchId, batchNo: '', expiryDate: '', qtyRemaining: qty, price, receivedAt: '2026-09-01', recalled: false })

let product: TillProduct | null
let lots: Lot[]
function setup(options: Record<string, Lot[]> = {}) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  qc.setQueryData(configQuery.queryKey, cfg)
  qc.setQueryData(priceOptionsQuery.queryKey, options)
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={qc}><TillProvider userId={1} saleType="retail"><TillUiProvider>{children}</TillUiProvider></TillProvider></QueryClientProvider>
  )
  return renderHook(() => ({ till: useTill(), ui: useTillUi(), add: useAddWeight() }), { wrapper })
}

describe('useAddWeight (SALE-54, SALE-55)', () => {
  beforeEach(() => {
    sessionStorage.clear(); toastError.mockReset()
    product = rice
    lots = [lot(5, '220.00', '3'), lot(6, '200.00', '3')]
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (url.endsWith('/till/products/12/lots')) return Response.json(lots)
      if (url.endsWith('/till/products/12')) return product ? Response.json(product) : Response.json({ error: { code: 'NOT_FOUND', message: 'no' } }, { status: 404 })
      return Response.json({ error: { code: 'NOT_FOUND', message: 'no' } }, { status: 404 })
    }))
  })
  afterEach(() => vi.unstubAllGlobals())

  it('batch in stock: that batch, its price, the label quantity, no price question', async () => {
    const { result } = setup({ 12: lots })
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 1.25 }))
    expect(result.current.till.state.lines).toMatchObject([{ productId: 12, batchId: 5, unitPrice: 220, qty: 1.25 }])
    expect(result.current.ui.dialog).toBeNull()
  })
  it('the same sticker twice: one line, quantities add', async () => {
    const { result } = setup({ 12: lots })
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 1.25 }))
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 1.25 }))
    expect(result.current.till.state.lines).toMatchObject([{ batchId: 5, qty: 2.5 }])
  })
  it('more than the batch has left splits onto the next lot', async () => {
    lots = [lot(5, '220.00', '1.5'), lot(6, '200.00', '3')]
    const { result } = setup({ 12: lots })
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 2 }))
    expect(result.current.till.state.lines).toMatchObject([{ batchId: 5, qty: 1.5 }, { batchId: 6, qty: 0.5, unitPrice: 200 }])
  })
  it('heavier than the batch with no other lot: the whole bag sells, found at till (SALE-54)', async () => {
    lots = [lot(5, '220.00', '1.5')]
    const { result } = setup({})
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 2 }))
    expect(result.current.till.state.lines).toMatchObject([{ batchId: 5, qty: 2, unitPrice: 220, allowOversell: true }])
  })
  it('a second bag that takes the batch past its count: still whole, found at till', async () => {
    lots = [lot(5, '220.00', '2')]
    const { result } = setup({})
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 1.25 }))
    expect(result.current.till.state.lines[0].allowOversell).toBeFalsy()
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 1.25 }))
    expect(result.current.till.state.lines).toMatchObject([{ batchId: 5, qty: 2.5, allowOversell: true }])
  })
  it('the next lot too small: the bag still sells whole, the rest found at till (SALE-54)', async () => {
    lots = [lot(5, '220.00', '1.5'), lot(6, '200.00', '0.2')]
    const { result } = setup({})
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 2 }))
    const ls = result.current.till.state.lines
    expect(ls.reduce((n, l) => n + l.qty, 0)).toBeCloseTo(2)
    expect(ls[0]).toMatchObject({ batchId: 5, qty: 1.5 })
  })
  it('the next lot already in the cart: the bag still sells whole', async () => {
    lots = [lot(5, '220.00', '1.5'), lot(6, '200.00', '3')]
    const { result } = setup({})
    await act(() => result.current.add({ productId: 12, batchId: 6, qty: 1 }))
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 2 }))
    expect(result.current.till.state.lines.reduce((n, l) => n + l.qty, 0)).toBeCloseTo(3)
  })
  it('a recalled next lot takes none of the bag', async () => {
    lots = [lot(5, '220.00', '1.5'), { ...lot(6, '200.00', '3'), recalled: true }]
    const { result } = setup({})
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 2 }))
    expect(result.current.till.state.lines).toMatchObject([{ batchId: 5, qty: 2, allowOversell: true }])
  })
  it('a bag the batch covers is not marked found at till', async () => {
    const { result } = setup({ 12: lots })
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 1.25 }))
    expect(result.current.till.state.lines[0].allowOversell).toBeFalsy()
  })
  it('gone batch with prices disagreeing: the price question, with the label quantity', async () => {
    const { result } = setup({ 12: lots })
    await act(() => result.current.add({ productId: 12, batchId: 99, qty: 1.25 }))
    expect(result.current.till.state.lines).toEqual([])
    expect(result.current.ui.dialog).toMatchObject({ kind: 'pricePick', units: 1.25 })
  })
  it('gone batch, nothing to ask: added with the label quantity', async () => {
    lots = []
    const { result } = setup({})
    await act(() => result.current.add({ productId: 12, batchId: 0, qty: 1.25 }))
    expect(result.current.till.state.lines).toMatchObject([{ productId: 12, batchId: 0, qty: 1.25, unitPrice: 200 }])
  })
  it('weight sticker for an item not sold by weight adds nothing', async () => {
    product = { ...rice, unitAllowDecimal: false }
    const { result } = setup({ 12: lots })
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 1.25 }))
    expect(result.current.till.state.lines).toEqual([])
    expect(toastError).toHaveBeenCalledWith("This weight sticker is for an item that can't be sold by weight now")
  })
  it('a real product whose barcode looks like a weight code still scans as that product', async () => {
    product = null
    const soap = { ...rice, id: 30, name: 'Soap 20-digit', unitAllowDecimal: false }
    vi.stubGlobal('fetch', vi.fn(async (url: string) => url.includes('/till/products/barcode/98000012000005001250')
      ? Response.json(soap) : Response.json({ error: { code: 'NOT_FOUND', message: 'no' } }, { status: 404 })))
    const { result } = setup({})
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 1.25 }, '98000012000005001250'))
    expect(result.current.till.state.lines).toMatchObject([{ productId: 30, qty: 1 }])
    expect(toastError).not.toHaveBeenCalled()
  })
  it('a product that is gone adds nothing, same words', async () => {
    product = null
    const { result } = setup({})
    await act(() => result.current.add({ productId: 12, batchId: 5, qty: 1.25 }))
    expect(result.current.till.state.lines).toEqual([])
    expect(toastError).toHaveBeenCalledWith("This weight sticker is for an item that can't be sold by weight now")
  })
})
