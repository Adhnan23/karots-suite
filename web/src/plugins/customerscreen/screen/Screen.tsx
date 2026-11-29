import { MonitorSmartphone } from 'lucide-react'
import { useEffect, useReducer, useState } from 'react'
import { applyPalette } from '@/theme/appearance'
import { screenVars } from './colours'
import { designFor } from './designs'
import { next, type Phase, type ScreenEvent } from './state'
import type { Look } from './types'
import { useFeed } from './useFeed'

type St = { phase: Phase; cashier: string }
type Act = ScreenEvent & { cashier?: string; paidSeconds?: number }

function reduce(s: St, a: Act): St {
  const phase = next(s.phase, a, a.paidSeconds ?? 6, a.type === 'tick' ? a.now : Date.now())
  const cashier = a.cashier ?? s.cashier
  return phase === s.phase && cashier === s.cashier ? s : { ...s, phase, cashier }
}

/** The page facing the customer (/x/customerscreen, and /second-screen on a till PC's second monitor): no one
 *  signs in on it; it shows its pairing code until a till links it, then that till's sales in the shop's design. */
export function Screen() {
  const [look, setLook] = useState<Look | null>(null)
  const [st, dispatch] = useReducer(reduce, { phase: { kind: 'idle' }, cashier: '' })
  const paidSeconds = look?.settings.paidSeconds ?? 6
  const feed = useFeed({
    look: setLook,
    live: (l) => dispatch({ type: 'view', view: l.view, cashier: l.cashier }),
    paid: (p) => dispatch({ type: 'paid', paid: p, paidSeconds }),
  })

  useEffect(() => { if (look?.shop.palette) applyPalette(look.shop.palette) }, [look?.shop.palette])
  useEffect(() => {
    if (st.phase.kind !== 'paid') return
    const t = setInterval(() => dispatch({ type: 'tick', now: Date.now() }), 250)
    return () => clearInterval(t)
  }, [st.phase.kind])
  useEffect(() => { // a tablet's screen stays on (best effort)
    const nav = navigator as Navigator & { wakeLock?: { request(t: 'screen'): Promise<unknown> } }
    void nav.wakeLock?.request('screen').catch(() => {})
  }, [])

  const D = designFor(look?.settings.design ?? 'split').Draw
  return (
    <main className="@container fixed inset-0 cursor-none select-none overflow-hidden bg-[var(--cs-bg)] text-[var(--cs-text)]" style={screenVars(look?.settings.colours ?? {})}>
      {feed.status === 'code' ? (
        <Pairing code={feed.code} shop={look?.shop.name ?? ''} />
      ) : look ? (
        <D look={look} phase={st.phase} cashier={st.cashier} />
      ) : feed.status === 'offline' ? (
        <div className="grid size-full place-items-center text-[2cqw] text-[var(--cs-muted)]">Looking for the shop’s computer…</div>
      ) : null}
    </main>
  )
}

function Pairing({ code, shop }: { code: string; shop: string }) {
  return (
    <div className="grid size-full place-items-center bg-[var(--cs-panel)] text-[var(--cs-panelText)]">
      <div className="cs-pop text-center">
        <MonitorSmartphone className="mx-auto size-[7cqw] opacity-80" aria-hidden />
        <div className="mt-[1.6cqw] text-[2cqw] opacity-80">{shop ? `${shop} · ` : ''}Customer screen</div>
        <div className="mt-[2cqw] font-mono text-[11cqw] font-black tracking-[0.18em] tabular-nums">{code}</div>
        <div className="mx-auto mt-[2cqw] max-w-[60cqw] text-[1.9cqw] opacity-80">
          On the till, tap <b>Customer screen</b> (beside Held and Deposit) and type this code. This screen will then show that till’s sales.
        </div>
      </div>
    </div>
  )
}
