import { createServer, type Server } from 'node:net'
import type { Page } from '@playwright/test'
import { expect, test } from './fixtures'

// Weight stickers end to end (LBL-1, LBL-5, SALE-54): a sales person prints one at
// /weigh on a phone-sized page (while staying on the PC till), the cashier scans it
// at the till — that batch, that weight, its price, no "Which price?" — and once
// the batch is sold out the same sticker asks which price, keeping its weight.
test.describe.configure({ mode: 'serial' })
test.setTimeout(120_000)

const jobs: Buffer[] = []
let server: Server
let port = 0
const tag = Date.now().toString(36).slice(-5)
const NAME = `E2E Weigh Rice ${tag}`

test.beforeAll(async () => {
  server = createServer((s) => {
    const parts: Buffer[] = []
    s.on('data', (d) => parts.push(d))
    s.on('end', () => jobs.push(Buffer.concat(parts)))
  })
  await new Promise<void>((ok) => server.listen(0, '127.0.0.1', ok))
  port = (server.address() as { port: number }).port
})

async function signIn(page: Page, phone: string, to: string) {
  await page.goto('/login')
  await page.getByLabel('Phone').fill(phone)
  await page.getByLabel('PIN').fill('1234')
  await page.getByRole('button', { name: /sign in/i }).click()
  await page.waitForURL(/\/(till|admin)/)
  await page.goto(to)
}

async function labels(page: Page, labelPrintAs: string, labelPrinter = `tcp://127.0.0.1:${port}`) {
  const s = (await (await page.request.get('/api/v1/admin/settings')).json()).settings
  const res = await page.request.put('/api/v1/admin/settings', { data: { ...s, labelPrintAs, labelPrinter, labelWidthMm: 50, labelHeightMm: 25 } })
  expect(res.ok(), await res.text()).toBe(true)
}

async function printed(press: () => Promise<void>): Promise<string> {
  const n = jobs.length
  await press()
  await expect.poll(() => jobs.length, { timeout: 20_000 }).toBeGreaterThan(n)
  return jobs[n].toString('latin1')
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  await signIn(page, '0770000003', '/admin')
  await labels(page, 'classic', '')
  await page.close()
  server.close()
})

test('weigh at the bench, sell at the till', async ({ browser }) => {
  // The admin: a kg product in three batches at three prices.
  const admin = await browser.newPage()
  await signIn(admin, '0770000001', '/admin')
  await labels(admin, 'classic')
  const cats = await (await admin.request.get('/api/v1/admin/categories')).json() as { id: number; name: string }[]
  const made = await admin.request.post('/api/v1/admin/products', { data: {
    name: NAME, nameLocal: '', barcode: '', categoryId: cats.find((c) => c.name === 'E2E Goods')!.id, unitId: 2, costPrice: '150', sellingPrice: '200',
    wholesalePrice: '', taxRate: '', reorderLevel: 0, trackSerial: false, warrantyMonths: 0, supplierId: 0, repriceStock: false, dupSourceName: '',
  } })
  expect(made.ok(), await made.text()).toBe(true)
  const id = (await made.json()).id as number
  for (const [quantity, sellingPrice, expiry] of [['10', '200', '2027-02-01'], ['3', '240', '2027-03-01'], ['10', '260', '2027-04-01']]) {
    const r = await admin.request.post('/api/v1/admin/inventory/intake/restock', { data: { productId: id, quantity, costPrice: '', sellingPrice, wholesalePrice: '', scanned: '', batchId: 0, expiry, supplierId: 0 } })
    expect(r.ok(), await r.text()).toBe(true)
  }
  const lots = await (await admin.request.get(`/api/v1/till/products/${id}/lots`)).json() as { batchId: number; price: string }[]
  const dear = lots.find((l) => l.price === '240.00')!

  // The sales person is on the PC till.
  const pcCtx = await browser.newContext()
  const pc = await pcCtx.newPage()
  await signIn(pc, '0770000004', '/till')

  // …and weighs at the bench on a phone.
  const benchCtx = await browser.newContext({ viewport: { width: 360, height: 780 } })
  const bench = await benchCtx.newPage()
  await bench.goto('/weigh')
  await bench.getByLabel('Phone').fill('0770000004')
  await bench.getByLabel('PIN').fill('1234')
  await bench.getByRole('button', { name: 'Sign in' }).click()
  await bench.getByLabel('Find an item').fill(NAME)
  await bench.getByRole('button', { name: new RegExp(NAME) }).click()
  await bench.getByLabel('Batch').selectOption(String(dear.batchId))
  await bench.getByLabel('Weight (kg)').fill('1.25')
  const job = await printed(() => bench.getByRole('button', { name: 'Print 1.250 kg' }).click())
  const code = /BARCODE [^\n]*"(\d{20})"/.exec(job)?.[1]
  expect(code, job).toBe(`98${String(id).padStart(6, '0')}${String(dear.batchId).padStart(6, '0')}001250`)
  expect(job).toContain('1.250 kg')
  expect(job).not.toContain('Rs')
  await expect(bench.getByRole('list', { name: 'Printed just now' })).toContainText('1.250 kg')
  await expect(bench.getByLabel('Weight (kg)')).toHaveValue('')

  // Image mode prints the same sticker as a picture.
  await labels(admin, 'image')
  await bench.reload()
  await bench.getByLabel('Find an item').fill(NAME)
  await bench.getByRole('button', { name: new RegExp(NAME) }).click()
  await bench.getByLabel('Weight (kg)').fill('0.5')
  expect(await printed(() => bench.getByRole('button', { name: 'Print 0.500 kg' }).click())).toContain('BITMAP 0,0,50,200,0,')

  // A bench session can't sell.
  expect((await bench.request.post('/api/v1/till/sales', { data: {} })).status()).toBe(403)
  // The sales person never left the PC till.
  expect((await pc.request.get('/api/v1/till/config')).ok()).toBe(true)
  await pc.reload()
  await expect(pc).toHaveURL(/\/till/)

  // The cashier scans the sticker: that batch, 1.250 kg, its price, no question.
  const till = await browser.newPage()
  await signIn(till, '0770000002', '/till')
  const st = await (await till.request.get('/api/v1/till/drawer')).json()
  if (!st.summary.session) await till.request.post('/api/v1/till/drawer/open', { data: { breakdown: { '500': 4 }, sourceLockerId: 0 } })
  await till.reload()
  const scan = till.getByLabel('Scan a barcode or search products')
  await scan.fill(code!)
  await scan.press('Enter')
  await expect(till.getByLabel(`Quantity of ${NAME}`).first()).toHaveValue('1.25')
  await expect(till.getByText('300.00').first()).toBeVisible() // 1.25 × 240
  await expect(till.getByRole('dialog', { name: 'Which price?' })).toHaveCount(0)

  // The batch sells out: the same sticker now asks which price, with its weight.
  const sold = await admin.request.post('/api/v1/admin/stock/adjust', { data: { productId: id, newQuantity: '0', lotCount: '0', note: 'e2e: the 240 batch is gone', batchId: dear.batchId } })
  expect(sold.ok(), await sold.text()).toBe(true)
  await scan.fill(code!)
  await scan.press('Enter')
  const which = till.getByRole('dialog', { name: 'Which price?' })
  await expect(which).toBeVisible()
  await which.getByRole('button', { name: /260\.00/ }).click()
  await expect(till.getByLabel(`Quantity of ${NAME}`).nth(1)).toHaveValue('1.25')

  await till.close(); await benchCtx.close(); await pcCtx.close(); await admin.close()
})
