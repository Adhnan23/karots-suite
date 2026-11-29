import { useQueryClient } from '@tanstack/react-query'
import { ArrowDown, ArrowUp, Film, ImagePlus, TriangleAlert, Trash2 } from 'lucide-react'
import { useRef, useState } from 'react'
import { toast } from 'sonner'
import { ConfirmButton } from '@/components/admin/ConfirmButton'
import { INPUT } from '@/components/admin/fields'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { errMsg } from '@/features/till/api'
import { deleteMedia, lookQuery, mediaSeconds, reorderMedia, uploadMedia } from '../api'
import type { Media } from '../screen/types'
import { moved, used } from './logic'

/** The screen saver's pictures and muted videos (CSC-8, CSC-10): add, order, seconds, delete; a file that's
 *  gone (a new PC, a restore — they're never backed up) says so. */
export function SlideshowEditor({ media }: { media: Media[] }) {
  const qc = useQueryClient()
  const file = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState(false)
  const room = used(media)
  const refresh = () => qc.invalidateQueries({ queryKey: lookQuery.queryKey })
  const run = async (p: Promise<unknown>, done?: string) => {
    setBusy(true)
    try { await p; if (done) toast.success(done); await refresh() } catch (e) { toast.error(errMsg(e, 'Could not save')) } finally { setBusy(false) }
  }
  const add = async (files: FileList | null) => {
    for (const f of Array.from(files ?? [])) await run(uploadMedia(f), `Added ${f.name}`)
    if (file.current) file.current.value = ''
  }
  const ids = media.map((m) => m.id)

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className={`text-sm ${room.full ? 'font-semibold text-danger' : 'text-muted-foreground'}`}>{room.text}</span>
        <input ref={file} type="file" multiple hidden accept="image/png,image/jpeg,image/webp,video/mp4,video/webm,.mp4,.webm"
          onChange={(e) => void add(e.target.files)} />
        <Button type="button" disabled={busy || room.full} onClick={() => file.current?.click()}>
          <ImagePlus className="size-4" aria-hidden /> Add pictures or videos
        </Button>
      </div>
      {media.length === 0 && <p className="text-sm text-muted-foreground">No pictures yet. Designs show the shop’s name and colours until you add some.</p>}
      <ol className="flex flex-col gap-2">
        {media.map((m, i) => (
          <li key={m.id} className="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-[var(--radius-sm)] border border-border bg-muted p-2">
            <div className="grid size-16 shrink-0 place-items-center overflow-hidden rounded-[var(--radius-sm)] bg-card">
              {m.missing ? <TriangleAlert className="size-6 text-warning" aria-hidden />
                : m.kind === 'video' ? <video src={m.url} muted preload="metadata" className="size-full object-cover" />
                : <img src={m.url} alt="" className="size-full object-cover" />}
            </div>
            <div className="min-w-[9rem] flex-1">
              <div className="flex items-center gap-1.5 truncate text-sm font-semibold">
                {m.kind === 'video' && <Film className="size-4 shrink-0 text-muted-foreground" aria-label="Video" />}
                <span className="truncate">{m.name || (m.kind === 'video' ? 'Video' : 'Picture')}</span>
              </div>
              {m.missing ? (
                <div className="text-[13px] font-semibold text-warning">File missing — upload it again</div>
              ) : m.kind === 'video' ? (
                <div className="text-[13px] text-muted-foreground">Plays to its end, muted · {Math.max(1, Math.round(m.size / 1048576))} MB</div>
              ) : (
                <label className="flex items-center gap-1.5 whitespace-nowrap text-[13px] text-muted-foreground">
                  Shows for
                  <input type="number" min={2} max={120} defaultValue={m.seconds} aria-label={`Seconds for ${m.name}`}
                    onBlur={(e) => { const v = Number(e.target.value); if (v !== m.seconds) void run(mediaSeconds(m.id, v)) }}
                    className={cn(INPUT, 'h-8 w-16 shrink-0 px-2 text-[13px]')} />
                  seconds
                </label>
              )}
            </div>
            <div className="ml-auto flex shrink-0 items-center">
              <Button type="button" variant="ghost" size="icon" aria-label="Move up" disabled={busy || i === 0} onClick={() => void run(reorderMedia(moved(ids, i, -1)))}><ArrowUp className="size-4" /></Button>
              <Button type="button" variant="ghost" size="icon" aria-label="Move down" disabled={busy || i === media.length - 1} onClick={() => void run(reorderMedia(moved(ids, i, 1)))}><ArrowDown className="size-4" /></Button>
              <ConfirmButton plain label={<Trash2 className="size-4" />} title={`Delete ${m.name || 'this file'}?`} body="It leaves the slideshow and this computer."
                confirm="Delete" className="size-9 p-0" onConfirm={() => run(deleteMedia(m.id), 'Deleted')} />
            </div>
          </li>
        ))}
      </ol>
      <p className="text-[13px] text-faint">Pictures and videos aren’t backed up — keep your own copies. Videos play muted.</p>
    </div>
  )
}
