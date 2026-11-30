import { CartLines, Clock, NudgeBar, PaidBlock, Paying, ShopMark, amt } from '../parts'
import { Slideshow } from '../slides'
import { ON_PANEL } from '../colours'
import type { DesignProps } from './props'

function Serving({ cashier }: { cashier: string }) {
  if (!cashier) return null
  return (
    <div className="flex w-max items-center gap-[1.2cqw] rounded-[var(--pill)] bg-[color-mix(in_oklab,var(--cs-panelText)_12%,transparent)] py-[0.7cqw] pl-[0.7cqw] pr-[2cqw]">
      <div className="grid size-[3.6cqw] place-items-center rounded-full bg-[var(--cs-accent)] text-[1.8cqw] font-extrabold text-[var(--cs-panel)]">{cashier[0]}</div>
      <span className="text-[1.6cqw]">{cashier} is serving you</span>
    </div>
  )
}

/** B · Split: the shop, a big clock and who is serving on a panel at the left, the slideshow framed at the
 *  right; while selling the panel holds the total and the savings, the lines run down the right. */
export function Split({ look, phase, cashier }: DesignProps) {
  const { settings: st, media, shop } = look
  const offers = look.offers ?? []
  const panel = `flex w-[36%] shrink-0 flex-col justify-between bg-[var(--cs-panel)] p-[3.5cqw] text-[var(--cs-panelText)] ${ON_PANEL}`
  if (phase.kind === 'paid') {
    return <div className={`grid size-full place-items-center bg-[var(--cs-panel)] text-[var(--cs-panelText)] ${ON_PANEL}`}><PaidBlock paid={phase.paid} big={st.paidBig} small={st.paidSmall} /></div>
  }
  if (phase.kind === 'selling') {
    const v = phase.view
    return (
      <div className="flex size-full bg-[var(--cs-bg)] text-[var(--cs-text)]">
        <div className={panel}>
          <div>
            <div className="text-[1.3cqw] uppercase tracking-[0.25em] opacity-70">{shop.name}</div>
            <div className="mt-[1.4cqw]"><Serving cashier={cashier} /></div>
          </div>
          <div>
            <div className="text-[1.6cqw] opacity-70">Total to pay</div>
            <div className="text-[6cqw] font-black leading-[1.05] tabular-nums">{amt(v.total)}</div>
            {v.saved > 0 && <div className="mt-[1cqw] w-max rounded-[var(--pill)] bg-[var(--cs-save)] px-[1.6cqw] py-[0.6cqw] text-[1.7cqw] font-extrabold text-[var(--cs-panel)]">You save {amt(v.saved)}</div>}
            <Paying view={v} className="mt-[1.4cqw] flex-col [&_span]:block" />
          </div>
          <div className="text-[1.4cqw] opacity-60">{[`${v.count} item${v.count === 1 ? '' : 's'}`, v.customer].filter(Boolean).join(' · ')}</div>
        </div>
        <div className="flex min-w-0 flex-1 flex-col px-[3cqw] py-[2.6cqw] text-[2cqw]"><CartLines view={v} /><NudgeBar offers={offers} view={v} className="mt-[1cqw]" /></div>
      </div>
    )
  }
  return (
    <div className={`flex size-full bg-[var(--cs-panel)] text-[var(--cs-panelText)] ${ON_PANEL}`}>
      <div className={panel}>
        <div>
          <ShopMark shop={shop} className="mb-[1.4cqw] size-[5cqw] text-[2cqw]" />
          <div className="text-[1.4cqw] uppercase tracking-[0.25em] opacity-70">{st.idleBig ? '' : 'Welcome to'}</div>
          <div className="mt-[0.8cqw] text-[5cqw] font-black leading-[1.02]">{st.idleBig || shop.name}</div>
          <div className="mt-[1.4cqw] text-[1.5cqw] leading-relaxed opacity-70">{st.idleSmall || [shop.address, shop.phone].filter(Boolean).join(' · ')}</div>
        </div>
        <Clock className="text-[7cqw] font-extralight" dateClass="mt-[0.6cqw] text-[1.5cqw] opacity-70" />
        <Serving cashier={cashier} />
      </div>
      <Slideshow media={media} offers={offers} shop={shop} welcome className="m-[2cqw] ml-0 flex-1 rounded-[var(--radius)]" />
    </div>
  )
}
