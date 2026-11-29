import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TillConfig } from '@/api/types.gen'
import { configQuery } from '@/features/till/api'
import { Designer } from './LabelsTab'

const cfg = { symbol: 'Rs.', labelPrintAs: 'classic', labelSize: '50x25', shop: { name: 'Karots Mart' } } as unknown as TillConfig

describe('price label preview', () => {
  afterEach(() => { cleanup(); vi.unstubAllGlobals() })
  it('a product with no barcode says so where the barcode goes, not a blank label', () => {
    vi.stubGlobal('fetch', vi.fn(async () => Response.json([])))
    const qc = new QueryClient()
    qc.setQueryData(configQuery.queryKey, cfg)
    render(<QueryClientProvider client={qc}><Designer p={{ id: 9, name: 'Red Rice', barcode: '', sellingPrice: '220', stockQty: '5' }} sym="Rs." defSize="50x25" /></QueryClientProvider>)
    expect(screen.getByText('No barcode yet')).toBeTruthy()
  })
})
