import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Scale, Search } from 'lucide-react'
import { Suspense, useState } from 'react'
import { api, ApiError } from '@/api/client'
import type { Me, TillProduct } from '@/api/types.gen'
import { NO_PC, type Printed, WeightDesigner } from '@/features/counter/labels/WeightDesigner'
import { configQuery, searchQuery } from '@/features/till/api'
import { sellableByWeight } from '@/features/till/cart/lines'
import { FIELD } from '@/features/till/ui'
import { cn } from '@/lib/utils'
import { ModeToggle } from '@/theme/ModeToggle'
import { WeighSignIn } from './WeighSignIn'

const CARD = 'rounded-[var(--radius)] border border-border bg-card shadow-[var(--shadow)]'
const meKey = ['weigh', 'me']

/** Weigh & print (/weigh): the weighing bench's phone or tablet. Pick the item,
 * pick its batch once, type each bag's weight, print. Its own sign-in (LBL-5). */
export function WeighPage() {
  const qc = useQueryClient()
  const me = useQuery({ queryKey: meKey, queryFn: () => api<Me>('/me'), retry: false })
  const [again, setAgain] = useState(false) // "Not you?": sign in as someone else
  const fresh = () => { setAgain(false); void qc.invalidateQueries({ queryKey: meKey }); void qc.invalidateQueries({ queryKey: ['till'] }) }
  return (
    <main className="min-h-screen bg-background text-foreground">
      <div className="absolute top-4 right-4"><ModeToggle /></div>
      {me.isPending ? null : me.isError || again ? <WeighSignIn onDone={fresh} /> : me.data.mustChangePin ? (
        <p className="mx-auto max-w-[440px] p-8 pt-16 text-center font-semibold">Choose your new PIN at the PC first, then come back here.</p>
      ) : (
        <Suspense fallback={null}>
          <Bench name={me.data.user.name} onEnded={() => void me.refetch()} onSwitch={() => setAgain(true)} />
        </Suspense>
      )}
    </main>
  )
}

function Bench({ name, onEnded, onSwitch }: { name: string; onEnded: () => void; onSwitch: () => void }) {
  const cfg = useQuery(configQuery).data
  const [q, setQ] = useState('')
  const [p, setP] = useState<TillProduct | null>(null)
  const [rows, setRows] = useState<Printed[]>([])
  const [msg, setMsg] = useState('')
  const found = (useQuery(searchQuery(q)).data?.items ?? []).filter(sellableByWeight)
  const fail = (err: unknown) => {
    if (err instanceof ApiError && (err.code === 'UNAUTHORIZED' || err.code === 'SESSION_LOCKED')) return onEnded()
    setMsg(err instanceof ApiError ? err.message : NO_PC)
  }
  const pick = (x: TillProduct) => { setP(x); setQ(''); setMsg('') }
  async function scan() {
    const code = q.trim()
    if (!/^\d+$/.test(code)) return
    try {
      const x = await api<TillProduct>(`/till/products/barcode/${encodeURIComponent(code)}`)
      if (sellableByWeight(x)) pick(x)
      else setMsg(`${x.name} isn't sold by weight`)
    } catch (err) {
      fail(err)
    }
  }
  if (!cfg) return null
  return (
    <div className="mx-auto flex w-full max-w-xl flex-col gap-4 p-4 pt-5">
      <header className="flex items-center gap-3 pr-12">
        <Scale size={26} className="flex-none text-brand" />
        <div className="min-w-0">
          <h1 className="font-display text-xl font-bold leading-tight">Weigh &amp; print</h1>
          <p className="truncate text-[13px] text-muted-foreground">
            {cfg.shop.name} · {name} · <button type="button" onClick={onSwitch} className="underline">Not you?</button>
          </p>
        </div>
      </header>

      <form onSubmit={(e) => { e.preventDefault(); void scan() }} className={cn(FIELD, 'flex h-14 items-center gap-2')}>
        <Search size={18} className="flex-none text-muted-foreground" />
        <input aria-label="Find an item" value={q} onChange={(e) => setQ(e.target.value)} autoComplete="off" placeholder="Name, or scan its barcode"
          className="min-w-0 flex-1 bg-transparent text-base outline-none" />
      </form>
      {msg && <p role="alert" className="text-sm font-semibold text-destructive">{msg}</p>}
      {q.trim() && (
        <div className={cn(CARD, 'flex flex-col overflow-hidden')}>
          {found.length === 0 && <p className="p-4 text-sm text-muted-foreground">Nothing sold by weight matches.</p>}
          {found.slice(0, 8).map((x) => (
            <button key={x.id} type="button" onClick={() => pick(x)} className="flex items-center justify-between gap-3 border-b border-border px-4 py-3 text-left last:border-b-0 hover:bg-muted">
              <span className="min-w-0 truncate font-semibold">{x.name}</span>
              <span className="flex-none text-[13px] text-muted-foreground tabular-nums">{x.stockQty} {x.unitAbbr}</span>
            </button>
          ))}
        </div>
      )}

      {p && (
        <section className={cn(CARD, 'flex flex-col gap-4 p-5')}>
          <div className="flex items-start justify-between gap-3">
            <h2 className="min-w-0 font-display text-xl font-bold">{p.name}</h2>
            <button type="button" onClick={() => setP(null)} className="flex-none text-[13px] font-semibold text-muted-foreground underline">Change item</button>
          </div>
          <WeightDesigner key={p.id} p={p} sym={cfg.symbol} defSize={cfg.labelSize} onFail={fail}
            onPrinted={(r) => { setMsg(''); setRows((x) => [r, ...x].slice(0, 10)) }} />
        </section>
      )}

      {rows.length > 0 && (
        <section className="flex flex-col gap-2">
          <h2 className="text-xs font-bold text-muted-foreground">Printed just now</h2>
          <ul aria-label="Printed just now" className={cn(CARD, 'flex flex-col overflow-hidden')}>
            {rows.map((r, i) => (
              <li key={i} className="flex items-center justify-between gap-3 border-b border-border px-4 py-2.5 text-sm last:border-b-0">
                <span className="min-w-0 truncate">{r.name}</span>
                <span className="flex-none font-semibold tabular-nums">{r.weight}</span>
                <span className="flex-none text-muted-foreground tabular-nums">{r.at.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  )
}
