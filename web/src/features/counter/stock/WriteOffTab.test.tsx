import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Lot, TillConfig, TillProduct } from '@/api/types.gen'
import { configQuery } from '@/features/till/api'
import { WriteOffTab } from './WriteOffTab'

vi.mock('sonner', () => ({ toast: Object.assign(vi.fn(), { error: vi.fn(), success: vi.fn() }) }))
const cfg = { symbol: 'Rs.' } as TillConfig
const rice: TillProduct = {
  id: 12, name: 'Red Rice', nameLocal: '', barcode: '', sellingPrice: '220.00', wholesalePrice: '0', taxRate: '0', stockQty: '8',
  unitAbbr: 'kg', unitAllowDecimal: true, isService: false, stockFrozen: false, trackSerial: false, warrantyMonths: 0, lowStock: false,
  emoji: '', badges: [], packs: [],
}
const lot = (batchId: number, qty: string): Lot => ({ batchId, batchNo: '', expiryDate: '', qtyRemaining: qty, price: '220.00', receivedAt: '2026-09-01', recalled: false })
let lots: Lot[]

beforeEach(() => {
  lots = [lot(5, '3'), lot(6, '5')]
  vi.stubGlobal('fetch', vi.fn(async (url: string) => {
    if (url.endsWith('/till/products/12/lots')) return Response.json(lots)
    if (url.endsWith('/till/products/12')) return Response.json(rice)
    if (url.includes('/till/products?search=')) return Response.json({ items: [], total: 0 })
    return Response.json({ error: { code: 'NOT_FOUND', message: 'no' } }, { status: 404 })
  }))
})
afterEach(() => { cleanup(); vi.unstubAllGlobals() })

function scan(code: string) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  qc.setQueryData(configQuery.queryKey, cfg)
  render(<QueryClientProvider client={qc}><WriteOffTab /></QueryClientProvider>)
  const box = screen.getByLabelText('Find a product')
  fireEvent.change(box, { target: { value: code } })
  fireEvent.keyDown(box, { key: 'Enter' })
}

describe('Write-off reads a weight sticker (LBL-8)', () => {
  it('picks the item, the bag’s weight and its batch', async () => {
    scan('98000012000006001250')
    expect(await screen.findByRole('heading', { name: 'Red Rice' })).toBeTruthy()
    expect((screen.getByLabelText('Quantity') as HTMLInputElement).value).toBe('1.25')
    expect((await screen.findByRole('radio', { name: /Lot 6/ })).getAttribute('aria-checked')).toBe('true')
  })
  it('a batch with no stock left: oldest first', async () => {
    lots = [lot(5, '3'), lot(7, '5')]
    scan('98000012000006001250')
    expect((await screen.findByRole('radio', { name: /Oldest first/ })).getAttribute('aria-checked')).toBe('true')
    expect((screen.getByLabelText('Quantity') as HTMLInputElement).value).toBe('1.25')
  })
})
