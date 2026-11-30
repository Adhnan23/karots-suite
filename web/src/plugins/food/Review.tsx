import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { ChevronLeft, ChevronRight, Lock } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import { meQuery } from '@/api/session'
import { DataList } from '@/components/admin/DataList'
import { SURFACE } from '@/components/admin/PageHead'
import { Button } from '@/components/ui/button'
import { Kpi, KpiStrip } from '@/features/reports/kit/Kpi'
import { configQuery, errMsg } from '@/features/till/api'
import { money, num, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { figuresQuery, profitQuery, refreshFood, reviewsQuery, settingsQuery, type Kind, type Line } from './api'
import { Learning } from './Learning'
import { isOver, periodLabel, periodOf, step, today } from './period'
import { CHIP } from './ui'

/** The kitchen review (FOOD-2–5): a week or month's put out against what the
 * sales say it should have used, Finance's profit for it, per ingredient. */
export function Review() {
  const sym = useSuspenseQuery(configQuery).data.symbol
  const admin = useQuery(meQuery).data?.user.role === 'admin'
  const defKind = useQuery(settingsQuery).data?.reviewKind ?? 'week'
  const [kind, setKind] = useState<Kind | null>(null)
  const k = kind ?? defKind
  const [from, setFrom] = useState<string | null>(null)
  const p = from ? step(k, from, 0) : periodOf(k, today()) // opens on this week (so far); ‹ for weeks to close
  const closed = useQuery(reviewsQuery).data?.find((r) => r.kind === k && r.fromDay === p.from)
  const live = useQuery({ ...figuresQuery(p.from, p.to), enabled: !closed }).data
  const profit = useQuery({ ...profitQuery(p.from, p.to), enabled: !closed }).data
  const f = closed ?? live
  const over = isOver(p.to, today())

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <div role="group" aria-label="Review kind" className="flex gap-1.5">
          {(['week', 'month'] as const).map((x) => (
            <button key={x} type="button" aria-pressed={k === x} className={CHIP} onClick={() => { setKind(x); setFrom(null) }}>{x === 'week' ? 'Week' : 'Month'}</button>
          ))}
        </div>
        <div className="flex items-center gap-1">
          <Button variant="ghost" size="icon" aria-label="Before" onClick={() => setFrom(step(k, p.from, -1).from)}><ChevronLeft size={18} /></Button>
          <b className="min-w-[8.5rem] text-center font-display" aria-live="polite">{periodLabel(k, p.from, p.to)}</b>
          <Button variant="ghost" size="icon" aria-label="After" onClick={() => setFrom(step(k, p.from, 1).from)}><ChevronRight size={18} /></Button>
        </div>
        <span className="ml-auto flex items-center gap-2">
          {closed ? <span className="inline-flex items-center gap-1 text-[13px] font-semibold text-muted-foreground"><Lock size={14} /> Closed</span>
            : !over ? <span className="text-[13px] text-faint">Not over yet</span>
              : admin && <CloseButton kind={k} from={p.from} />}
        </span>
      </div>

      <KpiStrip label="The kitchen's figures" cols={4}>
        <Kpi label="Put out" v={f ? money(sym, f.putOut) : '…'} sub="sent to the kitchen, less written off" />
        <Kpi label="Should have used" v={f ? money(sym, f.should) : '…'} sub="what the sales' recipes cost" />
        <Kpi label="Used beyond the recipes" amount={f?.gap} tone="out" v={f ? money(sym, f.gap) : '…'} sub={f && num(f.gap) < 0 ? 'the kitchen used up what it held' : 'waste, staff food, small recipes'} />
        <Kpi label="Profit" amount={closed?.profit ?? profit} tone="sign" v={(closed?.profit ?? profit) !== undefined ? money(sym, closed?.profit ?? profit) : '…'} sub="Finance's net profit, the gap in it" />
      </KpiStrip>

      {closed && <LeaveOut id={closed.id} leftOut={closed.leftOut} note={closed.note} admin={admin} />}

      <DataList label="Ingredients" rows={f?.lines ?? []} rowKey={(l) => l.productId}
        empty={<p className="p-6 text-center text-faint">Nothing went to the kitchen and no dish with a recipe was sold.</p>}
        columns={[
          { key: 'name', header: 'Ingredient', cell: (l) => <b>{l.name}</b> },
          { key: 'out', header: 'Put out', num: true, cell: (l) => `${qtyText(l.putOutQty)} ${l.unit}` },
          { key: 'exp', header: 'Sales say', num: true, cell: (l) => `${qtyText(l.expectedQty)} ${l.unit}` },
          { key: 'ratio', header: 'Used', num: true, cell: (l) => <Ratio l={l} /> },
          { key: 'worth', header: 'Worth put out', num: true, wide: true, cell: (l) => money(sym, l.putOutWorth) },
        ]} />
      <p className="text-[12px] text-faint">Quantities use today's recipes. Price changes move money only, never these quantities.</p>

      <Learning admin={admin} />
    </div>
  )
}

/** "+12%" over the recipes, "−8%" under; "—" when one side is nothing. */
function Ratio({ l }: { l: Line }) {
  if (l.ratio === null) return <span className="text-faint">—</span>
  const pct = Math.round((num(l.ratio) - 1) * 100)
  return <span className={cn('font-semibold', pct > 0 && 'text-danger')}>{pct > 0 ? `+${pct}%` : pct < 0 ? `−${-pct}%` : 'as the recipes'}</span>
}

function CloseButton({ kind, from }: { kind: Kind; from: string }) {
  const qc = useQueryClient()
  const [busy, setBusy] = useState(false)
  async function close() {
    setBusy(true)
    try {
      await api('/x/food/reviews', { json: { kind, fromDay: from } })
      toast.success('Review closed: its figures are kept as they are')
      refreshFood(qc)
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }
  return <Button className="h-10 px-4 font-bold" disabled={busy} onClick={() => void close()}>Close review</Button>
}

function LeaveOut({ id, leftOut, note, admin }: { id: number; leftOut: boolean; note: string; admin: boolean }) {
  const qc = useQueryClient()
  const [text, setText] = useState(note)
  async function save(out: boolean) {
    try {
      await api(`/x/food/reviews/${id}/left-out`, { json: { leftOut: out, note: text } })
      refreshFood(qc)
    } catch (err) {
      toast.error(errMsg(err))
    }
  }
  if (!admin) return leftOut ? <p className="text-[13px] text-muted-foreground">Left out of learning: {note}</p> : null
  return (
    <div className={cn(SURFACE, 'flex flex-wrap items-center gap-2 px-4 py-3 text-[13px]')}>
      {leftOut ? (
        <>
          <span className="min-w-0 flex-1">Left out of learning: <b>{note}</b></span>
          <Button variant="outline" onClick={() => void save(false)}>Count it again</Button>
        </>
      ) : (
        <>
          <span className="text-muted-foreground">An odd period (a festival, a stock-up, a broken freezer)?</span>
          <input aria-label="Why leave it out" placeholder="Why" value={text} onChange={(e) => setText(e.target.value)}
            className="h-9 min-w-[140px] flex-1 rounded-[var(--radius-sm)] border border-input bg-background px-3" />
          <Button variant="outline" disabled={!text.trim()} onClick={() => void save(true)}>Leave out of learning</Button>
        </>
      )}
    </div>
  )
}
