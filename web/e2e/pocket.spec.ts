import type { Browser, BrowserContext, Page } from '@playwright/test'
import { expect, test, POCKET_URL } from './fixtures'
import { viaTicket } from './ticket'

// The phone app on its own HTTPS port (the shop CA isn't trusted here). One
// phone context runs through the file: pair, takeover, sell live, sell offline.
const APP = POCKET_URL
const API = '/api/v1/x/pocketcashier'

// Chromium won't register a service worker under a certificate error even with
// ignoreHTTPSErrors; a real phone trusts the shop CA instead (the setup page).
test.use({ launchOptions: { args: ['--ignore-certificate-errors'] } })

let phoneCtx: BrowserContext
let phone: Page
let admin: Page

async function signInPC(page: Page, phoneNo: string) {
  await page.goto('/login')
  await page.getByLabel('Phone').fill(phoneNo)
  await page.getByLabel('PIN').fill('1234')
  await page.getByRole('button', { name: /sign in/i }).click()
  await page.waitForURL(/\/(admin|till)/)
}

/** Sign a PC out as its own device, so Who's on now drops its row (a closed
 * context keeps beating no more, but its row stays listed for hours). */
async function signOutPC(page: Page) {
  const device = await page.evaluate(() => localStorage.getItem('ks-device') ?? '')
  await page.request.post('/api/v1/auth/logout', { headers: { 'X-Ks-Device': device } })
}

async function phoneSignIn(p: Page, name: string) {
  await p.getByRole('radiogroup', { name: 'Who are you?' }).getByRole('radio', { name }).click()
  for (const k of '1234') await p.getByRole('button', { name: k, exact: true }).click()
  await p.getByRole('button', { name: 'Sign in' }).click()
  await expect(p.getByRole('navigation', { name: 'Phone tabs' })).toBeVisible()
}

async function newPhone(browser: Browser) {
  const ctx = await browser.newContext({ viewport: { width: 390, height: 844 }, ignoreHTTPSErrors: true, hasTouch: true, isMobile: true })
  return { ctx, page: await ctx.newPage() }
}

test.describe.serial('Pocket Cashier', () => {
  test.setTimeout(120_000)

  test.beforeAll(async ({ browser }) => {
    admin = await browser.newPage()
    await signInPC(admin, '0770000001')
    ;({ ctx: phoneCtx, page: phone } = await newPhone(browser))
  })
  test.afterAll(async () => { await phoneCtx?.close(); await admin?.close() })

  test('pair, approve, and the cashier moves from the PC to the phone with her cart', async ({ browser }) => {
    // The cashier is selling on the PC, with something in the cart.
    const pcCtx = await browser.newContext()
    const pc = await pcCtx.newPage()
    await signInPC(pc, '0770000002')
    await pc.request.post('/api/v1/till/drawer/open', { data: { breakdown: { '500': 2 }, sourceLockerId: 0 } })
    await pc.goto('/till')
    await pc.getByLabel('Scan a barcode or search products').fill('4790000000011')
    await pc.getByLabel('Scan a barcode or search products').press('Enter')
    await expect(pc.getByText('E2E Milk').first()).toBeVisible()

    // The phone pairs; the admin approves its code.
    await phone.goto(APP)
    await phone.getByLabel('This phone’s name').fill('E2E Phone')
    await phone.getByRole('button', { name: 'Pair this phone' }).click()
    const code = (await phone.getByLabel('Pairing code').textContent())!.trim()
    expect(code).toMatch(/^\d{6}$/)
    expect((await admin.request.post(`${API}/phones/approve`, { data: { code } })).status()).toBe(204)

    // She signs in on the phone: the PC locks, and her cart waits in Held.
    await phoneSignIn(phone, 'E2E Cashier')
    await expect(pc).toHaveURL(/\/lock$/, { timeout: 30_000 })
    await expect(pc.getByText(/now on/i)).toBeVisible()
    await phone.getByRole('button', { name: 'Held' }).click()
    await expect(phone.getByRole('list', { name: 'Held sales' })).toContainText('Moved to another device')
    await signOutPC(pc) // its lock screen off Who's on now
    await pcCtx.close()
  })

  test('sells live: two items, cash, the receipt prints at the counter', async () => {
    const prints: string[] = []
    await phone.route(/\/api\/v1\/till\/sales\/\d+\/print/, async (r) => {
      if (r.request().url().includes('preview=1')) return r.continue() // drawing the picture isn't a print
      prints.push(r.request().url())
      await r.fulfill({ status: 204 })
    })
    await phone.getByRole('button', { name: 'Sell' }).click()
    await phone.getByLabel('Search or scan').fill('E2E Milk')
    const products = phone.getByRole('list', { name: 'Products' })
    await products.getByRole('button', { name: /E2E Milk/ }).first().click()
    await products.getByRole('button', { name: /E2E Milk/ }).first().click()
    await phone.getByRole('button', { name: 'Pay ›' }).click()
    await phone.getByRole('button', { name: 'Finish sale' }).click()
    // Ask before printing is on in the e2e shop: a dialog, never a toast.
    await phone.getByRole('dialog', { name: 'Print the receipt?' }).getByRole('button', { name: 'Print' }).click()
    await expect.poll(() => prints.length).toBe(1)
    const done = phone.getByRole('status').filter({ hasText: /Sale .* done/ })
    await expect(done).toBeVisible()
    const receipt = (await done.textContent())!.match(/Sale (\S+) done/)![1]

    await admin.goto(`/admin/sales?q=${receipt}`)
    await expect(admin.getByText(receipt).first()).toBeVisible()
    await phone.getByRole('button', { name: 'New sale' }).click()
  })

  test('sells offline from the copy, then the sale is sent and applied', async () => {
    await phoneCtx.setOffline(true)
    await phone.reload() // the app opens from the service worker's cache
    await expect(phone.getByRole('status').filter({ hasText: 'PC not reachable' }).first()).toBeVisible({ timeout: 30_000 })
    // Signing in again checks the PIN against the copy (no PC).
    await phone.getByRole('button', { name: 'E2E Cashier — menu' }).click()
    await phone.getByRole('menuitem', { name: 'Switch person' }).click()
    await phoneSignIn(phone, 'E2E Cashier')
    await phone.getByLabel('Search or scan').fill('E2E Milk')
    await phone.getByRole('list', { name: 'Products' }).getByRole('button', { name: /E2E Milk/ }).first().click()
    await phone.getByRole('button', { name: 'Pay ›' }).click()
    await phone.getByRole('button', { name: 'Finish sale' }).click()
    await expect(phone.getByText(/it will send when the PC is back/)).toBeVisible()
    await phone.getByRole('button', { name: 'New sale' }).click()
    await expect(phone.getByLabel('1 waiting')).toBeVisible()

    await phoneCtx.setOffline(false)
    await expect(phone.getByText('Drawer open')).toBeVisible({ timeout: 30_000 })
    const sends = await (await admin.request.get(`${API}/sends`)).json()
    const detail = await (await admin.request.get(`${API}/sends/${sends[0].id}`)).json()
    expect(detail.actions.map((a: { kind: string; status: string }) => `${a.kind}:${a.status}`)).toContain('sale:applied')
  })

  test('parity: a weight, Which price?, line and bill discounts, cash + card — the PC charges what the phone showed', async () => {
    // A product sold by the kg (e2e-till.sql has none).
    const cats = await (await admin.request.get('/api/v1/admin/categories')).json() as { id: number; name: string }[]
    const cat = cats.find((c) => c.name === 'E2E Goods')!.id
    const made = await admin.request.post('/api/v1/admin/products', { data: { name: 'E2E Rice Loose', categoryId: cat, unitId: 2, costPrice: '100', sellingPrice: '200', wholesalePrice: '', taxRate: '0' } })
    expect(made.ok()).toBe(true)

    await phone.getByRole('button', { name: 'Sell', exact: true }).click()
    const search = phone.getByLabel('Search or scan')
    const products = phone.getByRole('list', { name: 'Products' })
    await search.fill('E2E Rice Loose')
    await expect(products.getByRole('button', { name: /E2E Rice Loose/ }).first()).toBeVisible({ timeout: 30_000 }) // the copy refreshes
    await products.getByRole('button', { name: /E2E Rice Loose/ }).first().click()
    await search.fill('E2E Lot Soap')
    await products.getByRole('button', { name: /E2E Lot Soap/ }).first().click()
    await phone.getByRole('dialog', { name: 'Which price?' }).getByRole('button', { name: /120\.00/ }).click()

    // 1.25 kg of rice, Rs 10 off each kg; then 10% off the bill.
    await phone.getByRole('button', { name: /items? ·/ }).click()
    await phone.getByRole('button', { name: /Edit E2E Rice Loose/ }).click()
    const line = phone.getByRole('dialog', { name: 'E2E Rice Loose' })
    await line.getByRole('button', { name: 'Clear' }).click()
    for (const k of '1.25') await line.getByRole('button', { name: k, exact: true }).click()
    await line.getByRole('button', { name: 'Set quantity' }).click()
    await line.getByLabel('Discount', { exact: true }).fill('10')
    await line.getByRole('button', { name: 'Done' }).click()
    await phone.getByLabel('Bill discount', { exact: true }).fill('10')
    await phone.getByRole('group', { name: 'Bill discount type' }).getByRole('button', { name: '%' }).click()

    // (1.25 × 200 − 1.25 × 10) + 120 = 357.50, less 10% = 321.75
    await phone.getByRole('button', { name: 'Pay ›' }).click()
    await expect(phone.getByText('321.75').first()).toBeVisible()
    await phone.getByLabel('Amount tendered').fill('200')
    await phone.getByRole('button', { name: 'Add payment' }).click()
    await phone.getByRole('group', { name: 'Payment method' }).getByRole('button', { name: 'Card' }).click()
    await phone.getByRole('group', { name: 'Pay the exact amount' }).getByRole('button').click()
    await phone.getByRole('button', { name: 'Finish sale' }).click()
    await phone.getByRole('dialog', { name: 'Print the receipt?' }).getByRole('button', { name: 'Skip' }).click()
    const done = phone.getByRole('status').filter({ hasText: /Sale .* done/ })
    const receipt = (await done.textContent())!.match(/Sale (\S+) done/)![1]

    for (const method of ['cash', 'card']) {
      const rows = await (await admin.request.get(`/api/v1/admin/sales?q=${receipt}&method=${method}`)).json() as { receiptNo: string; total: string }[]
      expect(rows.find((r) => r.receiptNo === receipt)?.total).toBe('321.75')
    }
    await phone.getByRole('button', { name: 'New sale' }).click()
  })

  test('a weight sticker scans in offline from the copy (SALE-54)', async () => {
    const rice = (await (await admin.request.get('/api/v1/till/products?search=E2E%20Rice%20Loose')).json()).items[0] as { id: number }
    await phone.getByRole('button', { name: 'Sell', exact: true }).click()
    await phoneCtx.setOffline(true)
    await expect(phone.getByRole('status').filter({ hasText: 'PC not reachable' }).first()).toBeVisible({ timeout: 30_000 })
    await phone.getByLabel('Search or scan').fill(`98${String(rice.id).padStart(6, '0')}000000001250`)
    await phone.getByLabel('Search or scan').press('Enter')
    await phone.getByRole('button', { name: /items? ·/ }).click()
    await phone.getByRole('button', { name: /Edit E2E Rice Loose/ }).click()
    const line = phone.getByRole('dialog', { name: 'E2E Rice Loose' })
    await expect(line.getByLabel('Quantity')).toHaveValue('1.25')
    await line.getByRole('button', { name: 'Remove' }).click()
    await phoneCtx.setOffline(false)
    await expect(phone.getByText('Drawer open')).toBeVisible({ timeout: 30_000 })
  })

  test('the counter with the PC off: credit and a return go through the real routes when it is back', async () => {
    // Their own customer: other specs move E2E Credit's balance in a full run.
    const who = `Pocket Debtor ${Date.now() % 100000}`
    const made = await admin.request.post('/api/v1/till/customers', { data: { name: who, phone: `07${Date.now() % 100000000}`, creditLimit: '0' } })
    expect(made.ok(), await made.text()).toBe(true)
    const cust = (await made.json()).customer as { id: number }
    const list = async () => (await (await admin.request.get(`/api/v1/admin/customers?q=${encodeURIComponent(who)}`)).json()).items as { id: number; name: string; owed: string }[]
    expect((await admin.request.post(`/api/v1/admin/customers/${cust.id}/opening`, { data: { opening: '900', note: 'e2e' } })).ok()).toBe(true)

    // Wait until the phone's copy has the balance and its sales.
    await phone.getByRole('button', { name: 'Menu', exact: true }).click()
    await phone.getByRole('button', { name: 'Credit', exact: true }).click()
    await expect(phone.getByRole('button', { name: new RegExp(`${who}.*owes`) })).toBeVisible({ timeout: 90_000 })
    await phone.getByRole('button', { name: 'Back' }).click()

    await phoneCtx.setOffline(true)
    await expect(phone.getByRole('note')).toBeVisible({ timeout: 30_000 })

    await phone.getByRole('button', { name: 'Credit', exact: true }).click()
    await phone.getByRole('button', { name: new RegExp(`${who}.*owes`) }).click()
    await phone.getByLabel('Amount').fill('300')
    await phone.getByRole('button', { name: /Collect/ }).click()
    await expect(phone.getByRole('status').filter({ hasText: /sends when the PC is back/ })).toBeVisible()
    // What waits already shows on the phone.
    await expect(phone.getByRole('button', { name: new RegExp(`${who}.*600\\.00.*owes`) })).toBeVisible()
    await phone.getByRole('button', { name: 'Back' }).click()

    await phone.getByRole('button', { name: 'Returns', exact: true }).click()
    await phone.getByLabel('Find a sale').fill('E2E Milk')
    await phone.getByRole('button', { name: /^S-/ }).first().click()
    await phone.getByLabel('More E2E Milk').click()
    await phone.getByRole('button', { name: /Refund .* cash/ }).click()
    await expect(phone.getByRole('status').filter({ hasText: /Give back.*sends when the PC is back/ })).toBeVisible()
    await phone.getByRole('button', { name: 'Back' }).click()

    await phoneCtx.setOffline(false)
    await expect.poll(async () => {
      return Number((await list()).find((c) => c.name === who)!.owed)
    }, { timeout: 60_000 }).toBe(600)
    const sends = await (await admin.request.get(`${API}/sends`)).json() as { id: number }[]
    const details = await Promise.all(sends.slice(0, 5).map(async (x) => (await admin.request.get(`${API}/sends/${x.id}`)).json()))
    const calls = details.flatMap((d: { actions: { kind: string; status: string; label: string; note: string }[] }) => d.actions).filter((a) => a.kind === 'call')
    expect(calls.map((a) => `${a.status}:${a.label.split(':')[0]}`).sort()).toEqual(expect.arrayContaining([`applied:Credit from ${who}`]))
    expect(calls.some((a) => a.status === 'applied' && a.label.startsWith('Return on '))).toBe(true)
  })

  test('a sales person sends a ticket to the cashier on the phone, who sells it', async ({ browser }) => {
    await phone.getByRole('button', { name: 'Sell', exact: true }).click()
    await viaTicket(browser, phone, 'E2E Cashier', async (seller) => {
      await seller.getByLabel('Scan a barcode or search products').fill('E2E Milk')
      await seller.getByRole('button', { name: /E2E Milk/ }).first().click()
    })
    await phone.getByRole('button', { name: 'Pay ›' }).click()
    await phone.getByRole('button', { name: 'Finish sale' }).click()
    await phone.getByRole('dialog', { name: 'Print the receipt?' }).getByRole('button', { name: 'Skip' }).click()
    const done = phone.getByRole('status').filter({ hasText: /Sale .* done/ })
    const receipt = (await done.textContent())!.match(/Sale (\S+) done/)![1]
    const rows = await (await admin.request.get(`/api/v1/admin/sales?q=${receipt}`)).json() as { receiptNo: string; preparedBy?: string }[]
    expect(rows.find((r) => r.receiptNo === receipt)?.preparedBy).toBe('E2E Sales')
    await phone.getByRole('button', { name: 'New sale' }).click()
  })

  test('the cashier moves from the phone to a PC: the phone signs out, its cart waits in Held', async ({ browser }) => {
    await phone.getByRole('button', { name: 'Sell', exact: true }).click()
    await phone.getByLabel('Search or scan').fill('E2E Milk')
    await phone.getByRole('list', { name: 'Products' }).getByRole('button', { name: /E2E Milk/ }).first().click()
    const pcCtx = await browser.newContext()
    const pc = await pcCtx.newPage()
    await signInPC(pc, '0770000002')
    await expect(phone.getByText(/is now on/)).toBeVisible({ timeout: 30_000 })
    await expect.poll(async () => JSON.stringify(await (await pc.request.get('/api/v1/till/held')).json()), { timeout: 30_000 }).toContain('Moved to another device')
    await signOutPC(pc) // off Who's on now for the specs after this one
    await pcCtx.close()
  })
})
