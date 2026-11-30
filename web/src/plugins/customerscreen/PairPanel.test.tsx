import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { PairPanel } from './PairPanel'

function mount(onLinked = vi.fn(), onClose = vi.fn()) {
  render(<QueryClientProvider client={new QueryClient()}><PairPanel onClose={onClose} onLinked={onLinked} /></QueryClientProvider>)
  return { onLinked, onClose }
}

describe('Customer screen on the till (CSC-1)', () => {
  afterEach(() => { cleanup(); vi.unstubAllGlobals() })

  it('links the screen whose code is typed and says so', async () => {
    const calls: [string, string | undefined][] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      calls.push([url, init?.body as string | undefined])
      if (url.endsWith('/linked')) return new Response(JSON.stringify({ screens: calls.some(([u]) => u.endsWith('/pair')) ? 1 : 0 }))
      return new Response(JSON.stringify({ screenId: 4 }))
    }))
    const { onLinked } = mount()
    expect(await screen.findByText('No screen follows this till yet')).toBeTruthy()
    fireEvent.change(screen.getByLabelText('Code on the screen'), { target: { value: '12a3 456' } })
    expect((screen.getByLabelText('Code on the screen') as HTMLInputElement).value).toBe('123456')
    fireEvent.click(screen.getByRole('button', { name: 'Link' }))
    expect(await screen.findByText('Linked — the screen now follows this till')).toBeTruthy()
    expect(calls.find(([u]) => u.endsWith('/pair'))?.[1]).toBe(JSON.stringify({ code: '123456' }))
    expect(onLinked).toHaveBeenCalled()
    expect(await screen.findByText('1 screen follows this till')).toBeTruthy()
  })

  it('shows where the screen lives, so nobody has to know the address', () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ screens: 0 }))))
    const open = vi.fn()
    vi.stubGlobal('open', open)
    mount()
    expect((screen.getByLabelText('Screen address') as HTMLInputElement).value).toBe(`${location.host}/second-screen`)
    fireEvent.click(screen.getByRole('button', { name: 'Open' }))
    expect(open).toHaveBeenCalledWith(`${location.origin}/second-screen`, 'ks-customer-screen', 'popup')
  })

  it('a wrong code says why and links nothing', async () => {
    vi.stubGlobal('fetch', vi.fn(async (url: string) => url.endsWith('/linked')
      ? new Response(JSON.stringify({ screens: 0 }))
      : new Response(JSON.stringify({ error: { code: 'VALIDATION', message: 'that code isn’t right' } }), { status: 422 })))
    const { onLinked } = mount()
    fireEvent.change(screen.getByLabelText('Code on the screen'), { target: { value: '000000' } })
    fireEvent.click(screen.getByRole('button', { name: 'Link' }))
    expect(await screen.findByText('that code isn’t right')).toBeTruthy()
    expect(onLinked).not.toHaveBeenCalled()
  })

  it('Link waits for all six digits', () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({ screens: 0 }))))
    mount()
    fireEvent.change(screen.getByLabelText('Code on the screen'), { target: { value: '123' } })
    expect((screen.getByRole('button', { name: 'Link' }) as HTMLButtonElement).disabled).toBe(true)
  })
})
