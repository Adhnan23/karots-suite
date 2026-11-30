import { useEffect, useRef, useState } from 'react'
import { cn } from '@/lib/utils'
import { amt, ShopMark } from './parts'
import type { Media, Offer, ShopInfo } from './types'

/** How long an offer stays up when it takes its turn with the pictures. */
const OFFER_SECONDS = 7

/** Where the pictures go when there are none (CSC-14): the shop itself, never an empty block. welcome: the
 *  design already shows the shop's name and address beside it, so the card greets instead of repeating them. */
export function ShopCard({ shop, welcome, className }: { shop: ShopInfo; welcome?: boolean; className?: string }) {
  return (
    <div aria-label="The shop" className={cn('flex flex-col items-center justify-center gap-[1.6cqw] overflow-hidden bg-[linear-gradient(135deg,color-mix(in_oklab,var(--cs-accent)_30%,var(--cs-panel)),var(--cs-panel))] p-[3cqw] text-center text-[var(--cs-panelText)]', className)}>
      <ShopMark shop={shop} className="size-[10cqw] text-[4cqw]" />
      <div className="text-[4.2cqw] font-black leading-[1.05]">{welcome ? 'Welcome' : shop.name}</div>
      {shop.nameLocal && <div className="text-[2.4cqw] font-bold opacity-80">{shop.nameLocal}</div>}
      {!welcome && <div className="text-[1.7cqw] opacity-75">{[shop.address, shop.phone].filter(Boolean).join(' · ')}</div>}
    </div>
  )
}

const until = (d: string) => new Date(`${d}T00:00`).toLocaleDateString([], { day: 'numeric', month: 'short' })
/** "Tea + Fish bun", or "3 × Tea" for one product in bulk. */
export const setText = (o: Offer) => o.items.map((it) => (Number(it.qty) === 1 ? it.name : `${Number(it.qty)} × ${it.name}`)).join(' + ')

/** One offer, big (CSC-15): what it is, the old price struck through, the new one and the saving. Its text is
 *  sized to the card's own width, so it fits a whole tile or a narrow strip alike. */
export function OfferCard({ offer, className }: { offer: Offer; className?: string }) {
  const items = setText(offer)
  return (
    <div aria-label={`Offer: ${offer.title}`} className={cn('@container cs-fade overflow-hidden bg-[radial-gradient(circle_at_30%_20%,color-mix(in_oklab,var(--cs-save)_28%,var(--cs-panel)),var(--cs-panel))] text-[var(--cs-panelText)]', className)}>
      <div className="flex size-full flex-col items-center justify-center gap-[2.4cqw] p-[6cqw] text-center">
        <div className="rounded-[var(--pill)] bg-[var(--cs-save)] px-[3cqw] py-[0.8cqw] text-[3.4cqw] font-extrabold uppercase tracking-[0.12em] text-[var(--cs-panel)]">{offer.kind}</div>
        <div className="text-[8cqw] font-black leading-[1.05]">{offer.title}</div>
        {items !== offer.title && <div className="text-[4cqw] font-semibold opacity-85">{items}</div>}
        <div className="flex flex-wrap items-baseline justify-center gap-x-[3cqw]">
          <span className="text-[5cqw] line-through opacity-70 tabular-nums">{amt(Number(offer.was))}</span>
          <span className="text-[12cqw] font-black leading-none tabular-nums">{amt(Number(offer.now))}</span>
        </div>
        <div className="text-[5cqw] font-extrabold text-[var(--cs-save)]">You save {amt(Number(offer.save))}</div>
        {offer.ends && <div className="text-[3.2cqw] opacity-75">Until {until(offer.ends)}</div>}
      </div>
    </div>
  )
}

type Slide = { kind: 'media'; m: Media } | { kind: 'offer'; o: Offer }

/** The admin's pictures and videos in turn (CSC-8, CSC-10), the shop's offers taking turns with them (CSC-15):
 *  a picture for its seconds, a video muted to its end, an offer for a few seconds; a file that won't load is
 *  skipped and the show goes on. Nothing to show → the shop's card (CSC-14). */
export function Slideshow({ media, offers = [], shop, welcome, className }: { media: Media[]; offers?: Offer[]; shop: ShopInfo; welcome?: boolean; className?: string }) {
  const [broken, setBroken] = useState<Set<number>>(() => new Set())
  const ms = media.filter((m) => !m.missing && !broken.has(m.id))
  const list: Slide[] = []
  for (let i = 0; i < Math.max(ms.length, offers.length); i++) { // picture, offer, picture, offer…
    if (i < ms.length) list.push({ kind: 'media', m: ms[i] })
    if (i < offers.length) list.push({ kind: 'offer', o: offers[i] })
  }
  const [at, setAt] = useState(0)
  const [round, setRound] = useState(0)
  const cur = list.length ? list[at % list.length] : null
  const advance = () => { setAt((i) => (i + 1) % Math.max(1, list.length)); setRound((r) => r + 1) }
  const skip = (id: number) => setBroken((b) => new Set(b).add(id))
  const adv = useRef(advance)
  adv.current = advance

  const secs = !cur ? 0 : cur.kind === 'offer' ? OFFER_SECONDS : cur.m.kind === 'picture' ? Math.max(2, cur.m.seconds) : 0
  const curKey = !cur ? '' : cur.kind === 'offer' ? cur.o.key : String(cur.m.id)
  useEffect(() => {
    if (!secs || list.length < 2) return // one slide stays up
    const t = setTimeout(() => adv.current(), secs * 1000)
    return () => clearTimeout(t)
  }, [curKey, secs, round, list.length])

  // Load the next picture ahead, so it shows at once.
  const after = list.length > 1 ? list[(at + 1) % list.length] : null
  useEffect(() => {
    if (after?.kind === 'media' && after.m.kind === 'picture') new Image().src = after.m.url
  }, [after])

  if (!cur) return <ShopCard shop={shop} welcome={welcome} className={className} />
  if (cur.kind === 'offer') return <OfferCard key={`${cur.o.key}-${round}`} offer={cur.o} className={className} />
  const m = cur.m
  // The whole advert always shows (contain); a blurred copy fills the frame around it, whatever its shape.
  return (
    <div className={cn('relative overflow-hidden', className)}>
      {m.kind === 'picture' && <img key={`bg-${m.id}`} src={m.url} alt="" aria-hidden className="cs-fade absolute inset-0 size-full scale-110 object-cover blur-2xl brightness-75" />}
      {m.kind === 'video' ? (
        <video key={`${m.id}-${round}`} src={m.url} muted autoPlay playsInline preload="auto"
          onEnded={() => (list.length === 1 ? setRound((r) => r + 1) : advance())} onError={() => skip(m.id)}
          className="cs-fade absolute inset-0 size-full bg-[var(--cs-panel)] object-contain" />
      ) : (
        <img key={`${m.id}-${round}`} src={m.url} alt="" onError={() => skip(m.id)}
          className="cs-fade absolute inset-0 size-full object-contain" />
      )}
    </div>
  )
}
