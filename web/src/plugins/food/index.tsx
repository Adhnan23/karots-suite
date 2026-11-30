import { CookingPot } from 'lucide-react'
import type { slots as Slots } from '../slots'
import { FoodPage } from './FoodPage'
import { MarketBuy } from './MarketBuy'
import { ToKitchen } from './ToKitchen'

/** Food's React half: the Apps tile, its admin pages and the till's kitchen tabs. */
export default function food(s: typeof Slots) {
  s.apps.push({ key: 'food', label: 'Food', description: 'The kitchen review: put out against sold, real profit', icon: CookingPot, color: 'var(--brand)', to: '/admin/x/food' })
  s.adminPages.push({ key: 'food', Page: FoodPage })
  s.tillTabs.push({ key: 'food-kitchen', label: 'To the kitchen', Page: ToKitchen }, { key: 'food-market', label: 'Kitchen buy', Page: MarketBuy })
}
