import { useQueries, useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { ChevronLeft, ChevronRight, ClipboardList, Lock } from 'lucide-react'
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
import { figuresQuery, kitchenQuery, profitQuery, refreshFood, reviewsQuery, settingsQuery, type Kind, type Line, type Review as Closed, type Week } from './api'
import { CountSheet } from './CountSheet'
import { Learning } from './Learning'
import { isOver, periodLabel, periodOf, step, today } from './period'
import { CHIP } from './ui'

/** Food's page for a week or month (FOOD-14, FOOD-15): what was spent on the kitchen,
 * the dishes' sales, food cost % and profit — and, with Detailed kitchen on, the
 * recipe check (FOOD-2–5, FOOD-16). */
export function Review() {
  const sym = useSuspenseQuery(configQuery).data.symbol
  const admin = useQuery(meQuery).data?.user.role === 'admin'
  const settings = useQuery(settingsQuery).data
  const detailed = !!settings?.detailed
  const [kind, setKind] = useState<Kind | null>(null)
  const k = kind ?? settings?.reviewKind ?? 'week'
  const [from, setFrom] = useState<string | null>(null)
  const [counting, setCounting] = useState(false)
  const p = from ? step(k, from, 0) : periodOf(k, today()) // opens on this week (so far)
  const w = useQuery(figuresQuery(p.from, p.to)).data
  const profit = useQuery(profitQuery(p.from, p.to)).data
  const closed = useQuery({ ...reviewsQuery, enabled: detailed }).data?.find((r) => r.kind === k && r.fromDay === p.from)
  const over = isOver(p.to, today())
  const ahead = !!w && !w.counted && w.usual !== null && w.foodCost !== null && num(w.foodCost) > num(w.usual) + 10

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <div role="group" aria-label="Week or month" className="flex gap-1.5">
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
          {!over && <span className="text-[13px] text-faint">So far</span>}
          <Button variant="outline" className="h-10 gap-1.5 px-4" onClick={() => setCounting(true)}><ClipboardList size={16} /> Count what's left</Button>
        </span>
      </div>

      <KpiStrip label="The kitchen this period" cols={4}>
        <Kpi label={w?.counted ? 'Food used' : 'Spent on the kitchen'} v={w ? money(sym, w.used) : '…'}
          sub={w?.counted ? `bought, less what the counts found left (${money(sym, w.leftBefore ?? 0)} → ${money(sym, w.leftAfter ?? 0)})` : 'bought for and sent to the kitchen'} />
        <Kpi label="Food sales" v={w ? money(sym, w.foodSales) : '…'} sub="the dishes, after discounts and returns" />
        <Kpi label="Food cost" v={w ? (w.foodCost !== null ? `${w.foodCost}%` : '—') : '…'} sub={w?.foodCost !== null ? 'of food sales: most kitchens sit near 30–35%' : 'nothing sold yet'} />
        <Kpi label="Profit" amount={profit} tone="sign" v={profit !== undefined ? money(sym, profit) : '…'} sub="Finance's net profit" />
      </KpiStrip>
      {ahead && w ? (
        <p className={cn(SURFACE, 'px-4 py-3 text-[13px]')}>
          <b>Bought ahead of sales.</b> {money(sym, w.used)} went to the kitchen and {money(sym, w.foodSales)} of dishes sold {over ? '' : 'so far'}.
          Food cost here is usually {w.usual}%, so the dishes sold used about {money(sym, num(w.foodSales) * num(w.usual) / 100)}; the rest is still in the kitchen.
          Profit catches up as it's sold, or count what's left to move it to the next {k}.
        </p>
      ) : w && !w.counted && (
        <p className="text-[12px] text-faint">Spent counts what was bought for the kitchen when it's bought, so a big buy makes one {k} look dearer. Count what's left at the end of each {k} to make profit exact.</p>
      )}
      <Trend kind={k} from={p.from} sym={sym} />
      <InStore />

      {detailed && w && <RecipeCheck sym={sym} w={w} closed={closed} admin={admin} kind={k} from={p.from} over={over} />}
      {counting && <CountSheet day={over ? p.to : today()} onClose={() => setCounting(false)} />}
    </div>
  )
}

/** Food cost % for the last 8 periods, oldest first: the number to watch week to week. */
function Trend({ kind, from, sym }: { kind: Kind; from: string; sym: string }) {
  const periods = Array.from({ length: 8 }, (_, i) => step(kind, from, i - 7))
  const weeks = useQueries({ queries: periods.map((p) => figuresQuery(p.from, p.to)) })
  const vals = weeks.map((q) => (q.data?.foodCost != null ? num(q.data.foodCost) : null))
  const top = Math.max(40, ...vals.map((v) => v ?? 0))
  if (vals.every((v) => v === null)) return null
  return (
    <section aria-label="Food cost by period" className={cn(SURFACE, 'flex flex-col gap-2 px-4 py-3')}>
      <b className="text-[13px] text-muted-foreground">Food cost, the last 8 {kind === 'week' ? 'weeks' : 'months'}</b>
      <div className="grid grid-cols-8 items-end gap-1.5">
        {periods.map((p, i) => (
          <div key={p.from} className="flex flex-col items-center gap-1" title={weeks[i].data ? `used ${money(sym, weeks[i].data!.used)} of ${money(sym, weeks[i].data!.foodSales)}` : undefined}>
            <small className="tabular-nums text-[11px]">{vals[i] !== null ? `${Math.round(vals[i]!)}%` : '—'}</small>
            <span className={cn('w-full rounded-[var(--radius-sm)]', i === 7 ? 'bg-brand' : 'bg-muted-foreground/40')} style={{ height: `${Math.max(4, ((vals[i] ?? 0) / top) * 56)}px` }} />
            <small className="whitespace-nowrap text-[10px] text-faint">{periodLabel(kind, p.from, p.to).split(' – ')[0]}</small>
          </div>
        ))}
      </div>
    </section>
  )
}

/** Kitchen items sitting in the store (from a delivery): until they're sent to the kitchen they aren't spent. */
function InStore() {
  const k = useQuery(kitchenQuery).data
  const held = (k?.ingredients ?? []).filter((i) => i.frozen && num(i.stock) > 0)
  if (!held.length || k?.detailed) return null
  return (
    <p className={cn(SURFACE, 'px-4 py-3 text-[13px]')}>
      {held.map((i) => `${i.name} ${qtyText(i.stock)} ${i.unit}`).join(', ')} {held.length === 1 ? 'is' : 'are'} in the store from a delivery.
      Send {held.length === 1 ? 'it' : 'them'} on Till → To the kitchen to count {held.length === 1 ? 'it' : 'them'} as spent.
    </p>
  )
}

/** Detailed kitchen: put out against what the recipes say (FOOD-2–5, FOOD-16). */
function RecipeCheck({ sym, w, closed, admin, kind, from, over }: { sym: string; w: Week; closed?: Closed; admin: boolean; kind: Kind; from: string; over: boolean }) {
  const f = closed ?? w
  return (
    <section aria-label="Recipe check" className="flex flex-col gap-3">
      <div className="mt-2 flex flex-wrap items-center gap-2">
        <h2 className="font-display text-lg font-bold">Recipe check</h2>
        <span className="ml-auto">
          {closed ? <span className="inline-flex items-center gap-1 text-[13px] font-semibold text-muted-foreground"><Lock size={14} /> Closed</span>
            : over && admin && <CloseButton kind={kind} from={from} />}
        </span>
      </div>
      <KpiStrip label="Against the recipes" cols={3}>
        <Kpi label="Put out" v={money(sym, f.putOut)} sub="sent to the kitchen, less written off" />
        <Kpi label="Recipes say" v={money(sym, f.should)} sub="what the dishes with a recipe cost" />
        <Kpi label="Kitchen costs beyond them" amount={f.gap} tone="out" v={money(sym, f.gap)} sub={w.trusted ? 'waste, staff food, small recipes' : 'includes the dishes with no recipe'} />
      </KpiStrip>
      {!w.trusted && (
        <p className={cn(SURFACE, 'px-4 py-3 text-[13px]')}>
          {w.noRecipe.map((d) => `${d.name} (${qtyText(d.plates)})`).join(', ')} sold with no recipe, so this {kind} can't tell their use from waste: no ingredient is checked and no suggestion comes from it.
        </p>
      )}
      {closed && <LeaveOut id={closed.id} leftOut={closed.leftOut} note={closed.note} admin={admin} />}
      <DataList label="Ingredients" rows={f.lines} rowKey={(l) => l.productId}
        empty={<p className="p-6 text-center text-faint">Nothing went to the kitchen and no dish with a recipe was sold.</p>}
        columns={[
          { key: 'name', header: 'Ingredient', cell: (l) => <b>{l.name}</b> },
          { key: 'out', header: 'Put out', num: true, cell: (l) => `${qtyText(l.putOutQty)} ${l.unit}` },
          { key: 'exp', header: 'Recipes say', num: true, cell: (l) => `${qtyText(l.expectedQty)} ${l.unit}` },
          { key: 'ratio', header: 'Used', num: true, cell: (l) => <Ratio l={l} /> },
          { key: 'worth', header: 'Worth put out', num: true, wide: true, cell: (l) => money(sym, l.putOutWorth) },
        ]} />
      <p className="text-[12px] text-faint">Quantities use today's recipes. Price changes move money only, never these quantities.</p>
      <Learning admin={admin} />
    </section>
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
