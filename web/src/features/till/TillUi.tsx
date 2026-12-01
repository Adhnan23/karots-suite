import { useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { createContext, useContext, useMemo, useState, type ReactNode } from 'react'
import { api } from '@/api/client'
import type { Lot, TillGroup, TillProduct } from '@/api/types.gen'
import type { TillApi } from '@/plugins/slots'
import { configQuery, drawerQuery, errMsg, priceOptionsQuery } from './api'
import { lotsFor } from './cart/lines'
import { printMoneySlip, slipPath } from './print'
import { askToPrint } from './SlipAsk'
import { useTill } from './TillProvider'

/** One till dialog at a time. */
export type Dialog =
  | { kind: 'withdraw' }
  | { kind: 'deposit' }
  | { kind: 'close'; logout?: boolean; stale?: string }
  | { kind: 'held' }
  | { kind: 'clearSale' }
  | { kind: 'hold' }
  | { kind: 'quickItem'; barcode: string; name: string }
  | { kind: 'unknownCode'; code: string }
  | { kind: 'addCustomer' }
  | { kind: 'info'; product: TillProduct }
  | { kind: 'pricePick'; product: TillProduct; lots: Lot[]; units?: number }
  | { kind: 'packPick'; product: TillProduct; lot?: Lot; lots: Lot[] }
  | { kind: 'variantPick'; familyId: number; name: string }
  | { kind: 'suggestion'; product: TillProduct }
  | { kind: 'action'; key: string; text?: string }

type Ui = {
  dialog: Dialog | null
  open: (d: Dialog) => void
  close: () => void
  search: string
  setSearch: (s: string) => void
  stack: TillGroup[] // group drill-down breadcrumb; [] = top menu
  setStack: (s: TillGroup[]) => void
  menu: string | null // open plugin menu root (slots.tillMenu key)
  menuProduct: TillProduct | null // the picked product a menu root claimed
  setMenu: (k: string | null, product?: TillProduct) => void
  /** Search only (Sell page layout): the groups' pop-up is open. It also opens on its own
   * while a group or plugin menu is picked (Ctrl K), and closes with reset. */
  browse: boolean
  setBrowse: (b: boolean) => void
  /** F1 / ⟲ Menu: back to the top menu and refocus the scanner. NEVER touches the cart. */
  reset: () => void
  /** After a till cash move: prompt to print the CR- slip, or auto-print it. */
  afterMove: (receiptId: number | undefined, mergeKick?: boolean) => void
}

const UiCtx = createContext<Ui | null>(null)

export function TillUiProvider({ children }: { children: ReactNode }) {
  const cfg = useSuspenseQuery(configQuery).data
  const [dialog, setDialog] = useState<Dialog | null>(null)
  const [search, setSearch] = useState('')
  const [stack, setStack] = useState<TillGroup[]>([])
  const [menu, setMenuKey] = useState<string | null>(null)
  const [menuProduct, setMenuProduct] = useState<TillProduct | null>(null)
  const [browse, setBrowse] = useState(false)
  const value = useMemo<Ui>(() => ({
    dialog, open: setDialog, close: () => setDialog(null),
    search, setSearch, stack, setStack, menu, menuProduct, browse, setBrowse,
    setMenu: (k, product) => {
      setMenuKey(k)
      setMenuProduct(product ?? null)
    },
    reset: () => {
      setSearch('')
      setStack([])
      setMenuKey(null)
      setMenuProduct(null)
      setBrowse(false)
      document.getElementById('till-search')?.focus()
    },
    afterMove: (id, mergeKick = false) => {
      if (!id) return
      if (cfg.askToPrint) askToPrint({ path: slipPath.money(id), title: 'Print the receipt?', note: 'A cash receipt was recorded for this drawer move.' })
      else void printMoneySlip(id, mergeKick)
    },
  }), [dialog, search, stack, menu, menuProduct, browse, cfg.askToPrint])
  return <UiCtx.Provider value={value}>{children}</UiCtx.Provider>
}

// eslint-disable-next-line react-refresh/only-export-components
export function useTillUi() {
  const v = useContext(UiCtx)
  if (!v) throw new Error('useTillUi must be used inside <TillUiProvider>')
  return v
}

/** The narrow surface plugin till components get (slots.ts). */
// eslint-disable-next-line react-refresh/only-export-components
export function useTillApi(): TillApi {
  const { state, dispatch } = useTill()
  const qc = useQueryClient()
  const saleType = state.saleType
  return useMemo(() => ({
    addServiceLine: (line) => dispatch({ type: 'addService', line }),
    addServiceGroup: (group) => dispatch({ type: 'addServiceGroup', group }),
    addPayout: (line) => dispatch({ type: 'addPayout', line }),
    addGroup: async (g) => {
      const items = []
      for (const it of g.items) {
        try {
          const product = await qc.fetchQuery({ queryKey: ['till', 'product', it.productId], queryFn: () => api<TillProduct>(`/till/products/${it.productId}`), staleTime: 30_000 })
          items.push({ product, per: it.per, discount: it.discount })
        } catch (e) {
          return `${errMsg(e, 'An item')} — the group wasn't added`
        }
      }
      dispatch({ type: 'addGroup', group: { label: g.label, count: g.count, items, take: g.take, plugin: g.plugin } })
      return null
    },
    swapLine: async (key, productId, qty) => {
      try {
        const product = await qc.fetchQuery({ queryKey: ['till', 'product', productId], queryFn: () => api<TillProduct>(`/till/products/${productId}`), staleTime: 30_000 })
        dispatch({ type: 'swap', key, product, qty })
        return null
      } catch (e) {
        return errMsg(e, "Couldn't swap")
      }
    },
    saleType,
    lines: state.lines,
    refreshDrawer: () => void qc.invalidateQueries({ queryKey: drawerQuery.queryKey }),
    customerId: state.customerId,
    setCustomer: (id) => dispatch({ type: 'customer', id }),
    addProduct: async (productId, opts) => {
      try {
        const product = await qc.fetchQuery({ queryKey: ['till', 'product', productId], queryFn: () => api<TillProduct>(`/till/products/${productId}`), staleTime: 30_000 })
        dispatch({ type: 'add', product, lots: [], units: opts?.units, plugin: opts?.plugin, discount: opts?.discount })
        return null
      } catch (e) {
        return errMsg(e, "Couldn't add it")
      }
    },
    addTender: (method, amount, meta) => dispatch({ type: 'addTender', payment: { method, amount, reference: '', accountId: '', meta: meta ?? {} } }),
    setLineQty: (key, qty) => dispatch({ type: 'setQty', key, qty, lots: lotsFor(qc.getQueryData(priceOptionsQuery.queryKey), state.lines.find((l) => l.key === key)?.productId ?? 0) }),
    saleMeta: state.meta ?? {},
    setSaleMeta: (key, value) => dispatch({ type: 'saleMeta', key, value }),
  }), [dispatch, qc, saleType, state.customerId, state.meta, state.lines])
}
