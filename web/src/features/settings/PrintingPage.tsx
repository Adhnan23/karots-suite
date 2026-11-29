import { useQuery } from '@tanstack/react-query'
import { ImagePlus, Printer, Trash2 } from 'lucide-react'
import { useRef, useState } from 'react'
import { toast } from 'sonner'
import { api, apiUpload } from '@/api/client'
import type { SettingsPage as Page, ShopSettings } from '@/api/types.gen'
import { Field, INPUT, Toggle } from '@/components/admin/fields'
import { PageHead, SURFACE } from '@/components/admin/PageHead'
import { Button } from '@/components/ui/button'
import { SlipView } from '@/features/print/SlipView'
import { errMsg } from '@/features/till/api'
import { printSlip } from '@/features/till/print'
import { cn } from '@/lib/utils'
import { Section, Segmented, settingsQuery, useSettingsSaved } from './kit'
import { LabelSettings } from './LabelSettings'
import { PrintMachines } from './PrintMachines'

const TEST_SLIP = '/admin/settings/printer/test'

/** Setup → Printing: the receipt's wording and logo, the printers, labels and the
 * cashier PCs' printers, with the receipt as it prints beside them. The same settings
 * (moved off Settings, 2026-11-29): Data's settings sheet carries them all. */
export function PrintingPage() {
  const page = useQuery(settingsQuery).data
  if (!page) return <PageHead title="Printing" sub="Loading…" />
  const s = page.settings
  return (
    <>
      <PageHead title="Printing" sub="Receipts, printers and labels. Each card saves on its own." />
      <div className="grid items-start gap-3 lg:grid-cols-[minmax(0,1fr)_340px]">
        <div className="grid min-w-0 gap-3">
          <Section title="Receipt" sub="What every receipt says under the shop's name, and how it prints." saved={s}
            keys={['receiptFooter', 'receiptThanks', 'receiptWidth', 'askToPrint', 'logoUrl']}>
            {({ v, set }) => (
              <>
                <div className="grid gap-3 sm:grid-cols-2">
                  <Field label="Receipt footer"><input className={INPUT} value={v.receiptFooter} placeholder="Goods once sold are not returnable." onChange={(e) => set('receiptFooter', e.target.value)} /></Field>
                  <Field label="Thank-you line"><input className={INPUT} value={v.receiptThanks} maxLength={120} placeholder="Thank you! Come again." onChange={(e) => set('receiptThanks', e.target.value)} /></Field>
                </div>
                <Segmented label="Receipt paper" value={v.receiptWidth} onChange={(x) => set('receiptWidth', x)} options={[{ value: '80', label: '80 mm' }, { value: '58', label: '58 mm' }]} />
                <Toggle label="Ask before printing" hint="Show Print / New sale after each sale. Off prints the receipt straight away." checked={v.askToPrint} onChange={(x) => set('askToPrint', x)} />
                <Field label="Logo address (online only)" hint="For a logo that prints without the internet, upload one below.">
                  <input className={INPUT} value={v.logoUrl} placeholder="https://…" onChange={(e) => set('logoUrl', e.target.value)} />
                </Field>
              </>
            )}
          </Section>
          <Logo page={page} />
          <Printers page={page} />
          <PrintMachines />
        </div>
        <Preview s={s} />
      </div>
    </>
  )
}

/** A sample sale exactly as it prints, from the saved settings (a save refreshes it). */
function Preview({ s }: { s: ShopSettings }) {
  return (
    <aside aria-label="Receipt preview" className="min-w-0 lg:sticky lg:top-4">
      <div className={cn(SURFACE, 'p-4')}>
        <h2 className="mb-3 text-sm font-bold text-muted-foreground">Receipt preview · {s.receiptWidth} mm</h2>
        <SlipView path="/admin/settings/sample-slip" />
      </div>
    </aside>
  )
}

function Logo({ page }: { page: Page }) {
  const input = useRef<HTMLInputElement>(null)
  const done = useSettingsSaved()
  const [busy, setBusy] = useState(false)
  const run = async (p: Promise<Page>, msg: string) => {
    setBusy(true)
    try { done(await p); toast.success(msg) } catch (e) { toast.error(errMsg(e)) } finally { setBusy(false) }
  }
  return (
    <section aria-label="Logo" className={cn(SURFACE, 'p-4 md:p-5')}>
      <h2 className="font-display text-lg font-bold">Logo</h2>
      <p className="mb-3 text-[13px] text-muted-foreground">Printed at the top of receipts. Any picture works — it's shrunk to 400 px and kept here, so it prints offline.</p>
      <div className="flex flex-wrap items-center gap-3">
        <div className="grid size-20 place-items-center overflow-hidden rounded-[var(--radius-sm)] border border-border bg-paper">
          {page.logo ? <img src={page.logo} alt="Shop logo" className="max-h-full max-w-full object-contain" /> : <ImagePlus size={22} className="text-ink/40" />}
        </div>
        <Button variant="outline" className="h-10 gap-1.5 px-4" disabled={busy} onClick={() => input.current?.click()}><ImagePlus size={16} /> {page.logoUploaded ? 'Replace' : 'Upload'}</Button>
        {page.logoUploaded && <Button variant="ghost" className="h-10 gap-1.5 px-3 text-danger" disabled={busy}
          onClick={() => void run(api<Page>('/admin/settings/logo/clear', { method: 'POST' }), 'Logo removed')}><Trash2 size={16} /> Remove</Button>}
        <input ref={input} type="file" hidden accept="image/*" onChange={(e) => {
          const f = e.target.files?.[0]
          e.target.value = ''
          if (f) void run(apiUpload<Page>('/admin/settings/logo', 'logo', f), 'Logo uploaded')
        }} />
      </div>
    </section>
  )
}

function Printers({ page }: { page: Page }) {
  const s = page.settings
  const [testing, setTesting] = useState(false)
  const test = async () => {
    setTesting(true)
    try { await printSlip(TEST_SLIP) } finally { setTesting(false) }
  }
  return (
    <Section title="Printers & labels" sub="Pick a printer this computer found, or type a network printer as tcp://192.168.1.50:9100. Label size is the default — change it per print." saved={s}
      keys={['receiptPrinter', 'labelPrinter', 'labelWidthMm', 'labelHeightMm', 'labelGapMm', 'labelNameLines', 'labelBottomLines', 'labelNameFont', 'labelBottomFont', 'labelPrintAs']}>
      {({ v, set }) => (
        <>
          <datalist id="ks-printers">{page.printers.map((p) => <option key={p} value={p} />)}</datalist>
          <div className="grid gap-3 sm:grid-cols-2">
            <Field label="Receipt printer" hint={page.printers.length ? `${page.printers.length} found on this computer` : 'None found on this computer'}>
              <input className={INPUT} list="ks-printers" value={v.receiptPrinter} placeholder="System default" autoComplete="off" onChange={(e) => set('receiptPrinter', e.target.value)} />
            </Field>
            <Field label="Label printer">
              <input className={INPUT} list="ks-printers" value={v.labelPrinter} placeholder="System default" autoComplete="off" onChange={(e) => set('labelPrinter', e.target.value)} />
            </Field>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Button variant="outline" className="h-10 gap-1.5 px-4" disabled={testing || !s.receiptPrinter} onClick={() => void test()}><Printer size={16} /> Print a test slip</Button>
            <small className="text-[12px] text-faint">Uses the saved receipt printer and opens the drawer.</small>
          </div>
          <LabelSettings v={v} set={set} />
        </>
      )}
    </Section>
  )
}
