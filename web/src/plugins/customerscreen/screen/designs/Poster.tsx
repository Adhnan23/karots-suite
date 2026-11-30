import { CartLines, Clock, NudgeBar, PaidBlock, Paying, ShopMark, amt } from '../parts'
import { Slideshow } from '../slides'
import { ON_PANEL } from '../colours'
import type { DesignProps } from './props'

/** A · Poster: the picture fills the screen, the shop and the time in a strip along the bottom; while selling
 *  the cart fills the left and the adverts carry on in a strip on the right. */
export function Poster({ look, phase, cashier }: DesignProps) {
  const { settings: st, media, shop } = look
  const offers = look.offers ?? []
  if (phase.kind === 'paid') {
    return <div className={`grid size-full place-items-center bg-[var(--cs-panel)] text-[var(--cs-panelText)] ${ON_PANEL}`}><PaidBlock paid={phase.paid} big={st.paidBig} small={st.paidSmall} /></div>
  }
  if (phase.kind === 'selling') {
    const v = phase.view
    return (
      <div className={`flex size-full bg-[var(--cs-panel)] text-[var(--cs-panelText)] ${ON_PANEL}`}>
        <div className="flex min-w-0 flex-1 flex-col px-[3cqw] py-[2.6cqw] text-[2cqw]">
          <div className="mb-[1.4cqw] flex justify-between text-[1.6cqw] text-[var(--cs-muted)]">
            <span><b className="text-[var(--cs-panelText)]">{shop.name}</b>{cashier && ` · Cashier ${cashier}`}</span>
            <span>{[v.customer, `${v.count} item${v.count === 1 ? '' : 's'}`].filter(Boolean).join(' · ')}</span>
          </div>
          <CartLines view={v} />
          <NudgeBar offers={offers} view={v} className="mt-[1cqw]" />
          <div className="flex items-end justify-between pt-[1.6cqw]">
            <div>
              {v.saved > 0 && <div className="text-[2cqw] font-bold text-[var(--cs-save)]">You save {amt(v.saved)}</div>}
              <div className="text-[1.6cqw] text-[var(--cs-muted)]">Total to pay</div>
            </div>
            <div className="text-[6cqw] font-black leading-none tabular-nums">{amt(v.total)}</div>
          </div>
          <Paying view={v} className="justify-end pt-[1cqw]" />
        </div>
        {st.adsWhileSelling && <Slideshow media={media} offers={offers} shop={shop} className="w-[30%]" />}
      </div>
    )
  }
  return (
    <div className={`relative size-full bg-[var(--cs-panel)] text-[var(--cs-panelText)] ${ON_PANEL}`}>
      {media.length || !st.idleBig
        ? <Slideshow media={media} shop={shop} welcome className="absolute inset-0 pb-[10cqw]" />
        : <div className="absolute inset-0 bg-[radial-gradient(circle_at_25%_20%,color-mix(in_oklab,var(--cs-accent)_30%,var(--cs-panel)),var(--cs-panel))]" />}
      {offers.length > 0 && (
        <div className="absolute bottom-[24%] right-[4%] top-[7%] w-[36%] overflow-hidden rounded-[var(--radius)] shadow-[0_1cqw_3cqw_var(--scrim)]">
          <Slideshow media={[]} offers={offers} shop={shop} className="size-full" />
        </div>
      )}
      {(st.idleBig || st.idleSmall) && (
        <div className={`absolute left-[6%] top-[12%] drop-shadow-[0_0.3cqw_1.2cqw_var(--scrim)] ${offers.length ? 'max-w-[50%]' : 'max-w-[70%]'}`}>
          {st.idleBig && <div className="text-[5.5cqw] font-extrabold leading-[1.05]">{st.idleBig}</div>}
          {st.idleSmall && <div className="mt-[1cqw] text-[2.4cqw] font-semibold">{st.idleSmall}</div>}
        </div>
      )}
      <div className="absolute inset-x-0 bottom-0 flex items-center gap-[2cqw] bg-[linear-gradient(transparent,var(--cs-strip))] px-[3cqw] pb-[2.2cqw] pt-[5cqw] text-[var(--cs-stripText)]">
        <ShopMark shop={shop} className="size-[6cqw] text-[2.4cqw]" />
        <div className="min-w-0 flex-1">
          <div className="truncate text-[3cqw] font-extrabold">{shop.name}</div>
          <div className="truncate text-[1.6cqw] opacity-80">{[shop.address, shop.phone, cashier && `Cashier: ${cashier}`].filter(Boolean).join(' · ')}</div>
        </div>
        <div className="text-right"><Clock className="text-[4cqw] font-extrabold" dateClass="text-[1.5cqw] opacity-80" /></div>
      </div>
    </div>
  )
}
