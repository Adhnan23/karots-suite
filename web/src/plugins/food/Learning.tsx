import { useQuery, useQueryClient } from '@tanstack/react-query'
import { TriangleAlert } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'
import { api } from '@/api/client'
import { SURFACE } from '@/components/admin/PageHead'
import { Button } from '@/components/ui/button'
import { errMsg } from '@/features/till/api'
import { num } from '@/lib/money'
import { cn } from '@/lib/utils'
import { learningQuery, refreshFood, type Suggestion } from './api'

/** A recipe amount to 4 places (0.0893 kg), where qtyText's 3 would hide the change. */
const amt = (v: string) => String(Number(num(v).toFixed(4)))
const pct = (ratio: string) => Math.round(Math.abs(num(ratio) - 1) * 100)

/** Recipes that learn (FOOD-6, FOOD-7): suggestions from three closed reviews,
 * changed only on the owner's Apply; amounts that crept far from their first value. */
export function Learning({ admin }: { admin: boolean }) {
  const data = useQuery(learningQuery).data
  if (!data || (!data.suggestions.length && !data.creep.length)) return null
  return (
    <section aria-label="Recipes" className="flex flex-col gap-3">
      <h2 className="mt-2 font-display text-lg font-bold">Recipes</h2>
      {data.suggestions.map((s) => <Card key={s.componentId} s={s} admin={admin} />)}
      {data.creep.length > 0 && (
        <div className={cn(SURFACE, 'flex flex-col gap-1.5 border-danger px-4 py-3')} role="note">
          <b className="flex items-center gap-1.5 text-danger"><TriangleAlert size={16} /> Grown far from where they started</b>
          {data.creep.map((c) => (
            <p key={`${c.recipeId}-${c.componentId}`} className="text-[13px] tabular-nums">
              {c.recipe}: {c.component} {amt(c.now)}, first {amt(c.first)} (+{Math.round((num(c.now) / num(c.first) - 1) * 100)}%)
            </p>
          ))}
          <p className="text-[12px] text-muted-foreground">Small steps added up. Check the kitchen before applying more.</p>
        </div>
      )}
    </section>
  )
}

function Card({ s, admin }: { s: Suggestion; admin: boolean }) {
  const qc = useQueryClient()
  const [busy, setBusy] = useState(false)
  const more = num(s.ratio) > 1
  async function decide(what: 'apply' | 'dismiss') {
    setBusy(true)
    try {
      await api(`/x/food/suggestions/${s.componentId}/${what}`, { json: { ratio: s.ratio } })
      toast.success(what === 'apply' ? `${s.name}: recipes changed` : `${s.name}: set aside until three new reviews agree`)
      refreshFood(qc)
    } catch (err) {
      toast.error(errMsg(err))
    } finally {
      setBusy(false)
    }
  }
  return (
    <article className={cn(SURFACE, 'flex flex-col gap-2 px-4 py-3')}>
      <p><b>{s.name}</b>: the kitchen used about <b>{pct(s.ratio)}% {more ? 'more' : 'less'}</b> than the recipes, three reviews running
        <span className="text-faint tabular-nums"> ({s.ratios.map((r) => `${pct(r)}%`).join(', ')})</span>.</p>
      <ul className="flex flex-col gap-0.5 text-[13px] tabular-nums">
        {s.recipes.map((r) => (
          <li key={r.productId}>{r.name}: {r.yield ? `one ${s.unit} makes ${amt(r.before)} → ${amt(r.after)}` : `${amt(r.before)} → ${amt(r.after)} ${s.unit}`}</li>
        ))}
      </ul>
      <p className="text-[12px] text-muted-foreground">It can't tell which dish took the difference, so every recipe using {s.name} changes.</p>
      {admin && (
        <div className="flex gap-2">
          <Button disabled={busy} onClick={() => void decide('apply')}>Apply</Button>
          <Button variant="outline" disabled={busy} onClick={() => void decide('dismiss')}>Dismiss</Button>
        </div>
      )}
    </article>
  )
}
