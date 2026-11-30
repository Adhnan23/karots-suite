import { useQueryClient } from '@tanstack/react-query'
import { createContext, useContext, useEffect, useReducer, useRef, type Dispatch, type ReactNode } from 'react'
import { toast } from 'sonner'
import { setReloadGuard, tillQuiet } from '@/lib/version'
import { slots } from '@/plugins/slots'
import type { TillCustomer } from '@/api/types.gen'
import { tillView, type TillView } from './cart/view'
import { loadCart, saveCart } from './cart/persist'
import { initialState, tillReducer, type Action } from './cart/store'
import type { SaleType, TillState } from './cart/types'

type Ctx = { state: TillState; dispatch: Dispatch<Action> }
const TillCtx = createContext<Ctx | null>(null)

/** The sale in progress. Lives at the till layout so M1b's till tabs keep it, and is
 * saved per user so auto-lock / reload bring it back. */
export function TillProvider({ userId, saleType, children }: { userId: number; saleType: SaleType; children: ReactNode }) {
  const [state, dispatch] = useReducer(tillReducer, undefined, () => loadCart(userId) ?? initialState(saleType))
  useEffect(() => saveCart(userId, state), [userId, state])
  // After an update the page reloads itself — never mid-sale or mid-task.
  const cartEmpty = useRef(true)
  useEffect(() => { cartEmpty.current = state.lines.length === 0 }, [state.lines.length])
  useEffect(() => setReloadGuard(() => tillQuiet(window.location.pathname, cartEmpty.current,
    !!document.querySelector('[role="dialog"], [role="alertdialog"]'))), [])
  // Plugins that follow the till (a customer screen): the view on every change, an empty one when the till is left.
  const qc = useQueryClient()
  useEffect(() => {
    if (!slots.tillWatchers.length) return
    const name = qc.getQueryData<TillCustomer[]>(['till', 'customers'])?.find((c) => c.id === state.customerId)?.name ?? ''
    tellWatchers(tillView(state, name))
  }, [qc, state.lines, state.billDiscount, state.billDiscountType, state.customerId, state.lastAddedKey, state.tenders, state.draft.amount, state.draft.method, state.keep]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => () => tellWatchers(tillView(initialState(saleType), '')), [saleType])
  useEffect(() => {
    if (!state.notice) return
    ;(state.notice.tone === 'error' ? toast.error : toast.success)(state.notice.text)
    dispatch({ type: 'clearNotice' })
  }, [state.notice])
  return <TillCtx.Provider value={{ state, dispatch }}>{children}</TillCtx.Provider>
}

function tellWatchers(v: TillView) {
  for (const w of slots.tillWatchers) {
    try { w.onView(v) } catch { /* a watcher never affects the sale (CSC-4) */ }
  }
}

// eslint-disable-next-line react-refresh/only-export-components
export function useTill() {
  const v = useContext(TillCtx)
  if (!v) throw new Error('useTill must be used inside <TillProvider>')
  return v
}
