import { ImagePlus, Trash2 } from 'lucide-react'
import { useRef, useState } from 'react'
import { toast } from 'sonner'
import { apiUpload } from '@/api/client'
import type { PictureUploaded } from '@/api/types.gen'
import { Field } from '@/components/admin/fields'
import { Button } from '@/components/ui/button'
import { errMsg } from '@/features/till/api'

/** The product's picture (PIC-1): uploaded at once (shrunk by the server), its address kept
 * in the form until Save. A phone's browser offers its camera. */
export function PictureField({ value, missing, onChange, className }: { value: string; missing: boolean; onChange: (url: string) => void; className?: string }) {
  const input = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState(false)
  const gone = missing && !!value

  async function pick(file: File | undefined) {
    if (!file) return
    setBusy(true)
    try {
      onChange((await apiUpload<PictureUploaded>('/admin/products/picture', 'file', file)).url)
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setBusy(false)
      if (input.current) input.current.value = ''
    }
  }

  return (
    <Field className={className} label="Picture" hint={gone ? <span className="text-warning">Picture missing — its file isn't on this PC. Choose it again.</span> : 'Shown on the till\'s product cards. Never printed.'}>
      <div className="flex items-center gap-3">
        <div className="grid h-20 w-20 shrink-0 place-items-center overflow-hidden rounded-[var(--radius-sm)] border border-border bg-muted text-faint">
          {value && !gone ? <img src={value} alt="" className="h-full w-full object-cover" /> : <ImagePlus size={22} />}
        </div>
        <div className="flex flex-wrap gap-1.5">
          <input ref={input} type="file" accept="image/png,image/jpeg,image/webp" aria-label="Choose a picture" className="hidden" onChange={(e) => void pick(e.target.files?.[0])} />
          <Button type="button" variant="outline" className="h-10 gap-1.5 px-3" disabled={busy} onClick={() => input.current?.click()}>
            <ImagePlus size={15} /> {busy ? 'Uploading…' : value ? 'Replace' : 'Choose picture'}
          </Button>
          {value && <Button type="button" variant="ghost" className="h-10 gap-1.5 px-3" disabled={busy} onClick={() => onChange('')}><Trash2 size={15} /> Remove</Button>}
        </div>
      </div>
    </Field>
  )
}
