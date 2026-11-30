import type { ComponentType } from 'react'
import type { Design } from '../types'
import { ClockTicker } from './ClockTicker'
import { Poster } from './Poster'
import type { DesignProps } from './props'
import { Split } from './Split'
import { Tiles } from './Tiles'

export const DESIGNS: { key: Design; label: string; hint: string; Draw: ComponentType<DesignProps> }[] = [
  { key: 'poster', label: 'Poster', hint: 'Pictures fill the screen', Draw: Poster },
  { key: 'split', label: 'Split', hint: 'The shop and the clock beside the pictures', Draw: Split },
  { key: 'clock', label: 'Clock & ticker', hint: 'A big clock, adverts as a moving line', Draw: ClockTicker },
  { key: 'tiles', label: 'Tiles', hint: 'Bold tiles: picture, shop, clock', Draw: Tiles },
]

export const designFor = (k: string) => DESIGNS.find((d) => d.key === k) ?? DESIGNS[1]
export type { DesignProps }
