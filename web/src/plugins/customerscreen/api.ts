import { queryOptions } from '@tanstack/react-query'
import type { Look, Media, Settings } from './screen/types'
import { api, apiUpload } from '@/api/client'
const base = '/x/customerscreen'

/** How many screens follow this till (this device). */
export const linkedQuery = queryOptions({ queryKey: ['customerscreen', 'linked'], queryFn: () => api<{ screens: number }>(`${base}/linked`) })

export const pairScreen = (code: string) => api<{ screenId: number }>(`${base}/pair`, { json: { code } })


export type Screen = { id: number; name: string; device: string; linkedAt: string | null; lastSeen: string | null }

export const lookQuery = queryOptions({ queryKey: ['customerscreen', 'look'], queryFn: () => api<Look>(`${base}/look`) })
export const screensQuery = queryOptions({ queryKey: ['customerscreen', 'screens'], queryFn: () => api<Screen[]>(`${base}/screens`) })

export const saveSettings = (s: Settings) => api<Settings>(`${base}/settings`, { method: 'PUT', json: s })
export const saveDesign = (design: string) => api<Settings>(`${base}/design`, { method: 'PUT', json: { design } })
export const uploadMedia = (f: File) => apiUpload<Media>(`${base}/media`, 'file', f)
export const reorderMedia = (ids: number[]) => api<Media[]>(`${base}/media/order`, { method: 'PUT', json: { ids } })
export const mediaSeconds = (id: number, seconds: number) => api(`${base}/media/${id}`, { method: 'PUT', json: { seconds } })
export const deleteMedia = (id: number) => api(`${base}/media/${id}`, { method: 'DELETE' })
export const unlinkScreen = (id: number) => api(`${base}/screens/${id}`, { method: 'DELETE' })
