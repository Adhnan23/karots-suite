import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Monitor } from 'lucide-react'
import { ConfirmButton } from '@/components/admin/ConfirmButton'
import { screensQuery, unlinkScreen } from '../api'
import { ScreenAddress } from '../ScreenAddress'

const ago = (iso: string | null) => (iso ? new Date(iso).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' }) : 'not yet')

/** The screens following a till (CSC-9): unlinking one makes it show a new code. */
export function Screens() {
  const qc = useQueryClient()
  const screens = useQuery(screensQuery).data ?? []
  return (
    <div className="flex flex-col gap-3">
      <ScreenAddress />
      {!screens.length && <p className="text-sm text-muted-foreground">No screen is linked yet. Open the address above on the customer’s monitor, then type the code it shows on the till (Customer screen, beside Held).</p>}
      {screens.length > 0 && <ul className="flex flex-col gap-2">
      {screens.map((s) => (
        <li key={s.id} className="flex items-center gap-3 rounded-[var(--radius-sm)] border border-border bg-muted px-3 py-2">
          <Monitor className="size-5 shrink-0 text-muted-foreground" aria-hidden />
          <div className="min-w-0 flex-1 text-sm">
            <div className="font-semibold">{s.name || `Screen ${s.id}`}</div>
            <div className="truncate text-[13px] text-muted-foreground">Follows the till on {s.device === 'this PC' ? 'the main PC' : s.device} · last seen {ago(s.lastSeen)}</div>
          </div>
          <ConfirmButton plain label="Unlink" title="Unlink this screen?" body="It stops showing that till and shows a new code to link again."
            confirm="Unlink" className="h-9 px-3" onConfirm={async () => { await unlinkScreen(s.id); await qc.invalidateQueries({ queryKey: screensQuery.queryKey }) }} />
        </li>
      ))}
    </ul>}
    </div>
  )
}
