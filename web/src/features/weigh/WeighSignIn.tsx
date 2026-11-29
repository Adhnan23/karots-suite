import { useRef, useState } from 'react'
import { api, ApiError } from '@/api/client'
import type { LoginRequest, LoginResponse } from '@/api/types.gen'
import { PinField } from '@/features/auth/PinField'
import { PinPad, type PinKey } from '@/features/auth/PinPad'

/** Weigh & print's own sign-in (LBL-5): `app: 'weigh'` — the person, never their
 * device, so their till stays where it is. No browser memory (a shared bench phone). */
export function WeighSignIn({ onDone }: { onDone: () => void }) {
  const [phone, setPhone] = useState('')
  const [pin, setPin] = useState('')
  const [target, setTarget] = useState<'phone' | 'pin'>('phone')
  const [error, setError] = useState('')
  const [shake, setShake] = useState(false)
  const pinRef = useRef<HTMLInputElement>(null)
  const key = (k: PinKey) => {
    const apply = (v: string) => (k === 'clear' ? '' : k === 'back' ? v.slice(0, -1) : v + k)
    if (target === 'phone') setPhone(apply)
    else setPin((v) => apply(v).slice(0, 6))
  }
  async function submit() {
    setError('')
    try {
      await api<LoginResponse>('/auth/login', { json: { phone, pin, app: 'weigh' } satisfies LoginRequest })
      onDone()
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "The PC can't be reached")
      setPin('')
      setShake(true)
      setTimeout(() => setShake(false), 350)
      pinRef.current?.focus()
    }
  }
  return (
    <form autoComplete="off" onSubmit={(e) => { e.preventDefault(); void submit() }} className="mx-auto flex w-full max-w-[440px] flex-col gap-5 p-5">
      <div className="flex flex-col gap-1">
        <h1 className="font-display text-2xl font-bold tracking-tight">Weigh &amp; print</h1>
        <p className="text-muted-foreground">Sign in to print weight stickers. Your till stays where it is.</p>
      </div>
      <div className="flex flex-col gap-1.5">
        <label htmlFor="weigh-phone" className="text-xs font-bold text-muted-foreground">Phone</label>
        <input id="weigh-phone" name="ks-ph" type="text" inputMode="tel" autoComplete="off" autoCorrect="off" spellCheck={false} placeholder="07X XXX XXXX"
          value={phone} onFocus={() => setTarget('phone')} onChange={(e) => setPhone(e.target.value)}
          onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); pinRef.current?.focus() } }}
          className="h-[62px] w-full min-w-0 rounded-[var(--radius-sm)] border-[1.5px] border-border bg-card px-4 font-display text-2xl font-bold tracking-wide outline-none focus:border-brand" />
      </div>
      <div className="flex flex-col gap-1.5">
        <label htmlFor="weigh-pin" className="text-xs font-bold text-muted-foreground">PIN</label>
        <PinField id="weigh-pin" inputRef={pinRef} value={pin} onChange={setPin} onFocus={() => setTarget('pin')} onEnter={() => void submit()} shake={shake} />
      </div>
      <p role="alert" className="-my-2 min-h-[21px] text-sm font-semibold text-destructive">{error}</p>
      <PinPad onKey={key} />
      <button type="submit" className="h-16 rounded-[var(--radius-sm)] bg-brand text-lg font-semibold text-brand-foreground shadow-[var(--glow)]">Sign in</button>
    </form>
  )
}
