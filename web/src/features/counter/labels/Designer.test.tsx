import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TillConfig } from '@/api/types.gen'
import { configQuery } from '@/features/till/api'
import { Designer } from './LabelsTab'

const cfg = { symbol: 'Rs.', labelPrintAs: 'classic', labelSize: '50x25', shop: { name: 'Karots Mart' } } as unknown as TillConfig

describe('price label preview', () => {
  afterEach(() => { cleanup(); vi.unstubAllGlobals() })
  it('a product with no barcode still previews its texts, with No barcode yet where the barcode goes', async () => {
    vi.stubGlobal('fetch', vi.fn(async (url: string) => url.includes('/labels/preview')
      ? Response.json({ widthDots: 400, heightDots: 200, widthMm: 50, heightMm: 25, texts: [{ x: 10, y: 10, glyphH: 20, charW: 12, value: 'Red Rice' }], barcode: { code: '', format: 'CODE128', x: 0, y: 0, height: 0, narrow: 2, readableH: 0 } })
      : Response.json([])))
    const qc = new QueryClient()
    qc.setQueryData(configQuery.queryKey, cfg)
    render(<QueryClientProvider client={qc}><Designer p={{ id: 9, name: 'Red Rice', barcode: '', sellingPrice: '220', stockQty: '5' }} sym="Rs." defSize="50x25" /></QueryClientProvider>)
    expect(screen.getByText('No barcode yet')).toBeTruthy()
    expect(await screen.findByLabelText('Label preview')).toBeTruthy() // the label itself, texts and all
  })
})
