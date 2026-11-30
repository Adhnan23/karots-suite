import { Toggle } from '@/components/admin/fields'
import type { Look, Settings } from '../screen/types'

/** Which plugins' offers the screen shows (CSC-15): every source in the build, each on until switched off. */
export function OffersForm({ look, s, set }: { look: Look; s: Settings; set: (p: Partial<Settings>) => void }) {
  const count = (key: string) => look.offers.filter((o) => o.key.startsWith(`${key}-`)).length
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      {look.offerSources.map((src) => {
        const on = !s.offersOff.includes(src.key)
        const n = count(src.key)
        return (
          <Toggle key={src.key} label={src.name} checked={on}
            hint={on ? (n ? `${n} running now` : 'None running now') : 'Not shown'}
            onChange={(v) => set({ offersOff: v ? s.offersOff.filter((k) => k !== src.key) : [...s.offersOff, src.key] })} />
        )
      })}
    </div>
  )
}
