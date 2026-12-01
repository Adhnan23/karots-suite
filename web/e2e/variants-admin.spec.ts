import { expect, test, type Page } from './fixtures'

// Product families in the back office (docs/rules/variants.md, VAR-1/2/5/14/20).
const tag = Date.now().toString(36).slice(-5)

async function signIn(page: Page) {
  await page.goto('/login')
  await page.getByLabel('Phone').fill('0770000003')
  await page.getByLabel('PIN').fill('1234')
  await page.getByRole('button', { name: /sign in/i }).click()
  await page.waitForURL(/\/(till|admin)/)
}
const toast = (page: Page, text: RegExp) => expect(page.locator('[data-sonner-toast]').filter({ hasText: text }).first()).toBeVisible()
async function firstCategory(page: Page): Promise<{ id: number; name: string }> {
  const cats = await (await page.request.get('/api/v1/admin/categories')).json()
  return (cats.items ?? cats)[0]
}

test('a new family with a parent\'s own values makes every variant, folded into one row', async ({ page }) => {
  await signIn(page)
  const cat = await firstCategory(page)
  await page.goto('/admin/products')
  await page.getByRole('button', { name: 'New family' }).click()
  await page.getByLabel('Family name').fill(`Case ${tag}`)
  await page.getByRole('button', { name: 'Category' }).click()
  await page.getByRole('dialog').last().getByText(cat.name, { exact: true }).first().click()
  await page.getByLabel('Selling').fill('1500')
  await page.getByLabel('Level 1 name').fill('Model')
  const models = page.getByLabel('Add to Model values')
  for (const v of ['S21', 'S22', 'iPhone 14']) { await models.fill(v); await models.press('Enter') }
  await page.getByRole('button', { name: 'Add level' }).click()
  await page.getByLabel('Level 2 name').fill('Colour')
  const colours = page.getByLabel('Add to Colour values')
  for (const v of ['Black', 'Blue']) { await colours.fill(v); await colours.press('Enter') }
  // VAR-2: the iPhone 14 has Black (ticked), not Blue (ticked off), and Gold of its own.
  await page.getByLabel('Own values at level 2').selectOption('iPhone 14')
  await page.getByRole('group', { name: 'iPhone 14 has' }).getByLabel('Blue').uncheck()
  const own = page.getByLabel('Add to Colour values for iPhone 14')
  await own.fill('Gold'); await own.press('Enter')
  await expect(page.getByText('6 variants', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: 'Make 6 variants' }).click()
  await toast(page, /6 variants made/)

  // VAR-20: one row, folded; a search opens it.
  await page.getByLabel('Search products').fill(`case ${tag}`)
  const table = page.getByRole('table', { name: 'Products' })
  await expect(table.getByRole('button', { name: new RegExp(`Case ${tag}`) })).toBeVisible()
  await expect(table.getByText('iPhone 14 · Gold')).toBeVisible()
  await expect(table.getByText('iPhone 14 · Black')).toBeVisible()
  await expect(table.getByText('iPhone 14 · Blue')).toHaveCount(0)

  // VAR-5: a variant's price is the family's until it gets its own.
  await table.getByText('S22 · Blue').click()
  await expect(page.getByText(`A variant of`)).toBeVisible()
  await expect(page.getByLabel('Selling')).toBeDisabled()
  await page.locator('label').filter({ hasText: 'Own price' }).click()
  await toast(page, /own price/)
})

test('Make a family from products: values guessed, a different price kept', async ({ page }) => {
  await signIn(page)
  const cat = await firstCategory(page)
  const units = await (await page.request.get('/api/v1/admin/units')).json()
  for (const [n, p] of [[`Tape${tag} Red`, '120'], [`Tape${tag} Gold`, '150']]) {
    await page.request.post('/api/v1/admin/products', { data: { name: n, categoryId: cat.id, unitId: (units.items ?? units)[0].id, sellingPrice: p, costPrice: '80' } })
  }
  await page.goto('/admin/products')
  await page.getByRole('button', { name: 'New family' }).click()
  await page.getByRole('button', { name: 'Make a family from them' }).click()
  for (const n of [`Tape${tag} Red`, `Tape${tag} Gold`]) {
    await page.getByRole('button', { name: 'Add a product' }).click()
    await page.getByLabel('Find a product').fill(n)
    await page.getByRole('list', { name: 'Products', exact: true }).getByRole('button').filter({ hasText: n }).first().click()
  }
  await page.getByLabel('Level 1 name').fill('Colour')
  await expect(page.getByLabel(`Tape${tag} Gold Colour`)).toHaveValue('Gold')
  await page.getByRole('button', { name: 'Check what changes' }).click()
  await expect(page.getByText('keeps its price')).toBeVisible()
  await page.getByRole('button', { name: 'Make the family' }).click()
  await toast(page, /2 variants/)
})

test('counter find: a family (or its barcode) opens to its variants (VAR-20)', async ({ page }) => {
  await signIn(page)
  const cat = await firstCategory(page)
  const units = await (await page.request.get('/api/v1/admin/units')).json()
  const code = `29${Date.now().toString().slice(-10)}`
  const res = await page.request.post('/api/v1/admin/families', { data: {
    name: `Tape ${tag}`, categoryId: cat.id, unitId: (units.items ?? units)[0].id, sellingPrice: '200', barcode: code,
    levels: [{ name: 'Colour', values: ['Red', 'Blue'] }],
  } })
  expect(res.ok()).toBe(true)
  await page.goto('/till/labels')
  const find = page.getByLabel('Find a product')
  await find.fill(`tape ${tag}`)
  const list = page.getByRole('listbox', { name: 'Products' })
  await list.getByRole('button', { name: new RegExp(`Tape ${tag}.*family`) }).click()
  await expect(list.getByText(`Which Tape ${tag}?`)).toBeVisible()
  await expect(list.getByRole('button', { name: /^Red/ })).toBeVisible()
  await list.getByRole('button', { name: /^Blue/ }).click()
  await expect(list.getByRole("option", { selected: true })).toContainText("Blue")
  // The maker's one barcode for every colour: scanning it asks which one.
  await find.fill(code)
  await find.press('Enter')
  await expect(list.getByText(`Which Tape ${tag}?`)).toBeVisible()
  // A label for the whole family: its own barcode, its name, its price.
  await list.getByRole('button', { name: 'The whole family' }).click()
  await expect(page.getByLabel('Barcode', { exact: true })).toHaveValue(code)
  await expect(page.getByLabel('First text', { exact: true })).toHaveValue(`Tape ${tag}`)
  await find.press('Escape')
  await expect(list.getByText(`Which Tape ${tag}?`)).toHaveCount(0)

  // The back office's Barcode labels: the family's heading has the same choice.
  await page.goto('/admin/labels')
  await page.getByText('From a product — search or scan').click()
  await page.getByLabel('Find a product').fill(`tape ${tag}`)
  await page.getByRole('listitem').filter({ hasText: `Tape ${tag}` }).getByRole('button', { name: 'The whole family' }).click()
  await expect(page.getByLabel('Barcode', { exact: true })).toHaveValue(code)
  await expect(page.getByLabel('Second text', { exact: true })).toHaveValue(/200\.00/)
})
