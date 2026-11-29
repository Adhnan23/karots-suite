import { useEffect, useRef, useState } from 'react'
import { api, ApiError } from '@/api/client'
import type { Live, Look, TillPaid } from './types'

const KEY = 'ks-cs-key'
const base = '/x/customerscreen'
const RECODE_MS = 9 * 60_000 // a waiting screen's code lives 10 minutes: fetch a fresh one before then

export type FeedState = { status: 'starting' } | { status: 'code'; code: string } | { status: 'live' } | { status: 'offline' }

function storedKey(): string | null {
  try { return localStorage.getItem(KEY) } catch { return null }
}
function storeKey(k: string | null) {
  try { if (k) localStorage.setItem(KEY, k); else localStorage.removeItem(KEY) } catch { /* private window: a new code each time */ }
}

/** The screen's link to the server: its own key (kept on this device), a one-time ticket per stream, the
 *  pairing code while it follows no till, and every look / view / paid the server sends. It reconnects on
 *  its own (a cut stream after pairing or unlinking, a server restart, the network). */
export function useFeed(on: { look(l: Look): void; live(l: Live): void; paid(p: TillPaid): void }) {
  const [state, setState] = useState<FeedState>({ status: 'starting' })
  const cb = useRef(on)
  cb.current = on

  useEffect(() => {
    let es: EventSource | null = null
    let timer: ReturnType<typeof setTimeout> | null = null
    let stopped = false
    let tries = 0

    const later = (ms: number) => {
      if (timer) clearTimeout(timer)
      if (!stopped) timer = setTimeout(() => void open(), ms)
    }
    async function open() {
      es?.close()
      try {
        let key = storedKey()
        if (!key) {
          key = (await api<{ key: string }>(`${base}/screens`, { method: 'POST' })).key
          storeKey(key)
        }
        const tk = await api<{ ticket: string; code: string; linked: boolean }>(`${base}/ticket`, { json: { key } })
        if (stopped) return
        setState(tk.linked ? { status: 'live' } : { status: 'code', code: tk.code })
        es = new EventSource(`/api/v1${base}/stream?t=${tk.ticket}`)
        es.addEventListener('open', () => { tries = 0 })
        es.addEventListener('look', (e) => cb.current.look(JSON.parse((e as MessageEvent).data)))
        es.addEventListener('view', (e) => cb.current.live(JSON.parse((e as MessageEvent).data)))
        es.addEventListener('paid', (e) => cb.current.paid(JSON.parse((e as MessageEvent).data)))
        es.onerror = () => { es?.close(); tries++; later(Math.min(10_000, 800 * tries)) }
        if (!tk.linked) later(RECODE_MS)
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) storeKey(null) // forgotten by the server: start again
        tries++
        setState((s) => (s.status === 'live' || s.status === 'starting' ? { status: 'offline' } : s))
        later(Math.min(10_000, 800 * tries))
      }
    }
    void open()
    return () => { stopped = true; es?.close(); if (timer) clearTimeout(timer) }
  }, [])

  return state
}
