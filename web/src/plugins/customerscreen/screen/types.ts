import type { TillPaid, TillView } from '../../slots'

export type Design = 'poster' | 'split' | 'clock' | 'tiles'
export type Settings = {
  design: Design; colours: Record<string, string>; idleBig: string; idleSmall: string; paidBig: string; paidSmall: string
  ticker: string[]; adsWhileSelling: boolean; paidSeconds: number
}
export type Media = { id: number; kind: 'picture' | 'video'; url: string; name: string; size: number; seconds: number; position: number; missing?: boolean }
export type ShopInfo = { name: string; nameLocal: string; address: string; phone: string; logo: string; palette: string }
/** What the server sends a screen: the shop's look, and each push from the till it follows. */
export type Look = { settings: Settings; media: Media[]; shop: ShopInfo }
export type Live = { cashier: string; view: TillView }
export type { TillPaid, TillView }
