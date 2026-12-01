import { expect, test, type Page } from './fixtures'

// Appearance → Receipt style (spec 2026-10-21): the system user picks one of eleven
// Image-mode styles with a live preview; the saved one is what prints next.
test.describe.configure({ mode: 'serial' })

const MILK = '4790000000011'

async function asSystem(page: Page) {
  await page.goto('/login')
  await page.getByLabel('Phone').fill('0000000001')
  await page.getByLabel('PIN').fill(process.env.POS_SYSTEM_PIN ?? '2273')
  await page.getByRole('button', { name: /sign in/i }).click()
  await page.waitForURL(/\/admin/)
}

async function asManager(page: Page) {
  await page.goto('/login')
  await page.getByLabel('Phone').fill('0770000003')
  await page.getByLabel('PIN').fill('1234')
  await page.getByRole('button', { name: /sign in/i }).click()
  await page.waitForURL(/\/(till|admin)/)
  const st = await (await page.request.get('/api/v1/till/drawer')).json()
  if (!st.summary.session) await page.request.post('/api/v1/till/drawer/open', { data: { breakdown: { '500': 4 }, sourceLockerId: 0 } })
}

async function autoPrint(page: Page) {
  const s = (await (await page.request.get('/api/v1/admin/settings')).json()).settings
  expect((await page.request.put('/api/v1/admin/settings', { data: { ...s, askToPrint: false } })).ok()).toBe(true)
}

async function setStyle(page: Page, receiptStyle: string) {
  const a = await (await page.request.get('/api/v1/system/appearance')).json()
  expect((await page.request.put('/api/v1/system/appearance', { data: { ...a, receiptStyle } })).ok()).toBe(true)
}

/** One auto-printed cash sale; returns the picture the printer got. */
async function printedSale(page: Page): Promise<number[]> {
  let body: number[] | null = null
  await page.route(/\/api\/v1\/.*\/print(\?.*)?$/, async (route) => {
    const req = route.request()
    if (req.method() !== 'POST' || req.url().includes('preview=1') || req.url().includes('data=1')) return route.continue()
    body = Array.from(req.postDataBuffer() ?? [])
    await route.fulfill({ status: 204 })
  })
  await page.goto('/till')
  const search = page.getByLabel('Scan a barcode or search products')
  await search.fill(MILK)
  await search.press('Enter')
  await expect(page.getByRole('region', { name: 'Cart' }).getByLabel('Quantity of E2E Milk')).toHaveValue('1')
  await page.keyboard.press('F10')
  await page.keyboard.type('500')
  await page.keyboard.press('Enter')
  await page.getByLabel('Amount tendered').press('Enter')
  await expect.poll(() => body).not.toBeNull()
  await page.unroute(/\/api\/v1\/.*\/print(\?.*)?$/)
  return body!
}

test.afterAll(async ({ browser }) => {
  const page = await browser.newPage()
  await asSystem(page)
  await setStyle(page, 'classic')
  await page.close()
  const m = await browser.newPage()
  await asManager(m)
  const s = (await (await m.request.get('/api/v1/admin/settings')).json()).settings
  await m.request.put('/api/v1/admin/settings', { data: { ...s, askToPrint: true } })
  await m.close()
})

test('pick a style with a live preview; the next print uses it', async ({ page, browser }) => {
  test.setTimeout(60_000) // eleven style pictures, a preview and two printed sales: past 30 s on a busy full run
  const m = await browser.newPage()
  await asManager(m)
  await autoPrint(m)
  const before = await printedSale(m)

  await asSystem(page)
  await setStyle(page, 'classic')
  await page.goto('/admin/system/appearance')
  await page.locator('summary', { hasText: 'Receipt style' }).click() // starts closed
  const styles = page.getByRole('group', { name: 'Receipt style' })
  for (const name of ['Classic', 'Bold', 'Minimal', 'Ticket', 'Poster', 'Grid', 'Stamp', 'Elegant', 'Cards', 'Sections', 'Compact'])
    await expect(styles.getByRole('img', { name })).toBeVisible()

  const preview = page.getByRole('img', { name: 'Receipt preview' })
  await expect(preview).toBeVisible()
  const first = await preview.getAttribute('src')
  await styles.getByRole('button', { name: /Ticket/ }).click()
  await expect(preview).not.toHaveAttribute('src', first!)

  await page.getByRole('group', { name: 'Slip' }).getByRole('button', { name: 'Refund' }).click()
  await page.getByRole('group', { name: 'Roll width' }).getByRole('button', { name: '58 mm' }).click()
  await expect.poll(() => preview.evaluate((i: HTMLImageElement) => i.complete && i.naturalWidth)).toBe(384)

  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Saved')).toBeVisible()
  expect((await (await page.request.get('/api/v1/till/config')).json()).receiptStyle).toBe('ticket')

  const after = await printedSale(m)
  expect(after).not.toEqual(before)
  await m.close()
})

test('a style can be printed from its preview, on a printer picked there', async ({ page }) => {
  await asSystem(page)
  await page.goto('/admin/system/appearance')
  await page.locator('summary', { hasText: 'Receipt style' }).click() // starts closed
  await page.locator('summary', { hasText: 'Label styles' }).click()
  const sent: { url: string; type: string }[] = []
  await page.route(/\/api\/v1\/system\/print\//, async (route) => {
    sent.push({ url: route.request().url(), type: route.request().headers()['content-type'] })
    await route.fulfill({ status: 204 })
  })
  for (const [what, path] of [['receipt', 'print/slip'], ['label', 'print/label']] as const) {
    await expect(page.getByLabel(`Printer for this ${what}`)).toBeVisible()
    const button = page.locator('section', { has: page.getByLabel(`Printer for this ${what}`) }).getByRole('button', { name: 'Print this' })
    await expect(button).toBeEnabled({ timeout: 15_000 })
    await button.click()
    await expect.poll(() => sent.some((s) => s.url.includes(path) && s.type === 'image/png')).toBe(true)
    // A network printer can't be listed: it's typed, and only then can it print.
    await page.getByLabel(`Printer for this ${what}`).selectOption('network')
    await expect(button).toBeDisabled()
    await page.getByLabel(`Network address for this ${what}`).fill('192.168.1.50:9100')
    await button.click()
    await expect.poll(() => sent.some((s) => s.url.includes(path) && s.url.includes(encodeURIComponent('tcp://192.168.1.50:9100')))).toBe(true)
  }
  await page.screenshot({ path: 'shots/appearance-try-print/both.png', fullPage: true })
})

// The till zooms itself to fit a smaller screen (lib/autofit). A slip must be measured at the
// size it's drawn, or "TOTAL" wraps inside its box and lines stack ("TOTA / L", on a real PC).
test('every receipt style draws the same picture on a zoomed till', async ({ page, browser }) => {
  test.setTimeout(240_000)
  await asSystem(page)
  // Narrow on purpose: the till only zooms on a screen too small for it.
  const m = await browser.newPage({ viewport: { width: 900, height: 720 } })
  await asManager(m)
  await autoPrint(m)
  await printedSale(m)
  const draw = async (noZoom: boolean) => {
    await m.goto('/till/receipts')
    if (noZoom) await m.addStyleTag({ content: 'html { zoom: 1 !important }' })
    await m.getByRole('button', { name: /^S-\d+/ }).first().click()
    const img = m.getByRole('img', { name: 'Receipt preview' })
    await expect.poll(() => img.evaluate((i: HTMLImageElement) => i.complete && i.naturalWidth)).toBe(576)
    await m.waitForTimeout(300)
    // The ink on each row of the picture, and the zoom it was drawn under.
    return img.evaluate((i: HTMLImageElement) => {
      const c = document.createElement('canvas')
      c.width = i.naturalWidth
      c.height = i.naturalHeight
      const x = c.getContext('2d')!
      x.drawImage(i, 0, 0)
      const px = x.getImageData(0, 0, c.width, c.height).data
      const rows = new Array<number>(c.height).fill(0)
      for (let n = 0; n < px.length; n += 4) if (px[n] < 128) rows[Math.floor(n / 4 / c.width)]++
      return { rows, zoom: parseFloat(getComputedStyle(document.documentElement).zoom) }
    })
  }
  for (const style of ['classic', 'bold', 'minimal', 'ticket', 'poster', 'grid', 'stamp', 'elegant', 'cards', 'sections', 'compact']) {
    await setStyle(page, style)
    const plain = await draw(true)
    const zoomed = await draw(false)
    expect(plain.zoom, 'forced off').toBe(1)
    expect(zoomed.zoom, 'the till zooms itself').toBeLessThan(1)
    const ink = plain.rows.reduce((a, b) => a + b, 0)
    const moved = plain.rows.reduce((a, n, y) => a + Math.abs(n - (zoomed.rows[y] ?? 0)), 0)
    expect.soft(moved / ink, `${style} on a zoomed till`).toBeLessThan(0.01)
  }
  await m.close()
})
