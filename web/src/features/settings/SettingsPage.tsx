import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { Field, INPUT, Toggle } from '@/components/admin/fields'
import { PageHead, SURFACE } from '@/components/admin/PageHead'
import { slots } from '@/plugins/slots'
import { cn } from '@/lib/utils'
import { Section, Segmented, settingsQuery } from './kit'
import { ReorderSettings } from './ReorderSettings'

const int = (s: string) => Math.max(0, Math.trunc(Number(s) || 0))

/** Setup → Settings: the shop's name, tax, the till's cash rules, stock tools and
 * staff sign-in. Receipts, printers and labels are on Setup → Printing. */
export function SettingsPage() {
  const page = useQuery(settingsQuery).data
  if (!page) return <PageHead title="Settings" sub="Loading…" />
  const s = page.settings
  return (
    <>
      <PageHead title="Settings" sub="The shop, tax, the till’s cash rules, stock and staff sign-in. Each card saves on its own." />
      {/* Two columns on a wide screen: cards flow down one, then the other, each kept whole. */}
      <div>
        <div className="columns-1 gap-3 *:mb-3 *:break-inside-avoid xl:columns-2">
          <Section title="Shop" sub="Your name, contact and currency — they head every receipt." saved={s}
            keys={['shopName', 'shopNameLocal', 'address', 'phone', 'currencyCode', 'currencySymbol', 'defaultSaleType']}>
            {({ v, set }) => (
              <>
                <div className="grid gap-3 sm:grid-cols-2">
                  <Field label="Shop name"><input className={INPUT} value={v.shopName} onChange={(e) => set('shopName', e.target.value)} /></Field>
                  <Field label="Name in your language"><input className={INPUT} value={v.shopNameLocal} placeholder="e.g. කඩේ / கடை" onChange={(e) => set('shopNameLocal', e.target.value)} /></Field>
                  <Field label="Address" className="sm:col-span-2"><input className={INPUT} value={v.address} onChange={(e) => set('address', e.target.value)} /></Field>
                  <Field label="Phone"><input className={INPUT} value={v.phone} inputMode="tel" onChange={(e) => set('phone', e.target.value)} /></Field>
                  <div className="grid grid-cols-2 gap-3">
                    <Field label="Currency"><input className={INPUT} value={v.currencyCode} onChange={(e) => set('currencyCode', e.target.value)} /></Field>
                    <Field label="Symbol"><input className={INPUT} value={v.currencySymbol} onChange={(e) => set('currencySymbol', e.target.value)} /></Field>
                  </div>
                </div>
                <Segmented label="Default sale type" value={v.defaultSaleType} onChange={(x) => set('defaultSaleType', x)} options={[{ value: 'retail', label: 'Retail' }, { value: 'wholesale', label: 'Wholesale' }]} />
                <p className="text-[13px] text-muted-foreground">Receipt wording, the logo, printers and labels are on <Link to="/admin/printing" className="text-brand underline">Printing</Link>.</p>
              </>
            )}
          </Section>
          <Section title="Tax" sub="Only a shop registered for VAT may add tax to a bill. Until this is on with its number, no tax is charged — even on products that have a tax rate." saved={s} keys={['taxRegistered', 'taxRegNo']}>
            {({ v, set }) => (
              <>
                <Toggle label="Registered for VAT" checked={v.taxRegistered} onChange={(x) => set('taxRegistered', x)} />
                {v.taxRegistered && (
                  <Field label="VAT registration number" hint="Printed on receipts. Products' tax rates apply from the next sale.">
                    <input className={INPUT} value={v.taxRegNo} onChange={(e) => set('taxRegNo', e.target.value)} />
                  </Field>
                )}
              </>
            )}
          </Section>
          <Section title="Till & cash" sub="The drawer, and how cash going in and out of it is tracked." saved={s}
            keys={['openCashDrawer', 'drawerKickPin', 'allowUntrackedCash', 'defaultLockerId', 'allowContinueLastCount', 'blindShowDifference']}>
            {({ v, set }) => (
              <>
                <Toggle label="Open the drawer on cash events" hint="Needs a drawer wired to the receipt printer. Cash sales, deposits, withdrawals, credit collected and no-sale — never card-only sales."
                  checked={v.openCashDrawer} onChange={(x) => set('openCashDrawer', x)} />
                {v.openCashDrawer && <Segmented label="Drawer pin (if it never opens, try pin 5)" value={v.drawerKickPin} onChange={(x) => set('drawerKickPin', x)} options={[{ value: 0, label: 'Pin 2 — most drawers' }, { value: 1, label: 'Pin 5' }]} />}
                <Field label="Default locker" hint={page.lockers.length ? 'Picked for you in every till money move (open, deposit, withdraw, close).' : <>Add a locker on <Link to="/admin/lockers" className="text-brand underline">Lockers</Link> first.</>}>
                  <select className={INPUT} value={v.defaultLockerId} disabled={!page.lockers.length} onChange={(e) => set('defaultLockerId', Number(e.target.value))}>
                    <option value={0}>None — the cashier chooses</option>
                    {page.lockers.map((l) => <option key={l.id} value={l.id}>{l.name}</option>)}
                  </select>
                </Field>
                <Toggle label="Allow untracked cash" hint="Off: withdrawing or closing the till must put the cash in a locker. Money in is never blocked."
                  checked={v.allowUntrackedCash} onChange={(x) => set('allowUntrackedCash', x)} />
                <Toggle label="Offer “Continue last count” when opening" hint="Turn off for one drawer shared by several people — a carried-over count goes stale."
                  checked={v.allowContinueLastCount} onChange={(x) => set('allowContinueLastCount', x)} />
                <Toggle label="Show over / short after the count" hint="For blind cashiers, once their count is saved."
                  checked={v.blindShowDifference} onChange={(x) => set('blindShowDifference', x)} />
              </>
            )}
          </Section>
          <Section title="Stock" sub="Alerts, and the tools that rewrite quantities and prices." saved={s} keys={['lowStockAlerts', 'stockTakeEnabled', 'expiryWarnDays']}>
            {({ v, set }) => (
              <>
                <Toggle label="Low-stock alerts" hint="Flag products at or under their reorder level on the dashboard." checked={v.lowStockAlerts} onChange={(x) => set('lowStockAlerts', x)} />
                <Toggle label="Stock-take & intake" hint="Off hides the Stock-take and Intake pages." checked={v.stockTakeEnabled} onChange={(x) => set('stockTakeEnabled', x)} />
                <Field label="Warn before expiry (days)" hint="A supplier with its own number uses that instead. 0 = only once expired." className="max-w-xs">
                  <input className={INPUT} inputMode="numeric" aria-label="Warn before expiry" value={v.expiryWarnDays} onChange={(e) => set('expiryWarnDays', Math.min(730, int(e.target.value)))} />
                </Field>
              </>
            )}
          </Section>
          <ReorderSettings saved={s} />
          <Section title="Customers" sub="When a credit customer's unpaid bill counts as overdue on Customer dues and the dashboard." saved={s} keys={['customerOverdueDays']}>
            {({ v, set }) => (
              <Field label="Overdue after (days)" hint="A customer with their own number uses that instead. 0 = never overdue." className="max-w-xs">
                <input className={INPUT} inputMode="numeric" aria-label="Overdue after" value={v.customerOverdueDays} onChange={(e) => set('customerOverdueDays', Math.min(730, int(e.target.value)))} />
              </Field>
            )}
          </Section>
          <Section title="Staff sign-in" sub="PIN rules and the screen lock." saved={s} keys={['forcePinChange', 'allowCashierPinChange', 'lockTimeoutMinutes']}>
            {({ v, set }) => (
              <>
                <Toggle label="New PINs must be changed at first sign-in" hint="New and reset accounts choose their own PIN before they can work." checked={v.forcePinChange} onChange={(x) => set('forcePinChange', x)} />
                <Toggle label="Cashiers may change their own PIN" checked={v.allowCashierPinChange} onChange={(x) => set('allowCashierPinChange', x)} />
                <Field label="Auto-lock after (minutes idle)" hint="0 = never" className="max-w-xs">
                  <input className={INPUT} inputMode="numeric" value={v.lockTimeoutMinutes} onChange={(e) => set('lockTimeoutMinutes', Math.min(1440, int(e.target.value)))} />
                </Field>
              </>
            )}
          </Section>
          {slots.settingsSections.map(({ key, title, Section: Plug }) => (
            <section key={key} aria-label={title} className={cn(SURFACE, 'p-4 md:p-5')}><h2 className="mb-3 font-display text-lg font-bold">{title}</h2><Plug /></section>
          ))}
        </div>
      </div>
    </>
  )
}

