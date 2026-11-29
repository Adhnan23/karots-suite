import { RotateCcw } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { drawnColour, formatColour } from '@/features/appearance/colourValue'
import { INPUT } from '@/components/admin/fields'
import { COLOUR_KEYS, COLOUR_LABELS, isColour, PALETTE_DEFAULT } from '../screen/colours'
import { resetColours } from './logic'

/** Every colour of the screen (CSC-7): empty = the shop palette's own. */
export function ColoursEditor({ colours, set }: { colours: Record<string, string>; set: (c: Record<string, string>) => void }) {
  const put = (k: string, v: string) => {
    const next = { ...colours, [k]: v }
    if (!v.trim()) delete next[k]
    set(next)
  }
  return (
    <div className="flex flex-col gap-2">
      <div className="grid gap-2 sm:grid-cols-2">
        {COLOUR_KEYS.map((k) => {
          const v = colours[k] ?? ''
          const shown = drawnColour(v && isColour(v) ? v : PALETTE_DEFAULT[k])
          return (
            <div key={k} className="flex items-center gap-2 rounded-[var(--radius-sm)] border border-border bg-muted px-2 py-1.5">
              <input type="color" aria-label={`${COLOUR_LABELS[k]} colour`} value={shown?.hex ?? '#808080'}
                onChange={(e) => put(k, formatColour(e.target.value, 1))}
                className="size-9 shrink-0 cursor-pointer rounded-[var(--radius-sm)] border border-border bg-transparent" />
              <div className="min-w-0 flex-1">
                <div className="text-sm font-semibold">{COLOUR_LABELS[k]}</div>
                <input aria-label={`${COLOUR_LABELS[k]} value`} placeholder="The palette’s" value={v} onChange={(e) => put(k, e.target.value)}
                  aria-invalid={!!v && !isColour(v)} className={`${INPUT} h-8 px-2 text-[13px]`} />
              </div>
            </div>
          )
        })}
      </div>
      <Button type="button" variant="ghost" className="self-start" onClick={() => set(resetColours())}>
        <RotateCcw className="size-4" aria-hidden /> Reset to palette
      </Button>
    </div>
  )
}
