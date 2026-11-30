import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { toast } from 'sonner'
import { PageHead, SURFACE } from '@/components/admin/PageHead'
import { Button } from '@/components/ui/button'
import { errMsg } from '@/features/till/api'
import { cn } from '@/lib/utils'
import { lookQuery, saveSettings } from '../api'
import { designFor } from '../screen/designs'
import type { Settings } from '../screen/types'
import { ColoursEditor } from './ColoursEditor'
import { OffersForm } from './OffersForm'
import { Preview, type PreviewPhase } from './Preview'
import { Screens } from './Screens'
import { SlideshowEditor } from './SlideshowEditor'
import { TextsForm } from './TextsForm'

const PHASES: [PreviewPhase, string][] = [['idle', 'Nobody buying'], ['selling', 'Selling'], ['paid', 'After Pay']]

function Card({ title, sub, children }: { title: string; sub?: string; children: React.ReactNode }) {
  return (
    <section className={cn(SURFACE, 'flex flex-col gap-3 p-4')} aria-label={title}>
      <div>
        <h2 className="font-display text-lg font-bold">{title}</h2>
        {sub && <p className="text-sm text-muted-foreground">{sub}</p>}
      </div>
      {children}
    </section>
  )
}

/** The shop's customer screen (CSC-7): its lines, colours and slideshow with a live preview, and the screens
 *  linked to tills. The design itself is chosen on Appearance. */
export function ScreenPage() {
  const qc = useQueryClient()
  const look = useQuery(lookQuery).data
  const [draft, setDraft] = useState<Settings | null>(null)
  const [phase, setPhase] = useState<PreviewPhase>('idle')
  const [saving, setSaving] = useState(false)
  useEffect(() => { if (look && !draft) setDraft(look.settings) }, [look, draft])
  if (!look || !draft) return null

  const dirty = JSON.stringify(draft) !== JSON.stringify(look.settings)
  const set = (p: Partial<Settings>) => setDraft({ ...draft, ...p })
  const save = async () => {
    setSaving(true)
    try {
      const saved = await saveSettings(draft)
      setDraft(saved)
      qc.setQueryData(lookQuery.queryKey, { ...look, settings: saved })
      toast.success('Saved — the screens show it now')
    } catch (e) {
      toast.error(errMsg(e, 'Could not save'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-4">
      <PageHead title="Customer screen" sub={`What customers see at the counter · design: ${designFor(draft.design).label} (set on Appearance)`}
        actions={<Button disabled={!dirty || saving} onClick={() => void save()}>Save</Button>} />
      <section className={cn(SURFACE, 'flex flex-col gap-3 p-4 lg:sticky lg:top-2 lg:z-10')} aria-label="Preview">
        <div className="flex flex-wrap gap-1.5" role="tablist">
          {PHASES.map(([k, label]) => (
            <button key={k} type="button" role="tab" aria-selected={phase === k} onClick={() => setPhase(k)}
              className={cn('rounded-pill px-3 py-1.5 text-sm font-semibold', phase === k ? 'bg-selected text-selected-foreground' : 'bg-muted text-muted-foreground')}>
              {label}
            </button>
          ))}
        </div>
        <Preview look={{ ...look, settings: draft }} phase={phase} className="mx-auto w-full max-w-3xl" />
      </section>
      <Card title="Lines" sub="Words on the screen. Empty lines don’t show.">
        <TextsForm s={draft} set={set} />
      </Card>
      {look.offerSources?.length > 0 && (
        <Card title="Offers" sub="Deals and markdowns take turns with the pictures, and a cart that's nearly a combo is told what to add.">
          <OffersForm look={look} s={draft} set={set} />
        </Card>
      )}
      <Card title="Colours" sub="Start from the shop’s palette; change any colour to make the screen your own.">
        <ColoursEditor colours={draft.colours} set={(colours) => set({ colours })} />
      </Card>
      <Card title="Slideshow" sub="Pictures and videos shown when nobody is buying, and beside the cart if adverts are on.">
        <SlideshowEditor media={look.media} />
      </Card>
      <Card title="Screens" sub="Each screen follows one till.">
        <Screens />
      </Card>
      {dirty && (
        <div className="sticky bottom-3 z-10 flex justify-end">
          <Button disabled={saving} className="shadow-[var(--shadow-float)]" onClick={() => void save()}>Save changes</Button>
        </div>
      )}
    </div>
  )
}
