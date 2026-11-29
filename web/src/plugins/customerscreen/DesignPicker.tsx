import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Check } from 'lucide-react'
import { toast } from 'sonner'
import { errMsg } from '@/features/till/api'
import { cn } from '@/lib/utils'
import { lookQuery, saveDesign } from './api'
import { Preview } from './admin/Preview'
import { DESIGNS } from './screen/designs'

/** Appearance (the system user's): which of the four designs this shop's customer screen uses (CSC-6). The shop
 *  then makes it its own with colours, lines and pictures on its Customer screen page. */
export function DesignPicker() {
  const qc = useQueryClient()
  const look = useQuery(lookQuery).data
  if (!look) return null
  const pick = async (design: string) => {
    try {
      const settings = await saveDesign(design)
      qc.setQueryData(lookQuery.queryKey, { ...look, settings })
      toast.success('Customer screen design saved')
    } catch (e) {
      toast.error(errMsg(e, 'Could not save the design'))
    }
  }
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      {DESIGNS.map((d) => {
        const on = look.settings.design === d.key
        return (
          <button key={d.key} type="button" aria-pressed={on} onClick={() => void pick(d.key)}
            className={cn('flex flex-col gap-2 rounded-[var(--radius)] border-2 p-2 text-left', on ? 'border-selected' : 'border-border hover:border-muted-foreground')}>
            <Preview look={{ ...look, settings: { ...look.settings, design: d.key } }} phase="idle" className="pointer-events-none" />
            <div className="flex items-center gap-2 px-1">
              <span className="font-semibold">{d.label}</span>
              {on && <Check className="size-4 text-success" aria-label="In use" />}
              <span className="ml-auto truncate text-xs text-muted-foreground">{d.hint}</span>
            </div>
          </button>
        )
      })}
    </div>
  )
}
