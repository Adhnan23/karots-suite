import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Lot, TillConfig, TillProduct } from '@/api/types.gen'
import { configQuery } from '@/features/till/api'
import { WeightDesigner } from './WeightDesigner'

const printLabel = vi.fn(async (_o: unknown) => {})
vi.mock('@/features/print/labels/print', () => ({ printLabel: (o: unknown) => printLabel(o) }))
vi.mock('sonner', () => ({ toast: Object.assign(vi.fn(), { error: vi.fn(), success: vi.fn() }) }))

const cfg = { symbol: 'Rs.', labelPrintAs: 'classic', labelSize: '50x25', labelStyles: {}, labelFirstLines: 1, labelSecondLines: 1, labelFirstSize: '2', labelSecondSize: '3', shop: { name: 'Karots Mart', address: '', phone: '', footer: '' } } as unknown as TillConfig
const rice: TillProduct = {
  id: 12, name: 'Red Rice', nameLocal: '', barcode: '', sellingPrice: '200.00', wholesalePrice: '0', taxRate: '0', stockQty: '10',
  unitAbbr: 'kg', unitAllowDecimal: true, isService: false, stockFrozen: false, trackSerial: false, warrantyMonths: 0, lowStock: false,
  emoji: '', badges: [], packs: [],
}
const lot = (batchId: number, price: string): Lot => ({ batchId, batchNo: '', expiryDate: '', qtyRemaining: '5', price, receivedAt: '2026-09-01', recalled: false })

type Body = { code: string; format: string; top: string; bottom: string; topKey: string; bottomKey: string; count: number }
const sent = (i = 0) => printLabel.mock.calls[i][0] as { kind: string; count: number; classic: { path: string; body: Body } }

function show(lots: Lot[], onPrinted = vi.fn()) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  qc.setQueryData(configQuery.queryKey, cfg)
  qc.setQueryData(['till', 'lots', 12], lots)
  qc.setQueryData(['till', 'label-fields', 12], [])
  render(<QueryClientProvider client={qc}><WeightDesigner p={rice} sym="Rs." defSize="50x25" onPrinted={onPrinted} /></QueryClientProvider>)
  return onPrinted
}
const weigh = (v: string) => fireEvent.change(screen.getByLabelText('Weight (kg)'), { target: { value: v } })
const print = () => fireEvent.click(screen.getByRole('button', { name: /print/i }))

describe('WeightDesigner (LBL-2, LBL-6, SALE-54)', () => {
  beforeEach(() => {
    localStorage.clear(); printLabel.mockClear()
    vi.stubGlobal('fetch', vi.fn(async () => new Response(null, { status: 404 })))
  })
  afterEach(() => { cleanup(); vi.unstubAllGlobals() })

  it('two batches: asks which, the first by default; prints its code, weight and other text', async () => {
    const onPrinted = show([lot(5, '220.00'), lot(6, '200.00')])
    expect((screen.getByLabelText('Batch') as HTMLSelectElement).value).toBe('5')
    weigh('1.25')
    print()
    await waitFor(() => expect(printLabel).toHaveBeenCalledTimes(1))
    const o = sent()
    expect(o.kind).toBe('weight')
    expect(o.classic.path).toBe('/till/labels')
    expect(o.classic.body).toMatchObject({ code: '98000012000005001250', format: 'CODE128', top: 'Red Rice', bottom: '1.250 kg', bottomKey: 'weight', count: 1 })
    expect(onPrinted).toHaveBeenCalledWith(expect.objectContaining({ name: 'Red Rice', weight: '1.250 kg' }))
  })
  it('after Print the weight box is empty and focused, and the batch stays', async () => {
    show([lot(5, '220.00'), lot(6, '200.00')])
    fireEvent.change(screen.getByLabelText('Batch'), { target: { value: '6' } })
    weigh('2'); print()
    await waitFor(() => expect(printLabel).toHaveBeenCalledTimes(1))
    const box = screen.getByLabelText('Weight (kg)') as HTMLInputElement
    await waitFor(() => expect(box.value).toBe(''))
    expect(document.activeElement).toBe(box)
    weigh('0.5'); print()
    await waitFor(() => expect(printLabel).toHaveBeenCalledTimes(2))
    expect(sent(1).classic.body.code).toBe('98000012000006000500')
  })
  it('one batch: no question, its id in the code', async () => {
    show([lot(7, '200.00')])
    expect(screen.queryByLabelText('Batch')).toBeNull()
    weigh('1'); print()
    await waitFor(() => expect(sent().classic.body.code).toBe('98000012000007001000'))
  })
  it('no batch in stock: batch 000000', async () => {
    show([])
    weigh('1'); print()
    await waitFor(() => expect(sent().classic.body.code).toBe('98000012000000001000'))
  })
  it('Print is off for no weight, 0, or over 999.999', () => {
    show([])
    const btn = () => screen.getByRole('button', { name: /print/i }) as HTMLButtonElement
    expect(btn().disabled).toBe(true)
    weigh('0'); expect(btn().disabled).toBe(true)
    weigh('1000'); expect(btn().disabled).toBe(true)
    weigh('999.999'); expect(btn().disabled).toBe(false)
  })
  it('a weight above the batch left warns, and still prints (LBL-7)', async () => {
    show([lot(5, '220.00')]) // 5 left
    weigh('5'); expect(screen.queryByRole('status')).toBeNull()
    weigh('6')
    expect(screen.getByRole('status').textContent).toBe('More than this batch has left (5 kg). It still prints; the till sells the bag whole.')
    print()
    await waitFor(() => expect(printLabel).toHaveBeenCalledTimes(1))
  })
  it('no batch: a weight above the stock warns (LBL-7)', () => {
    show([])
    weigh('11')
    expect(screen.getByRole('status').textContent).toBe('More than the stock shows (10 kg). It still prints; the till sells the bag whole.')
  })
  it('an expired batch is marked and never the default; the next good one is (LBL-3)', () => {
    show([{ ...lot(5, '220.00'), expiryDate: '2020-01-01' }, lot(6, '240.00')])
    const pick = screen.getByLabelText('Batch') as HTMLSelectElement
    expect(pick.value).toBe('6')
    expect(pick.options[0].textContent).toMatch(/expired/)
  })
  it('never offers the price as the other text (LBL-2)', () => {
    show([])
    const opts = Array.from((screen.getByLabelText('Other text') as HTMLSelectElement).options).map((o) => o.value)
    expect(opts).not.toContain('price')
    expect(opts).toEqual(expect.arrayContaining(['name', 'shop', 'packed', 'expiry', 'none']))
  })
  it('the weight on top sticks for the next time', async () => {
    show([])
    fireEvent.change(screen.getByLabelText('Weight goes'), { target: { value: 'top' } })
    expect(localStorage.getItem('label.slot.weight')).toBe('top')
    weigh('1'); print()
    await waitFor(() => expect(sent().classic.body).toMatchObject({ top: '1.000 kg', topKey: 'weight', bottom: 'Red Rice' }))
  })
})
