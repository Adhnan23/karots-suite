import { expect, test, type Page } from './fixtures'

// DRAW-21 / DRAW-22: a blind cashier sells, moves cash and closes without ever
// being shown what the drawer should hold. Its own cashier each run.
test.setTimeout(90_000)

const MILK = '4790000000011' // Rs 100, plenty

async function signIn(page: Page, phone: string) {
  await page.goto('/login')
  await page.getByLabel('Phone').fill(phone)
  await page.getByLabel('PIN').fill('1234')
  await page.getByRole('button', { name: /sign in/i }).click()
  await page.waitForURL(/\/(till|admin)/)
}

async function skipSlip(page: Page) {
  const skip = page.getByRole('button', { name: 'Skip' })
  await skip.waitFor({ state: 'visible', timeout: 1500 }).then(() => skip.click()).catch(() => undefined)
}

test('a blind cashier sees no expected cash on the till, Pay, a withdrawal or the close', async ({ page, browser }) => {
  await signIn(page, '0770000001')
  const phone = `072${String(Date.now()).slice(-7)}`
  const res = await page.request.post('/api/v1/admin/users', { data: { name: `Blind ${phone.slice(-4)}`, phone, role: 'cashier', pin: '1234', receiptPrinter: '', blindClose: true } })
  expect(res.ok(), await res.text()).toBeTruthy()

  const ctx = await browser.newContext()
  const cashier = await ctx.newPage()
  await signIn(cashier, phone)
  await cashier.request.post('/api/v1/till/drawer/open', { data: { breakdown: { '500': 2 }, sourceLockerId: 0 } })
  await cashier.goto('/till')

  // The drawer pill: open, no amount.
  const pill = cashier.getByRole('button', { name: 'Till open', exact: true })
  await expect(pill).toBeVisible()
  await expect(pill).not.toContainText(/\d/)

  // Pay with a note: change to give, never "In drawer".
  const search = cashier.getByLabel('Scan a barcode or search products')
  await search.fill(MILK)
  await search.press('Enter')
  await cashier.keyboard.press('F10')
  await cashier.keyboard.type('500')
  await cashier.keyboard.press('Enter')
  await expect(cashier.getByText('Change to give')).toBeVisible()
  await expect(cashier.getByText(/In drawer/)).toHaveCount(0)
  await cashier.getByLabel('Amount tendered').press('Enter')
  const done = cashier.getByRole('dialog', { name: /complete/ })
  await expect(done).toContainText(/400\.00/)
  await cashier.keyboard.press('Enter')
  await expect(done).toBeHidden()

  // Withdraw: no "In the drawer now".
  await cashier.getByRole('button', { name: /Withdraw/ }).first().click()
  const w = cashier.getByRole('dialog', { name: /Withdraw cash/ })
  await expect(w).toBeVisible()
  await expect(w).not.toContainText('In the drawer now')
  await w.getByRole('button', { name: 'Cancel' }).click()

  // Close: no expected; afterwards no over / short (the shop's switch is off).
  await cashier.getByRole('button', { name: 'Close till' }).click()
  const close = cashier.getByRole('dialog', { name: 'Close the till' })
  await expect(close).not.toContainText('Expected')
  await close.getByLabel(/Count of .*500\.00/).fill('2')
  await close.getByRole('button', { name: /Close & reconcile/ }).click()
  const closed = cashier.getByRole('dialog', { name: 'Till closed' })
  await expect(closed).toContainText('Counted')
  await expect(closed).not.toContainText('Over / short')
  await expect(closed).not.toContainText('Expected')
  await expect(closed).not.toContainText('Cash sales')
  await skipSlip(cashier)
  await ctx.close()
})
