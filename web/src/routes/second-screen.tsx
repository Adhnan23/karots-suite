import { createFileRoute } from '@tanstack/react-router'
import { MonitorOff } from 'lucide-react'
import { slots } from '@/plugins/slots'

/** What Setup opens full-screen on a till PC's second monitor: the first plugin surface that offers itself
 * (Surface.secondScreen), outside the signed-in shells — it signs itself in. */
export function SecondScreen() {
  const s = slots.surfaces.find((x) => x.secondScreen)
  if (s) return <s.Surface path="" />
  return (
    <main className="grid min-h-dvh place-items-center bg-background text-muted-foreground">
      <div className="flex flex-col items-center gap-3">
        <MonitorOff className="size-10" aria-hidden />
        <p className="text-lg">Nothing to show on this screen</p>
      </div>
    </main>
  )
}

export const Route = createFileRoute('/second-screen')({ component: SecondScreen })
