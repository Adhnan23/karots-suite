import { api } from '@/api/client'
import type { slots as Slots } from '../slots'
import { PairPanel } from './PairPanel'
import { createPusher } from './push'
import { Screen } from './screen/Screen'

/** Customer screen's React half: the till's sender (core's till watchers), the till's "Customer screen"
 * pairing, the screen itself and its admin page. */
export default function customerscreen(s: typeof Slots) {
  const pusher = createPusher(
    (path, method, json) => api(path, { method, json, signal: AbortSignal.timeout(2000) }),
    () => api<{ screens: number }>('/x/customerscreen/linked').then((r) => r.screens > 0),
  )
  s.tillWatchers.push(pusher)
  s.surfaces.push({ key: 'customerscreen', Surface: Screen, secondScreen: true })
  s.tillActions.push({ key: 'customerscreen', label: 'Customer screen', Panel: ({ onClose }) => <PairPanel onClose={onClose} onLinked={pusher.relink} /> })
}
