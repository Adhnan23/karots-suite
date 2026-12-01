import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useEffect, useState, type KeyboardEvent } from 'react'
import type { TillVariant } from '@/api/types.gen'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { money, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { Kbd } from '../bits'
import { configQuery } from '../api'
import { useAddProduct } from '../catalog/useAddProduct'
import { useTillUi } from '../TillUi'
import { choicesAt, skipSingles, tillFamilyQuery } from './pick'

/** "Which one?" — a family's variants, one level at a time (VAR-18): keys 1–9,
 * Esc goes back a level. A sold-out choice is greyed but still sells (never stop a sale). */
export function VariantPick({ familyId, name }: { familyId: number; name: string }) {
  const ui = useTillUi()
  const add = useAddProduct()
  const fam = useQuery(tillFamilyQuery(familyId)).data
  const sym = useSuspenseQuery(configQuery).data.symbol
  const [picked, setPath] = useState<number[]>([])
  const pick = (v: TillVariant) => { ui.close(); add(v.product) }
  // Levels with one choice are skipped (VAR-18): the path shown is the picked one walked on.
  const walked = fam ? skipSingles(fam.levels, fam.variants, picked) : { path: picked }
  const path = walked.path
  useEffect(() => { if (walked.variant) pick(walked.variant) }, [walked.variant]) // eslint-disable-line react-hooks/exhaustive-deps

  const choices = fam ? choicesAt(fam.levels, fam.variants, path) : []
  const level = fam?.levels[path.length]
  const chosen = fam ? path.map((id, i) => fam.levels[i].values.find((v) => v.id === id)?.text ?? '') : []
  const choose = (i: number) => {
    const c = choices[i]
    if (!c) return
    if (c.variant) pick(c.variant)
    else setPath([...path, c.id])
  }
  // Esc: back to the last level that really asked; at the first one it closes.
  const back = () => {
    for (let p = path.slice(0, -1); ; p = p.slice(0, -1)) {
      if (fam && skipSingles(fam.levels, fam.variants, p).path.length < path.length) return p
      if (!p.length) return null
    }
  }
  function onKey(e: KeyboardEvent) {
    const n = Number.parseInt(e.key, 10)
    if (n >= 1 && n <= Math.min(9, choices.length)) { e.preventDefault(); choose(n - 1) }
  }

  return (
    <Dialog open onOpenChange={(o) => !o && ui.close()}>
      <DialogContent onKeyDown={onKey} className="sm:max-w-[560px]"
        onEscapeKeyDown={(e) => { const p = back(); if (p) { e.preventDefault(); setPath(p) } }}>
        <DialogHeader>
          <DialogTitle>{[fam?.name ?? name, ...chosen].join(' ')}</DialogTitle>
          <DialogDescription>{level ? `Which ${level.name.toLowerCase()}?` : 'Loading…'}{path.length > 0 && ' · Esc goes back'}</DialogDescription>
        </DialogHeader>
        <ol className="grid grid-cols-2 gap-2 sm:grid-cols-3">
          {choices.map((c, i) => (
            <li key={c.id}>
              <button type="button" autoFocus={i === 0} onClick={() => choose(i)}
                className={cn('flex w-full items-center gap-2.5 rounded-[var(--radius-sm)] border border-border bg-muted p-3 text-left hover:border-brand focus-visible:border-brand focus-visible:outline-none',
                  c.stock <= 0 && 'opacity-55')}>
                {i < 9 && <Kbd>{i + 1}</Kbd>}
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate text-till-lead font-bold">{c.text}</span>
                  <small className={cn('tabular-nums', c.stock <= 0 ? 'text-danger' : 'text-faint')}>{c.stock <= 0 ? 'sold out' : `${qtyText(String(c.stock))} left`}</small>
                  {c.variant && <b className="tabular-nums">{money(sym, c.variant.product.sellingPrice)}</b>}
                </span>
              </button>
            </li>
          ))}
        </ol>
      </DialogContent>
    </Dialog>
  )
}
