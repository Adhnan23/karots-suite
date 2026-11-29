import { MonitorSmartphone } from 'lucide-react'
import { api } from '@/api/client'
import type { slots as Slots } from '../slots'
import { ScreenPage } from './admin/ScreenPage'
import { DesignPicker } from './DesignPicker'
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
  s.apps.push({ key: 'customerscreen', label: 'Customer screen', description: 'What customers see at the counter', icon: MonitorSmartphone, color: 'var(--brand)', to: '/admin/x/customerscreen' })
  s.adminPages.push({ key: 'customerscreen', Page: ScreenPage })
  s.appearanceSections.push({ key: 'customerscreen', title: 'Customer screen', Section: DesignPicker })
  s.surfaces.push({ key: 'customerscreen', Surface: Screen, secondScreen: true })
  s.tillActions.push({ key: 'customerscreen', label: 'Customer screen', Panel: ({ onClose }) => <PairPanel onClose={onClose} onLinked={pusher.relink} /> })
}
