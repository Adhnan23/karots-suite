import { CookingPot } from 'lucide-react'
import type { slots as Slots } from '../slots'
import { FoodPage } from './FoodPage'

/** Food's React half: the Apps tile and its admin pages. */
export default function food(s: typeof Slots) {
  s.apps.push({ key: 'food', label: 'Food', description: 'The kitchen review: put out against sold, real profit', icon: CookingPot, color: 'var(--brand)', to: '/admin/x/food' })
  s.adminPages.push({ key: 'food', Page: FoodPage })
}
