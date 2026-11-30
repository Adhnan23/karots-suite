import { CartLines, Clock, NudgeBar, PaidBlock, Paying, TickerStrip, amt } from '../parts'
import { Slideshow } from '../slides'
import type { DesignProps } from './props'

/** C · Clock & ticker: a big calm clock with the adverts as a moving line along the bottom (a shop with no
 *  photos still looks finished). The shop's pictures and offers, when it has any, take turns in a framed panel
 *  beside the clock, and beside the receipt-like list while selling (CSC-15). */
export function ClockTicker({ look, phase, cashier }: DesignProps) {
  const { settings: st, media, shop } = look
  const offers = look.offers ?? []
  const hasAds = media.some((m) => !m.missing) || offers.length > 0
  const panel = (w: string) => (
    <div className={`${w} shrink-0 overflow-hidden rounded-[var(--radius)] shadow-[0_1cqw_3cqw_var(--scrim)]`}>
      <Slideshow media={media} offers={offers} shop={shop} className="size-full" />
    </div>
  )
  const head = (
    <div className="flex items-baseline justify-between">
      <span className="text-[3cqw] font-black uppercase tracking-[0.04em]">{shop.name}</span>
      {cashier && <span className="text-[1.8cqw]">Cashier · <b>{cashier}</b></span>}
    </div>
  )
  let body
  if (phase.kind === 'paid') {
    body = <div className="grid flex-1 place-items-center"><PaidBlock paid={phase.paid} big={st.paidBig} small={st.paidSmall} /></div>
  } else if (phase.kind === 'selling') {
    const v = phase.view
    body = (
      <div className="flex min-h-0 flex-1 gap-[3cqw] pt-[1.4cqw]">
        <div className="flex min-h-0 min-w-0 flex-1 flex-col text-[1.8cqw]">
          <CartLines view={v} />
          <NudgeBar offers={offers} view={v} className="mb-[1cqw]" />
          <div className="flex items-end justify-between border-t-[0.3cqw] border-[var(--cs-text)] pt-[1.4cqw]">
            <div className="text-[2cqw] font-bold text-[var(--cs-save)]">{v.saved > 0 ? `You save ${amt(v.saved)}` : ''}</div>
            <div className="text-[6cqw] font-light leading-none tabular-nums">{amt(v.total)}</div>
          </div>
          <Paying view={v} className="justify-end pt-[1cqw]" />
        </div>
        {st.adsWhileSelling && hasAds && panel('w-[30%]')}
      </div>
    )
  } else {
    const clock = (
      <div className={hasAds ? 'min-w-0 flex-1' : 'text-center'}>
        {st.idleBig && <div className="mb-[1.4cqw] text-[3.4cqw] font-bold">{st.idleBig}</div>}
        <Clock className={`${hasAds ? 'text-[11cqw]' : 'text-[16cqw]'} font-extralight tracking-[-0.03em]`} dateClass="mt-[1.4cqw] text-[2cqw] uppercase tracking-[0.3em]" />
        <div className="mt-[1cqw] text-[1.6cqw] text-[var(--cs-muted)]">{st.idleSmall || [shop.address, shop.phone].filter(Boolean).join(' · ')}</div>
      </div>
    )
    body = hasAds
      ? <div className="flex min-h-0 flex-1 items-center gap-[4cqw] py-[2cqw]">{clock}{panel('h-full w-[44%]')}</div>
      : <div className="grid flex-1 place-items-center">{clock}</div>
  }
  return (
    <div className="flex size-full flex-col bg-[var(--cs-bg)] text-[var(--cs-text)]">
      <div className="flex min-h-0 flex-1 flex-col px-[4cqw] pb-[1.4cqw] pt-[3cqw]">{head}{body}</div>
      <TickerStrip lines={st.ticker} />
    </div>
  )
}
