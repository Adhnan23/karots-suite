import { expect, freshProduct, slipAsked, test, type Page } from './fixtures'

// Food (plugin, built in for Playwright). Serial: one drawer, one kitchen.
test.describe.configure({ mode: 'serial' })

const tag = Date.now().toString().slice(-6)
const flour = `Food Flour ${tag}`
const barotta = `Food Barotta ${tag}`

async function login(page: Page, phone: string, to: string) {
  await page.goto('/login')
  await page.getByLabel('Phone').fill(phone)
  await page.getByLabel('PIN').fill('1234')
  await page.getByRole('button', { name: /sign in/i }).click()
  await page.waitForURL(/\/(till|admin)/)
  await page.goto(to)
  await page.waitForLoadState('networkidle')
}

async function openTill(page: Page) {
  const dlg = page.getByRole('dialog', { name: 'Open the till' })
  await expect(dlg.or(page.getByRole('button', { name: /^Till open/ }))).toBeVisible()
  if (await dlg.isVisible()) {
    await dlg.getByLabel(/Count of .*500\.00/).fill('2')
    await dlg.getByRole('button', { name: 'Open the till' }).click()
    await expect(dlg).toBeHidden()
    const skip = page.getByRole('button', { name: 'Skip' })
    await skip.waitFor({ state: 'visible', timeout: 1500 }).then(() => skip.click()).catch(() => undefined)
  }
}

// SHOTS=<gate> saves each screen in four palettes / modes (and admin at 360 px) for the UI gate.
async function shots(page: Page, name: string, phone = false) {
  if (!process.env.SHOTS) return
  const take = async (suffix: string) => {
    for (const [skin, mode] of [['studio', 'light'], ['studio', 'dark'], ['night', 'dark'], ['bazaar', 'light']]) {
      await page.evaluate(([s, m]) => { document.documentElement.dataset.palette = s; document.documentElement.dataset.theme = m }, [skin, mode])
      await page.waitForTimeout(600) // colours ease between palettes
      await page.screenshot({ path: `shots/${process.env.SHOTS}/food-${name}${suffix}-${skin}-${mode}.png`, fullPage: true })
    }
  }
  await take('')
  if (phone) {
    const size = page.viewportSize()!
    await page.setViewportSize({ width: 360, height: 800 })
    await take('-360')
    await page.setViewportSize(size)
  }
}

const storeQty = async (page: Page) => {
  const k = await (await page.request.get('/api/v1/x/food/kitchen')).json() as { ingredients: { name: string; stock: string }[] }
  return Number(k.ingredients.find((i) => i.name === flour)?.stock)
}

test('admin sets up the kitchen: freezes the flour and makes the Market supplier', async ({ page }) => {
  await login(page, '0770000001', '/admin')
  const id = await freshProduct(page, flour) // cost 40
  await page.request.post('/api/v1/admin/stock/adjust', { data: { productId: id, newQuantity: '10', note: 'e2e', batchId: 0 } })
  const cat = (await (await page.request.get('/api/v1/admin/categories')).json()).find((c: { name: string }) => c.name === 'E2E Goods')
  const dish = (await (await page.request.post('/api/v1/admin/services', { data: { name: barotta, categoryId: cat.id, unitId: 1, sellingPrice: '60' } })).json()).id
  await page.request.post(`/api/v1/admin/products/${dish}/recipe`, { data: { components: [{ productId: id, amount: '0.1', mode: 'per' }], costs: [] } })

  await page.getByRole('button', { name: 'Apps' }).click()
  await page.getByRole('link', { name: /Food/ }).click()
  await page.getByRole('button', { name: 'Kitchen setup' }).click()
  await expect(page.getByRole('listitem').filter({ hasText: flour })).toBeVisible()
  await shots(page, 'setup', true)
  await page.getByRole('listitem').filter({ hasText: flour }).getByRole('button', { name: 'Set up' }).click()
  await expect(page.getByRole('listitem').filter({ hasText: flour })).toHaveCount(0)
  const make = page.getByRole('button', { name: 'Make it' })
  if (await make.isVisible()) await make.click() // once per shop
  await expect(page.getByText('Till → Kitchen buy: small buys go to the Market, paid now. Bigger suppliers are picked there too, on credit if you like.')).toBeVisible()
})

test('the cashier sends 2 to the kitchen, then market-buys 1 straight to the kitchen', async ({ page }) => {
  await login(page, '0770000005', '/till') // the receiver: may take in deliveries
  await openTill(page)
  // SALE-57: an ingredient set up in Kitchen setup is never offered on Sell.
  await page.getByLabel('Scan a barcode or search products').fill(flour)
  await expect(page.getByText(`Results for “${flour}”`)).toBeVisible()
  await expect(page.getByRole('button', { name: new RegExp(`^${flour}`) })).toHaveCount(0)
  await page.goto('/till/x/food-kitchen')
  await page.getByRole('button', { name: new RegExp(flour) }).click()
  await page.getByLabel('Quantity to the kitchen').fill('2')
  await shots(page, 'to-kitchen')
  await page.getByRole('button', { name: 'Send to the kitchen' }).click()
  await expect(page.getByText(`2 pcs ${flour} went to the kitchen`)).toBeVisible()
  expect(await storeQty(page)).toBe(8)

  await page.goto('/till/x/food-market')
  await expect(page.getByLabel('Straight to the kitchen')).toHaveCount(0) // simple: always straight to the kitchen
  await page.getByLabel('Add a product').fill(flour)
  await page.getByRole('button', { name: new RegExp(`^${flour}`) }).click() // the search hit, not "add it as new"
  await page.getByLabel(`Cost of ${flour}`).fill('40')
  await expect(page.getByText('Paid now: Rs. 40.00')).toBeVisible() // the Market is never owed
  await expect(page.getByLabel('Pay now')).toHaveCount(0)
  await shots(page, 'market-buy')
  await page.getByRole('button', { name: /^Receive Rs\. 40\.00 of stock/ }).click()
  await slipAsked(page, /Received Rs\. 40\.00 of stock · paid Rs\. 40\.00/)
  expect(await storeQty(page)).toBe(8) // straight to the kitchen: the store is unchanged

  // From a real supplier: on credit, still straight to the kitchen.
  const from = page.getByLabel('Bought from')
  await from.selectOption({ index: (await from.locator('option').allTextContents()).findIndex((t) => !t.startsWith('Market')) })
  await page.getByLabel('Add a product').fill(flour)
  await page.getByRole('button', { name: new RegExp(`^${flour}`) }).click()
  await page.getByLabel(`Cost of ${flour}`).fill('40')
  await page.getByRole('button', { name: /^Receive Rs\. 40\.00 of stock/ }).click()
  await expect(page.getByText(/Received Rs\. 40\.00 of stock on credit/)).toBeVisible() // no money moved: no slip
  expect(await storeQty(page)).toBe(8)
  await page.request.post('/api/v1/till/drawer/close', { data: { breakdown: {}, destLockerId: 0 } })
})

test('a sales person has no Kitchen buy (FOOD-1)', async ({ page }) => {
  await login(page, '0770000004', '/till')
  await expect(page.locator('a[href="/till/x/food-market"]')).toHaveCount(0)
})

test("admin reads this week's food cost, counts what's left, then switches on the recipe check", async ({ page }) => {
  // Suggestions need three closed past weeks (Go battle tests cover them); the shots show the card with sample data.
  if (process.env.SHOTS) {
    await page.route('**/api/v1/x/food/suggestions', (r) => r.fulfill({ json: {
      suggestions: [{ componentId: 1, name: flour, unit: 'kg', ratio: '1.1167', ratios: ['1.1200', '1.1000', '1.1300'],
        recipes: [{ productId: 2, name: barotta, yield: false, before: '0.05', after: '0.055835' }, { productId: 3, name: 'Rotti', yield: false, before: '0.08', after: '0.089336' }] }],
      creep: [{ recipeId: 3, componentId: 4, recipe: 'Kottu', component: 'Chicken', first: '0.1', now: '0.125' }],
    } }))
  }
  await login(page, '0770000001', '/admin/x/food')
  const kpis = page.getByRole('region', { name: 'The kitchen this period' })
  for (const k of ['Spent on the kitchen', 'Food sales', 'Food cost', 'Profit']) await expect(kpis.getByText(k, { exact: true })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Recipe check' })).toHaveCount(0) // simple: no recipe check
  await shots(page, 'overview', true)

  await page.getByRole('button', { name: "Count what's left" }).click()
  await page.getByLabel(`Left of ${flour}`).fill('1')
  await shots(page, 'count')
  await page.getByRole('button', { name: 'Save the count' }).click()
  await expect(page.getByText(/What's left on .* is kept/)).toBeVisible()

  await page.getByRole('button', { name: 'Kitchen setup' }).click()
  const detailed = page.getByRole('switch', { name: /^Detailed kitchen/ })
  await page.locator('label').filter({ hasText: 'Detailed kitchen' }).click() // the switch itself is drawn, not shown
  await expect(detailed).toBeChecked()
  await page.getByRole('button', { name: 'Overview' }).click()
  const row = page.getByRole('table', { name: 'Ingredients' }).getByRole('row').filter({ hasText: flour })
  await expect(row).toContainText('4 pcs') // 2 sent + 1 market buy + 1 on credit
  await shots(page, 'review', true)
})

test('admin makes a dish in the Menu, with a new ingredient, then swaps the flour and back', async ({ page }) => {
  await login(page, '0770000001', '/admin/x/food/menu')
  await page.getByRole('button', { name: 'New dish' }).click()
  await page.getByLabel('Dish name').fill(`Food Kottu ${tag}`)
  await page.getByLabel('Dish price').fill('500')
  await page.getByRole('button', { name: 'Add an ingredient' }).click()
  await page.getByLabel('Ingredient', { exact: true }).last().fill(flour)
  await page.getByRole('option', { name: new RegExp(flour) }).first().click()
  await page.getByLabel(`Amount of ${flour}`).fill('2') // pcs: the e2e flour's unit
  await page.getByRole('button', { name: 'Add an ingredient' }).click()
  await page.getByLabel('Ingredient', { exact: true }).last().fill(`Food Cheese ${tag}`)
  await page.getByRole('option', { name: /New ingredient/ }).click()
  await page.getByLabel(`Unit of Food Cheese ${tag}`).selectOption({ label: 'Piece (pcs)' })
  await page.getByLabel(`Cost of Food Cheese ${tag}`).fill('50')
  await page.getByLabel(`Amount of Food Cheese ${tag}`).fill('1')
  await expect(page.getByText('Cost a plate Rs. 130.00')).toBeVisible() // 2 × 40 + 1 × 50
  await shots(page, 'dish', true)
  await page.getByRole('button', { name: 'Save dish' }).click()
  const row = page.getByRole('table', { name: 'Dishes' }).getByRole('row').filter({ hasText: `Food Kottu ${tag}` })
  await expect(row).toContainText('Rs. 130.00')
  await expect(row).toContainText('Rs. 370.00')

  await page.getByRole('button', { name: 'Swap an ingredient' }).click()
  await page.getByLabel('Ingredient to replace').selectOption({ label: flour })
  await page.getByLabel('Ingredient to use').selectOption({ label: `Food Cheese ${tag} (pcs)` })
  await shots(page, 'swap')
  await page.getByRole('button', { name: 'Swap', exact: true }).click()
  const swapped = page.getByRole('region', { name: 'Swapped ingredients' })
  await expect(swapped).toContainText(`Food Cheese ${tag} in place of ${flour}`)
  await expect(row).toContainText(`Food Cheese ${tag} 3 pcs`) // its own 1 + the flour's 2
  await shots(page, 'menu', true)
  await swapped.getByRole('button', { name: 'Swap back' }).click()
  await expect(row).toContainText(`${flour} 2 pcs`)
})
