import { queryOptions, type QueryClient } from '@tanstack/react-query'
import { api } from '@/api/client'

// Mirrors plugins/food/{api,kitchen,settings}.go by hand. Money and quantities are decimal strings.

export type KitchenItem = { id: number; name: string; unit: string; stock: string; frozen: boolean; sold: boolean }
export type Kitchen = { ingredients: KitchenItem[]; noRecipe: KitchenItem[]; marketSupplierId: number; detailed: boolean; lastCount: string }

export type Line = {
  productId: number; name: string; unit: string
  putOutQty: string; putOutWorth: string; expectedQty: string; ratio: string | null
}
export type Figures = { putOut: string; should: string; gap: string; lines: Line[] }
/** A period's Food page (FOOD-14–16); null = not known (no count, nothing sold). */
export type Week = Figures & {
  trusted: boolean; foodSales: string; noRecipe: { name: string; plates: string }[]
  leftBefore: string | null; leftAfter: string | null; used: string; counted: boolean
  foodCost: string | null; usual: string | null // usual = the 28 days before: a guide only
}
export type CountItem = { id: number; name: string; unit: string; cost: string; spent: string; qty: string }
export type Review = Figures & {
  id: number; kind: Kind; fromDay: string; toDay: string; profit: string
  leftOut: boolean; note: string; closedAt: string
}
export type Suggestion = {
  componentId: number; name: string; unit: string; ratio: string; ratios: string[]
  recipes: { productId: number; name: string; yield: boolean; before: string; after: string }[]
}
export type Creep = { recipeId: number; componentId: number; recipe: string; component: string; first: string; now: string }
export type Learning = { suggestions: Suggestion[]; creep: Creep[] }
export type Settings = { toleranceRatio: string; reviewKind: Kind; marketSupplierId: number; detailed: boolean }
export type Kind = 'week' | 'month'

export const kitchenQuery = queryOptions({ queryKey: ['till', 'food', 'kitchen'], queryFn: () => api<Kitchen>('/x/food/kitchen') })
export const settingsQuery = queryOptions({ queryKey: ['admin', 'food', 'settings'], queryFn: () => api<Settings>('/x/food/settings') })
export const reviewsQuery = queryOptions({ queryKey: ['admin', 'food', 'reviews'], queryFn: () => api<Review[]>('/x/food/reviews') })
export const learningQuery = queryOptions({ queryKey: ['admin', 'food', 'learning'], queryFn: () => api<Learning>('/x/food/suggestions') })
export const figuresQuery = (from: string, to: string) =>
  queryOptions({ queryKey: ['admin', 'food', 'figures', from, to], queryFn: () => api<Week>(`/x/food/figures?from=${from}&to=${to}`) })
export const countQuery = (day: string) =>
  queryOptions({ queryKey: ['admin', 'food', 'count', day], queryFn: () => api<CountItem[]>(`/x/food/counts?day=${day}`) })
/** Finance's net profit for the same days: the food view's profit (FOOD-4). */
export const profitQuery = (from: string, to: string) =>
  queryOptions({
    queryKey: ['admin', 'food', 'profit', from, to],
    queryFn: async () => (await api<{ netProfit: string }>(`/admin/finance?from=${from}&to=${to}`)).netProfit,
  })

export const refreshFood = (qc: QueryClient) => {
  void qc.invalidateQueries({ queryKey: ['admin', 'food'] })
  void qc.invalidateQueries({ queryKey: ['till'] })
}

export type DishLine = { productId: number; name: string; unit: string; amount: string; yield: boolean; cost: string }
export type Dish = { id: number; name: string; price: string; categoryId: number; category: string; cost: string; editable: boolean; lines: DishLine[] }
export type Ingredient = { id: number; name: string; unit: string; cost: string; ingredient: boolean }
export type Menu = { dishes: Dish[]; ingredients: Ingredient[] }
export type Swap = { id: number; from: number; to: number; fromName: string; toName: string; factor: string; dishes: number }

export const menuQuery = queryOptions({ queryKey: ['admin', 'food', 'menu'], queryFn: () => api<Menu>('/x/food/menu') })
export const swapsQuery = queryOptions({ queryKey: ['admin', 'food', 'swaps'], queryFn: () => api<Swap[]>('/x/food/menu/swaps') })
