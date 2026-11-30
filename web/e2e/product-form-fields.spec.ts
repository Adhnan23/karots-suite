import { expect, test, type Page } from './fixtures'

// FORM-1/2/4: the admin hides Wholesale and sets a default tax; a new product starts at it with
// Wholesale gone; a product holding a wholesale price still shows it. The shop's setting is
// put back after, so the worker's other specs see the plain form.
test.describe.configure({ mode: 'serial' })
const tag = Date.now().toString(36).slice(-5)
const plain = { hidden: [], defaults: { taxRate: '', supplierId: 0, reorderAuto: true, reorderLevel: 0, trackSerial: false, warrantyMonths: 0, notForSale: false } }

async function admin(page: Page) {
  await page.goto('/login')
  await page.getByLabel('Phone').fill('0770000001') // E2E Admin
  await page.getByLabel('PIN').fill('1234')
  await page.getByRole('button', { name: /sign in/i }).click()
  await page.waitForURL(/\/(till|admin)/)
  await page.goto('/admin/products')
  await page.waitForLoadState('networkidle')
}
const toast = (page: Page, text: RegExp) => expect(page.locator('[data-sonner-toast]').filter({ hasText: text }).first()).toBeVisible()

test.afterEach(async ({ page }) => {
  await page.request.put('/api/v1/admin/product-form', { data: plain })
})

test('fields to show: hidden, defaults, and a filled field still shows', async ({ page }) => {
  await admin(page)
  await page.request.put('/api/v1/admin/product-form', { data: plain }) // a fresh shop hides the picture box
  // A product with a wholesale price, made while every field shows.
  await page.getByRole('button', { name: /New product/ }).click()
  await page.getByLabel('Name').first().fill(`Bulk tape ${tag}`)
  await page.getByRole('button', { name: 'Category' }).click()
  await page.getByLabel('Search categories').fill('E2E Goods')
  await page.getByLabel('Search categories').press('Enter')
  await page.getByLabel('Selling').fill('100')
  await page.getByLabel('Wholesale').fill('90')
  await expect(page.getByText('Every field shown')).toBeVisible()
  // The admin hides Wholesale and sets tax 18 % for new products.
  await page.getByRole('button', { name: 'Fields to show' }).click()
  await page.getByText('Wholesale price', { exact: true }).click()
  await page.getByLabel('Default tax').fill('18')
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await toast(page, /Product form saved/)
  await page.getByRole('button', { name: 'Add product' }).click()
  await toast(page, /Product added/)

  // A new product: no Wholesale, tax already 18.
  await page.getByRole('button', { name: /New product/ }).click()
  await expect(page.getByLabel('Wholesale')).toHaveCount(0)
  await expect(page.getByLabel('Tax')).toHaveValue('18')
  await expect(page.getByText('1 field hidden')).toBeVisible()
  await page.keyboard.press('Escape')

  // The product holding a wholesale price shows it anyway (FORM-4).
  await page.getByLabel('Search products').fill(`Bulk tape ${tag}`)
  await page.getByRole('button', { name: new RegExp(`^Bulk tape ${tag}`) }).first().click()
  await expect(page.getByLabel('Wholesale')).toHaveValue('90.00')
  await expect(page.getByText('Every field shown')).toBeVisible()
})
