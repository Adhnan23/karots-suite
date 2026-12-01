import { ChevronLeft } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import type { CopyProduct, TillCopy } from '@/api/types.gen'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'
import { choicesAt, skipSingles } from '@/features/till/variants/pick'
import { money, qtyText } from '@/lib/money'
import { cn } from '@/lib/utils'
import { pickerData, type PhoneFamily } from '../families'

/** Which one? — the PC's variant picker as a sheet (VAR-18, PKT-17): one level at a
 * time, a level with one choice skipped; sold out shows greyed but still sells. */
export function VariantSheet({ family, copy, live, onPick, onClose }: {
  family: PhoneFamily; copy: TillCopy; live: boolean
  onPick: (p: CopyProduct) => void; onClose: () => void
}) {
  const data = useMemo(() => pickerData(family, copy), [family, copy])
  const [picked, setPicked] = useState<number[]>([])
  const walked = skipSingles(data.levels, data.variants, picked)
  const path = walked.path
  const done = walked.variant?.product as CopyProduct | undefined
  useEffect(() => { if (done) onPick(done) }, [done]) // eslint-disable-line react-hooks/exhaustive-deps
  const choices = choicesAt(data.levels, data.variants, path)
  const level = data.levels[path.length]
  const chosen = path.map((id, i) => data.levels[i].values.find((v) => v.id === id)?.text ?? '')
  // Back to the last level that really asked.
  const back = () => {
    for (let p = path.slice(0, -1); ; p = p.slice(0, -1)) {
      if (skipSingles(data.levels, data.variants, p).path.length < path.length) return setPicked(p)
      if (!p.length) return onClose()
    }
  }
  return (
    <Sheet open onOpenChange={(o) => !o && onClose()}>
      <SheetContent side="bottom" className="max-h-[85vh] gap-3 p-4">
        <SheetHeader className="p-0">
          <SheetTitle className="flex items-center gap-2">
            {path.length > 0 && <button type="button" aria-label="Back" onClick={back} className="-ml-1 grid size-8 place-items-center rounded-full bg-muted"><ChevronLeft size={18} /></button>}
            {[family.name, ...chosen].join(' ')}
          </SheetTitle>
          <SheetDescription>{level ? `Which ${level.name.toLocaleLowerCase()}?` : 'Nothing of this family is in the copy yet.'}</SheetDescription>
        </SheetHeader>
        <ul aria-label={level?.name ?? 'Choices'} className="grid grid-cols-2 gap-2 overflow-y-auto">
          {choices.map((c) => (
            <li key={c.id}>
              <button type="button" onClick={() => (c.variant ? onPick(c.variant.product as CopyProduct) : setPicked([...path, c.id]))}
                className={cn('flex w-full flex-col items-start gap-0.5 rounded-[var(--radius-sm)] border border-border bg-muted p-3 text-left', c.stock <= 0 && 'opacity-55')}>
                <span className="text-[15px] font-bold">{c.text}</span>
                <span className="text-[12px] text-muted-foreground tabular-nums">
                  {c.stock <= 0 ? 'sold out' : `${live ? '' : '~'}${qtyText(c.stock)} left`}
                  {c.variant && ` · ${money(copy.symbol, c.variant.product.sellingPrice)}`}
                </span>
              </button>
            </li>
          ))}
        </ul>
      </SheetContent>
    </Sheet>
  )
}
