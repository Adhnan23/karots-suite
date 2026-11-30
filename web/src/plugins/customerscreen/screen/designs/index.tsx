import type { ComponentType } from 'react'
import { TickerStrip } from '../parts'
import type { Design } from '../types'
import { ClockTicker } from './ClockTicker'
import { Poster } from './Poster'
import type { DesignProps } from './props'
import { Split } from './Split'
import { Tiles } from './Tiles'

/** A design with the moving adverts along its bottom (CSC-14); Clock & ticker draws its own. */
const withTicker = (D: ComponentType<DesignProps>) => function Framed(p: DesignProps) {
  return (
    <div className="flex size-full flex-col">
      <div className="relative min-h-0 flex-1"><D {...p} /></div>
      <TickerStrip lines={p.look.settings.ticker} />
    </div>
  )
}

export const DESIGNS: { key: Design; label: string; hint: string; Draw: ComponentType<DesignProps> }[] = [
  { key: 'poster', label: 'Poster', hint: 'Pictures fill the screen', Draw: withTicker(Poster) },
  { key: 'split', label: 'Split', hint: 'The shop and the clock beside the pictures', Draw: withTicker(Split) },
  { key: 'clock', label: 'Clock & ticker', hint: 'A big clock, pictures beside it, adverts as a moving line', Draw: ClockTicker },
  { key: 'tiles', label: 'Tiles', hint: 'Bold tiles: picture, shop, clock', Draw: withTicker(Tiles) },
]

export const designFor = (k: string) => DESIGNS.find((d) => d.key === k) ?? DESIGNS[1]
export type { DesignProps }
