import type { TillPaid, TillView } from '../../slots'

export type Phase = { kind: 'idle' } | { kind: 'selling'; view: TillView } | { kind: 'paid'; paid: TillPaid; until: number }
export type ScreenEvent = { type: 'view'; view: TillView } | { type: 'paid'; paid: TillPaid } | { type: 'tick'; now: number }

const IDLE: Phase = { kind: 'idle' }

/** What the screen shows next (CSC-2): idle with no lines, selling with lines, paid for paidSeconds after a
 *  sale. During paid the till's empty cart waits for paid to end, while the next customer's first line ends
 *  it at once. */
export function next(p: Phase, ev: ScreenEvent, paidSeconds: number, now: number): Phase {
  switch (ev.type) {
    case 'paid':
      return { kind: 'paid', paid: ev.paid, until: now + paidSeconds * 1000 }
    case 'tick':
      return p.kind === 'paid' && ev.now >= p.until ? IDLE : p
    case 'view':
      if (ev.view.lines.length > 0) return { kind: 'selling', view: ev.view }
      return p.kind === 'paid' ? p : IDLE
  }
}
