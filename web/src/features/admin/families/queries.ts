import { queryOptions } from '@tanstack/react-query'
import { api } from '@/api/client'
import type { FamilyDetail, FamilySummary } from '@/api/types.gen'

export const familiesQuery = queryOptions({ queryKey: ['admin', 'families'], queryFn: () => api<FamilySummary[]>('/admin/families') })
export const familyQuery = (id: number) => queryOptions({ queryKey: ['admin', 'family', id], queryFn: () => api<FamilyDetail>(`/admin/families/${id}`) })
