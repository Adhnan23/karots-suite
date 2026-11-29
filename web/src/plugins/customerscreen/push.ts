import type { TillPaid, TillView, TillWatcher } from '../slots'

export type Send = (path: string, method: string, body: unknown) => Promise<unknown>

const GIVE_UP_MS = 2000
const RECHECK_MS = 60_000

/** The till's side of the customer screen: views coalesce (one PUT per waitMs, the newest wins, one
 * follow-up for whatever came while a send was out), paid goes at once. Nothing here can throw at the
 * till, wait on it or warn it (CSC-4); a till with no linked screen sends nothing, asking again a minute
 * later or straight after pairing (relink). */
export function createPusher(send: Send, isLinked: () => Promise<boolean>, waitMs = 120): TillWatcher & { relink(): void } {
  let linked = false
  let checkedAt = -Infinity
  let checking: Promise<void> | null = null
  let latest: TillView | null = null
  let pending: TillView | null = null
  let timer: ReturnType<typeof setTimeout> | null = null
  let out = false

  const quietly = (path: string, method: string, body: unknown) =>
    Promise.race([
      Promise.resolve().then(() => send(path, method, body)),
      new Promise((r) => setTimeout(r, GIVE_UP_MS)),
    ]).catch(() => {})

  const check = () => {
    checkedAt = Date.now()
    checking ??= isLinked().then((v) => { linked = v }, () => { linked = false }).finally(() => { checking = null })
    return checking
  }
  const fresh = async () => {
    if (Date.now() - checkedAt >= RECHECK_MS) await check()
    else if (checking) await checking
  }

  const flush = async () => {
    timer = null
    if (out || !pending) return
    await fresh()
    if (!linked) { pending = null; return }
    const v = pending
    pending = null
    out = true
    await quietly('/x/customerscreen/view', 'PUT', v)
    out = false
    if (pending) void flush()
  }

  return { // the first view or paid asks whether a screen is linked (never before anyone uses the till)
    key: 'customerscreen',
    onView(v) {
      latest = v
      pending = v
      timer ??= setTimeout(() => void flush(), waitMs)
    },
    onPaid(p: TillPaid) {
      if (timer) clearTimeout(timer)
      timer = null
      pending = null
      void fresh().then(() => (linked ? quietly('/x/customerscreen/paid', 'POST', p) : undefined))
    },
    relink() {
      void check().then(() => {
        if (linked && latest) { pending = latest; void flush() }
      })
    },
  }
}
