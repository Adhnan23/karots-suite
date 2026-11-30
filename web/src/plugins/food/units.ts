import { num } from '@/lib/money'

/** The unit a cook types an amount in (FOOD-12): grams for a kg ingredient, ml for a
 * litre one, its own unit otherwise. factor = kitchen units per stored unit. */
export function kitchenUnit(unit: string): { label: string; factor: number } {
  const u = unit.trim().toLowerCase()
  if (u === 'kg') return { label: 'g', factor: 1000 }
  if (u === 'ltr' || u === 'l' || u === 'litre') return { label: 'ml', factor: 1000 }
  return { label: unit, factor: 1 }
}

/** A stored amount (0.08 kg) as the cook says it ("80"). */
export const toKitchen = (amount: string, unit: string) => trim(num(amount) * kitchenUnit(unit).factor, 3)

/** What the cook typed (80 g) as stored ("0.08"), to the 6 places core keeps. */
export const toStored = (typed: string, unit: string) => trim(num(typed) / kitchenUnit(unit).factor, 6)

const trim = (n: number, places: number) => String(Number(n.toFixed(places)))
