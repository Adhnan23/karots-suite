import { useQuery, useQueryClient } from '@tanstack/react-query'
import { MonitorCheck } from 'lucide-react'
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { errMsg } from '@/features/till/api'
import { FIELD } from '@/features/till/ui'
import { cn } from '@/lib/utils'
import { linkedQuery, pairScreen } from './api'
import { ScreenAddress } from './ScreenAddress'

/** The till's "Customer screen": type the code a customer screen shows and it follows this till (CSC-1).
 * onLinked tells the till's sender to start at once. */
export function PairPanel({ onClose, onLinked }: { onClose: () => void; onLinked: () => void }) {
  const qc = useQueryClient()
  const linked = useQuery(linkedQuery).data?.screens
  const [code, setCode] = useState('')
  const [busy, setBusy] = useState(false)
  const [done, setDone] = useState(false)
  const [error, setError] = useState('')

  async function link() {
    if (code.length !== 6 || busy) return
    setBusy(true)
    setError('')
    try {
      await pairScreen(code)
      setDone(true)
      setCode('')
      onLinked()
      await qc.invalidateQueries({ queryKey: linkedQuery.queryKey })
    } catch (e) {
      setError(errMsg(e, 'Could not link the screen'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-[520px]">
        <DialogHeader>
          <DialogTitle>Customer screen</DialogTitle>
          <DialogDescription>Type the code the customer screen shows. It will show this till’s sales.</DialogDescription>
        </DialogHeader>
        <div className="grid gap-1">
          <p className="text-till-sm text-muted-foreground">No screen yet? Open this on the customer’s monitor:</p>
          <ScreenAddress />
        </div>
        <form className="grid gap-3" onSubmit={(e) => { e.preventDefault(); void link() }}>
          <input aria-label="Code on the screen" name="ks-screen-code" autoFocus autoComplete="off" inputMode="numeric"
            placeholder="000000" maxLength={6} value={code}
            onChange={(e) => { setCode(e.target.value.replace(/\D/g, '').slice(0, 6)); setDone(false) }}
            className={cn(FIELD, 'text-center font-mono text-2xl tracking-[0.4em]')} />
          {error && <p role="alert" className="text-till-sm text-destructive">{error}</p>}
          {done && <p className="flex items-center gap-2 text-till-sm font-medium text-success"><MonitorCheck className="size-4" aria-hidden />Linked — the screen now follows this till</p>}
          <p className="text-till-sm text-muted-foreground">
            {linked === undefined ? '' : linked === 0 ? 'No screen follows this till yet' : `${linked} screen${linked === 1 ? ' follows' : 's follow'} this till`}
          </p>
          <DialogFooter>
            <Button type="button" variant="ghost" onClick={onClose}>Close</Button>
            <Button type="submit" disabled={busy || code.length !== 6}>Link</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
