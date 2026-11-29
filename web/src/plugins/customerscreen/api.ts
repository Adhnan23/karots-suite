import { queryOptions } from '@tanstack/react-query'
import { api } from '@/api/client'

const base = '/x/customerscreen'

/** How many screens follow this till (this device). */
export const linkedQuery = queryOptions({ queryKey: ['customerscreen', 'linked'], queryFn: () => api<{ screens: number }>(`${base}/linked`) })

export const pairScreen = (code: string) => api<{ screenId: number }>(`${base}/pair`, { json: { code } })
