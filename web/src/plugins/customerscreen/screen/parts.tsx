import { Check } from 'lucide-react'
import { useEffect, useRef, useState, type ReactNode } from 'react'
import { money } from '@/lib/money'
import { cn } from '@/lib/utils'
import type { Media, ShopInfo, TillPaid, TillView } from './types'
import './screen.css'

/** An amount as the receipt prints it, without the symbol (1,577.50). */
export const amt = (v: number) => money('', v).trim()

/** The time in the device's own style; a 12-hour clock's am / pm is set apart to show small. */
function time(d: Date) {
  const parts = new Intl.DateTimeFormat([], { hour: 'numeric', minute: '2-digit' }).formatToParts(d)
  const period = parts.find((p) => p.type === 'dayPeriod')?.value ?? ''
  const clock = parts.filter((p) => p.type !== 'dayPeriod').map((p) => p.value).join('').trim()
  return { clock, period }
}
const day = (d: Date, long: boolean) => d.toLocaleDateString([], long ? { weekday: 'long', day: 'numeric', month: 'long' } : { weekday: 'short', day: 'numeric', month: 'short' })

/** The time, kept current to the minute. */
export function useNow() {
  const [now, setNow] = useState(() => new Date())
  useEffect(() => {
    const t = setInterval(() => setNow(new Date()), 10_000)
    return () => clearInterval(t)
  }, [])
  return now
}

export function Clock({ className, dateClass, long = true }: { className?: string; dateClass?: string; long?: boolean }) {
  const now = useNow()
  const { clock, period } = time(now)
  return (
    <div>
      <div className={cn('whitespace-nowrap tabular-nums leading-none', className)}>
        {clock}{period && <span className="ml-[0.15em] text-[0.32em] font-semibold uppercase tracking-normal">{period}</span>}
      </div>
      {dateClass !== undefined && <div className={dateClass}>{day(now, long)}</div>}
    </div>
  )
}

/** Today's date, kept current. */
export function Today({ className, long = true }: { className?: string; long?: boolean }) {
  return <div className={className}>{day(useNow(), long)}</div>
}

/** The shop's logo, or its initials on a tile. */
export function ShopMark({ shop, className }: { shop: ShopInfo; className?: string }) {
  if (shop.logo) return <img src={shop.logo} alt="" className={cn('object-contain', className)} />
  const initials = shop.name.split(/\s+/).filter(Boolean).slice(0, 2).map((w) => w[0]).join('').toUpperCase()
  return <div className={cn('grid place-items-center rounded-[var(--radius-sm)] bg-[var(--cs-accent)] font-black text-[var(--cs-bg)]', className)}>{initials}</div>
}

/** The admin's pictures and videos in turn (CSC-8, CSC-10): a picture for its seconds, a video muted to its end;
 *  a file that won't load is skipped and the show goes on. Nothing playable → empty. */
export function Slideshow({ media, className, empty = null }: { media: Media[]; className?: string; empty?: ReactNode }) {
  const [broken, setBroken] = useState<Set<number>>(() => new Set())
  const list = media.filter((m) => !m.missing && !broken.has(m.id))
  const [at, setAt] = useState(0)
  const [round, setRound] = useState(0)
  const cur = list.length ? list[at % list.length] : null
  const advance = () => { setAt((i) => (i + 1) % Math.max(1, list.length)); setRound((r) => r + 1) }
  const skip = (id: number) => setBroken((b) => new Set(b).add(id))
  const adv = useRef(advance)
  adv.current = advance

  useEffect(() => {
    if (!cur || cur.kind !== 'picture') return
    const t = setTimeout(() => adv.current(), Math.max(2, cur.seconds) * 1000)
    return () => clearTimeout(t)
  }, [cur, round])

  // Load the next picture ahead, so it shows at once.
  const after = list.length > 1 ? list[(at + 1) % list.length] : null
  useEffect(() => {
    if (after?.kind === 'picture') new Image().src = after.url
  }, [after])

  if (!cur) return <>{empty}</>
  // The whole advert always shows (contain); a blurred copy fills the frame around it, whatever its shape.
  return (
    <div className={cn('relative overflow-hidden', className)}>
      {cur.kind === 'picture' && <img key={`bg-${cur.id}`} src={cur.url} alt="" aria-hidden className="cs-fade absolute inset-0 size-full scale-110 object-cover blur-2xl brightness-75" />}
      {cur.kind === 'video' ? (
        <video key={`${cur.id}-${round}`} src={cur.url} muted autoPlay playsInline preload="auto"
          onEnded={() => (list.length === 1 ? setRound((r) => r + 1) : advance())} onError={() => skip(cur.id)}
          className="cs-fade absolute inset-0 size-full bg-[var(--cs-panel)] object-contain" />
      ) : (
        <img key={`${cur.id}-${round}`} src={cur.url} alt="" onError={() => skip(cur.id)}
          className="cs-fade absolute inset-0 size-full object-contain" />
      )}
    </div>
  )
}

/** The admin's ticker lines moving along a strip. */
export function Ticker({ lines, className }: { lines: string[]; className?: string }) {
  if (!lines.length) return null
  const text = lines.map((l) => `★ ${l}`).join('     ')
  return (
    <div className={cn('overflow-hidden whitespace-nowrap', className)}>
      <div className="cs-tick inline-block" style={{ animationDuration: `${Math.max(12, text.length * 0.22)}s` }}>{text}</div>
    </div>
  )
}

/** The cart as the customer sees it: each line, its savings, a group's label, the line just added marked. */
export function CartLines({ view, className, tag }: { view: TillView; className?: string; tag?: string }) {
  const last = useRef<HTMLDivElement>(null)
  useEffect(() => { void last.current?.scrollIntoView({ block: 'nearest' }) }, [view.lastKey, view.lines.length])
  return (
    <div className={cn('min-h-0 flex-1 overflow-hidden [mask-image:linear-gradient(transparent,black_1.5cqw)]', className)}>
      {view.lines.map((l) => (
        <div key={l.key} ref={l.key === view.lastKey ? last : undefined}
          className={cn('grid grid-cols-[1fr_auto] gap-x-[2cqw] border-b border-[color-mix(in_oklab,var(--cs-text)_14%,transparent)] py-[1cqw]',
            l.group && 'border-l-[0.5cqw] border-l-[var(--cs-save)] pl-[1.4cqw]',
            l.key === view.lastKey && 'cs-new -mx-[1.4cqw] rounded-[var(--radius-sm)] bg-[var(--cs-highlight)] px-[1.4cqw]')}>
          <div className="min-w-0">
            <div className="truncate">
              {l.name}
              {l.group && <span className={cn('ml-[0.8cqw] rounded-[var(--pill)] bg-[var(--cs-save)] px-[0.8cqw] align-middle text-[0.6em] font-extrabold text-[var(--cs-bg)]', tag)}>{l.group}</span>}
            </div>
            <div className="text-[0.75em] text-[var(--cs-muted)]">{l.qty} × {amt(l.unitPrice)}</div>
            {l.discount > 0 && <div className="text-[0.75em] font-bold text-[var(--cs-save)]">You save {amt(l.discount)}</div>}
          </div>
          <div className="text-right font-bold tabular-nums">{amt(l.net)}</div>
        </div>
      ))}
    </div>
  )
}

const methodName = (m: string) => ({ card: 'card', online: 'bank transfer', cheque: 'cheque', credit: 'account', discount: 'discount' })[m] ?? m

/** After Pay (CSC-2, CSC-3): the shop's lines, the total, what was given and the change — or how it was paid. */
export function PaidBlock({ paid, big, small, className }: { paid: TillPaid; big: string; small: string; className?: string }) {
  const cash = paid.methods.includes('cash') || paid.change > 0
  const name = paid.customer ? `${(big || 'Thank you').replace(/[!.]+$/, '')}, ${paid.customer}!` : big
  return (
    <div className={cn('cs-pop text-center', className)}>
      <div className="mx-auto mb-[2cqw] grid size-[9cqw] place-items-center rounded-full bg-[var(--cs-save)] text-[var(--cs-bg)]">
        <Check className="size-[5cqw]" strokeWidth={3} aria-hidden />
      </div>
      {name && <div className="text-[4cqw] font-extrabold leading-tight">{name}</div>}
      {small && <div className="mt-[1cqw] text-[1.9cqw] text-[var(--cs-muted)]">{small}</div>}
      <div className="mt-[3cqw] flex justify-center gap-[5cqw] text-[1.8cqw] text-[var(--cs-muted)]">
        <div>Total<div className="text-[3.4cqw] font-extrabold text-[var(--cs-text)] tabular-nums">{amt(paid.total)}</div></div>
        {cash ? (
          <>
            <div>Given<div className="text-[3.4cqw] font-extrabold text-[var(--cs-text)] tabular-nums">{amt(paid.given)}</div></div>
            <div className="text-[var(--cs-save)]">Your change<div className="text-[3.4cqw] font-black tabular-nums">{amt(paid.change)}</div></div>
          </>
        ) : (
          <div className="self-end text-[2.4cqw] font-bold text-[var(--cs-text)]">Paid by {paid.methods.map(methodName).join(' + ')}</div>
        )}
      </div>
      {paid.saved > 0 && <div className="mt-[2.4cqw] text-[1.7cqw] font-bold text-[var(--cs-save)]">You saved {amt(paid.saved)} today</div>}
    </div>
  )
}
