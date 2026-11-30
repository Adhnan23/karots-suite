import { CartLines, Clock, NudgeBar, PaidBlock, Paying, ShopMark, Today, amt } from '../parts'
import { Slideshow } from '../slides'
import type { DesignProps } from './props'

const tile = 'rounded-[var(--radius)] p-[2.4cqw]'
const bright = 'bg-[linear-gradient(135deg,var(--cs-accent),color-mix(in_oklab,var(--cs-accent)_45%,var(--cs-save)))] text-[var(--cs-accentText)]'

/** D · Tiles: a big picture tile, a bright shop tile and a clock tile; while selling the cart in the big tile,
 *  the total in the bright one and the adverts carrying on in the small one. */
export function Tiles({ look, phase, cashier }: DesignProps) {
  const { settings: st, media, shop } = look
  const offers = look.offers ?? []
  const ads = <Slideshow media={media} offers={offers} shop={shop} className="size-full rounded-[var(--radius)]" />
  if (phase.kind === 'paid') {
    return <div className="grid size-full place-items-center bg-[var(--cs-bg)] text-[var(--cs-text)]"><PaidBlock paid={phase.paid} big={st.paidBig} small={st.paidSmall} /></div>
  }
  if (phase.kind === 'selling') {
    const v = phase.view
    return (
      <div className="flex size-full gap-[1.2cqw] bg-[var(--cs-bg)] p-[1.2cqw] text-[var(--cs-text)]">
        <div className={`flex min-w-0 flex-1 flex-col ${tile} bg-[color-mix(in_oklab,var(--cs-text)_6%,transparent)] text-[2cqw]`}>
          <div className="mb-[1.2cqw] flex justify-between text-[1.6cqw] text-[var(--cs-muted)]">
            <span>{cashier && `Cashier ${cashier}`}</span><span>{[v.customer, `${v.count} item${v.count === 1 ? '' : 's'}`].filter(Boolean).join(' · ')}</span>
          </div>
          <CartLines view={v} />
          <NudgeBar offers={offers} view={v} className="mt-[1cqw]" />
        </div>
        <div className="flex w-[32%] flex-col gap-[1.2cqw]">
          <div className={`flex flex-1 flex-col justify-between ${tile} ${bright}`}>
            <div className="text-[1.6cqw] font-bold">Total to pay</div>
            <div>
              <div className="text-[5cqw] font-black leading-none tabular-nums">{amt(v.total)}</div>
              {v.saved > 0 && <div className="mt-[0.6cqw] text-[1.7cqw] font-extrabold">You save {amt(v.saved)}</div>}
              <Paying view={v} className="mt-[1cqw] flex-col [&_*]:text-[var(--cs-accentText)] [&_span]:block" />
            </div>
          </div>
          {st.adsWhileSelling && <div className="flex-1">{ads}</div>}
        </div>
      </div>
    )
  }
  return (
    <div className="grid size-full grid-cols-[1.4fr_1fr] grid-rows-2 gap-[1.2cqw] bg-[var(--cs-bg)] p-[1.2cqw] text-[var(--cs-text)]">
      <div className="row-span-2"><Slideshow media={media} offers={offers} shop={shop} welcome className="size-full rounded-[var(--radius)]" /></div>
      <div className={`flex flex-col justify-between ${tile} ${bright}`}>
        <div className="flex items-start justify-between gap-[1cqw]">
          <div className="text-[4cqw] font-black leading-[1.05]">{st.idleBig || shop.name}</div>
          {shop.logo && <ShopMark shop={shop} className="size-[5cqw]" />}
        </div>
        <div className="text-[1.6cqw]">{st.idleSmall || [shop.address, shop.phone].filter(Boolean).join(' · ')}</div>
      </div>
      <div className={`flex items-end justify-between ${tile} bg-[color-mix(in_oklab,var(--cs-text)_7%,transparent)]`}>
        <Clock className="text-[7cqw] font-extrabold" />
        <div className="text-right text-[1.6cqw] text-[var(--cs-muted)]">
          <Today long={false} />
          {cashier && <div>Cashier {cashier}</div>}
        </div>
      </div>
    </div>
  )
}
