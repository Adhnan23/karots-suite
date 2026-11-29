import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TillConfig, TillProduct } from '@/api/types.gen'
import { WeighPage } from './WeighPage'

const printLabel = vi.fn(async (_o: unknown): Promise<void> => {})
vi.mock('@/features/print/labels/print', () => ({ printLabel: (o: unknown) => printLabel(o) }))
vi.mock('sonner', () => ({ toast: Object.assign(vi.fn(), { error: vi.fn(), success: vi.fn() }) }))

const cfg = { symbol: 'Rs.', labelPrintAs: 'classic', labelSize: '50x25', labelStyles: {}, labelFirstLines: 1, labelSecondLines: 1, labelFirstSize: '2', labelSecondSize: '3', shop: { name: 'Karots Mart', address: '', phone: '', footer: '' } } as unknown as TillConfig
const rice: TillProduct = {
  id: 12, name: 'Red Rice', nameLocal: '', barcode: '4790000000999', sellingPrice: '200.00', wholesalePrice: '0', taxRate: '0', stockQty: '10',
  unitAbbr: 'kg', unitAllowDecimal: true, isService: false, stockFrozen: false, trackSerial: false, warrantyMonths: 0, lowStock: false,
  emoji: '', badges: [], packs: [],
}
const err = (status: number, code: string) => Response.json({ error: { code, message: code } }, { status })
let signedIn: boolean
let pinReset = false
let posts: { url: string; body: unknown }[]

beforeEach(() => {
  signedIn = false; pinReset = false; posts = []; printLabel.mockReset()
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    if (init?.method === 'POST') posts.push({ url, body: JSON.parse(String(init.body ?? 'null')) })
    if (url.endsWith('/auth/login')) { signedIn = true; return Response.json({ user: { id: 1, name: 'Nimal', role: 'cashier' } }) }
    if (!signedIn) return err(401, 'UNAUTHORIZED')
    if (url.endsWith('/me')) return Response.json({ user: { id: 1, name: 'Nimal', role: 'cashier' }, shopName: 'Karots Mart', mustChangePin: pinReset })
    if (pinReset) return err(403, 'PIN_CHANGE_REQUIRED')
    if (url.endsWith('/till/config')) return Response.json(cfg)
    if (url.includes('/till/products/barcode/4790000000999')) return Response.json(rice)
    if (url.includes('/till/products?search=')) return Response.json({ items: [rice, { ...rice, id: 13, name: 'Red Soap', unitAllowDecimal: false }], total: 2 })
    if (url.endsWith('/lots')) return Response.json([])
    if (url.endsWith('/label-fields')) return Response.json([])
    return err(404, 'NOT_FOUND')
  }))
})
afterEach(() => { cleanup(); vi.unstubAllGlobals() })

function show() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(<QueryClientProvider client={qc}><WeighPage /></QueryClientProvider>)
}
async function signIn() {
  fireEvent.change(await screen.findByLabelText('Phone'), { target: { value: '0771234567' } })
  fireEvent.change(screen.getByLabelText('PIN'), { target: { value: '1234' } })
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
  return screen.findByLabelText('Find an item')
}
const weighAndPrint = async (w: string) => {
  fireEvent.change(await screen.findByLabelText('Weight (kg)'), { target: { value: w } })
  fireEvent.click(screen.getByRole('button', { name: /^Print/ }))
}

describe('Weigh & print (LBL-5)', () => {
  it('signs in on its own: no browser memory, app weigh', async () => {
    show()
    const pin = await screen.findByLabelText('PIN')
    expect(pin.getAttribute('type')).toBe('text')
    expect(pin.closest('form')?.getAttribute('autocomplete')).toBe('off')
    await signIn()
    expect(posts.find((p) => p.url.endsWith('/auth/login'))?.body).toMatchObject({ phone: '0771234567', pin: '1234', app: 'weigh' })
  })
  it('a scanned barcode picks the item; only items sold by weight are listed by name', async () => {
    signedIn = true
    show()
    const find = await screen.findByLabelText('Find an item')
    fireEvent.change(find, { target: { value: 'red' } })
    expect(await screen.findByRole('button', { name: /Red Rice/ })).toBeTruthy()
    expect(screen.queryByRole('button', { name: /Red Soap/ })).toBeNull()
    fireEvent.change(find, { target: { value: '4790000000999' } })
    fireEvent.submit(find.closest('form')!)
    expect(await screen.findByLabelText('Weight (kg)')).toBeTruthy()
  })
  it('a print lands in Printed just now, newest first', async () => {
    signedIn = true
    show()
    fireEvent.change(await screen.findByLabelText('Find an item'), { target: { value: 'red' } })
    fireEvent.click(await screen.findByRole('button', { name: /Red Rice/ }))
    await weighAndPrint('1.25')
    await waitFor(() => expect(printLabel).toHaveBeenCalledTimes(1))
    await weighAndPrint('0.5')
    await waitFor(() => expect(printLabel).toHaveBeenCalledTimes(2))
    const rows = (await screen.findByRole('list', { name: 'Printed just now' })).querySelectorAll('li')
    expect(Array.from(rows).map((r) => r.textContent)).toEqual([expect.stringContaining('0.500 kg'), expect.stringContaining('1.250 kg')])
  })
  it('a session that ended shows the sign-in again, never another page', async () => {
    const assign = vi.fn()
    vi.stubGlobal('location', { ...window.location, assign, pathname: '/weigh' })
    signedIn = true
    show()
    fireEvent.change(await screen.findByLabelText('Find an item'), { target: { value: 'red' } })
    fireEvent.click(await screen.findByRole('button', { name: /Red Rice/ }))
    signedIn = false
    printLabel.mockRejectedValueOnce(Object.assign(new (await import('@/api/client')).ApiError(401, 'UNAUTHORIZED', 'x', '/till/labels')))
    await weighAndPrint('1')
    expect(await screen.findByLabelText('PIN')).toBeTruthy()
    expect(assign).not.toHaveBeenCalled()
  })
  it('the PC unreachable: says nothing was printed', async () => {
    signedIn = true
    show()
    fireEvent.change(await screen.findByLabelText('Find an item'), { target: { value: 'red' } })
    fireEvent.click(await screen.findByRole('button', { name: /Red Rice/ }))
    printLabel.mockRejectedValueOnce(new TypeError('Failed to fetch'))
    await weighAndPrint('1')
    expect(await screen.findByText("The PC can't be reached — nothing was printed")).toBeTruthy()
  })
  it('a person whose PIN was reset is told to change it at the PC, not shown a blank page', async () => {
    signedIn = true; pinReset = true
    show()
    expect(await screen.findByText('Choose your new PIN at the PC first, then come back here.')).toBeTruthy()
  })
})
