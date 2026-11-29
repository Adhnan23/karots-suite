import { Field, INPUT, Toggle } from '@/components/admin/fields'
import type { Settings } from '../screen/types'

/** The lines the customer reads (CSC-7): an empty one isn't shown. */
export function TextsForm({ s, set }: { s: Settings; set: (p: Partial<Settings>) => void }) {
  const line = (k: 'idleBig' | 'idleSmall' | 'paidBig' | 'paidSmall', label: string, hint: string) => (
    <Field label={label} hint={hint}>
      <input className={INPUT} maxLength={200} value={s[k]} onChange={(e) => set({ [k]: e.target.value })} />
    </Field>
  )
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      {line('idleBig', 'Screen saver · big line', 'e.g. Welcome to Iman Pharmacy — empty shows the shop name')}
      {line('idleSmall', 'Screen saver · small line', 'e.g. Open 8 am – 9 pm · Free BP check Fridays')}
      {line('paidBig', 'After Pay · big line', 'e.g. Thank you!')}
      {line('paidSmall', 'After Pay · small line', 'e.g. Get well soon · Please check your change')}
      <Field label="Moving adverts (one per line)" hint="Run along the bottom in Clock & ticker" className="sm:col-span-2">
        <textarea className={`${INPUT} h-auto min-h-24 py-2`} rows={4} value={s.ticker.join('\n')}
          onChange={(e) => set({ ticker: e.target.value.split('\n') })} />
      </Field>
      <Field label="After Pay shows for (seconds)" hint="2 to 30">
        <input className={INPUT} type="number" inputMode="numeric" min={2} max={30} value={s.paidSeconds}
          onChange={(e) => set({ paidSeconds: Number(e.target.value) })} />
      </Field>
      <Toggle label="Adverts while selling" hint="A small advert space beside the cart" checked={s.adsWhileSelling}
        onChange={(adsWhileSelling) => set({ adsWhileSelling })} className="self-end" />
    </div>
  )
}
