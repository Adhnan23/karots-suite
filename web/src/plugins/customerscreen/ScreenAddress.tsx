import { ExternalLink } from 'lucide-react'
import { Button } from '@/components/ui/button'

/** Where a customer screen lives: shown on the till and the admin page so nobody has to know the address.
 *  Open gives it its own window, to drag to the second monitor. */
export function ScreenAddress() {
  const url = `${location.origin}/second-screen`
  return (
    <div className="flex items-center gap-2">
      <input aria-label="Screen address" readOnly value={`${location.host}/second-screen`} onFocus={(e) => e.target.select()}
        className="h-9 min-w-0 flex-1 rounded-[var(--radius-sm)] border border-border bg-muted px-2 font-mono text-[13px]" />
      <Button type="button" variant="outline" className="h-9 shrink-0" onClick={() => window.open(url, 'ks-customer-screen', 'popup')}>
        <ExternalLink className="size-4" aria-hidden />Open
      </Button>
    </div>
  )
}
