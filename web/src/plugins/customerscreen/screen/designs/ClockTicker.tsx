import { CartLines, Clock, PaidBlock, Ticker, amt } from '../parts'
import type { DesignProps } from './props'

/** C · Clock & ticker: a big calm clock, the adverts as a moving line along the bottom (a shop with no photos
 *  still looks finished; the pictures show in the other designs); while selling a list like a receipt growing on screen, the ticker stays. */
export function ClockTicker({ look, phase, cashier }: DesignProps) {
  const { settings: st, shop } = look
  const strip = <Ticker lines={st.ticker} className="shrink-0 bg-[var(--cs-strip)] py-[1.2cqw] text-[2.2cqw] text-[var(--cs-stripText)]" />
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
      <div className="flex min-h-0 flex-1 flex-col text-[1.8cqw]">
        <CartLines view={v} className="mt-[1.4cqw]" />
        <div className="flex items-end justify-between border-t-[0.3cqw] border-[var(--cs-text)] pt-[1.4cqw]">
          <div className="text-[2cqw] font-bold text-[var(--cs-save)]">{v.saved > 0 ? `You save ${amt(v.saved)}` : ''}</div>
          <div className="text-[6cqw] font-light leading-none tabular-nums">{amt(v.total)}</div>
        </div>
      </div>
    )
  } else {
    body = (
      <div className="relative grid flex-1 place-items-center text-center">
        <div className="relative">
          {st.idleBig && <div className="mb-[1.4cqw] text-[3.4cqw] font-bold">{st.idleBig}</div>}
          <Clock className="text-[16cqw] font-extralight tracking-[-0.03em]" dateClass="mt-[1.4cqw] text-[2cqw] uppercase tracking-[0.3em]" />
          <div className="mt-[1cqw] text-[1.6cqw] text-[var(--cs-muted)]">{st.idleSmall || [shop.address, shop.phone].filter(Boolean).join(' · ')}</div>
        </div>
      </div>
    )
  }
  return (
    <div className="flex size-full flex-col bg-[var(--cs-bg)] text-[var(--cs-text)]">
      <div className="flex min-h-0 flex-1 flex-col px-[4cqw] pb-[1.4cqw] pt-[3cqw]">{head}{body}</div>
      {strip}
    </div>
  )
}
