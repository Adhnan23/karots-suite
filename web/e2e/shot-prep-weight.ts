import type { Page } from './fixtures'

/** A kg product in two batches (different price and expiry), for weight-label shots; returns its name. */
export async function weightProduct(page: Page): Promise<string> {
  const cats = await (await page.request.get('/api/v1/admin/categories')).json()
  const name = `Red Rice Kekulu ${Date.now().toString(36).slice(-4)}`
  const res = await page.request.post('/api/v1/admin/products', { data: {
    name, nameLocal: '', barcode: '', categoryId: cats.find((c: { name: string }) => c.name === 'E2E Goods')!.id, unitId: 2,
    costPrice: '180', sellingPrice: '220', wholesalePrice: '', taxRate: '', reorderLevel: 0, trackSerial: false, warrantyMonths: 0, supplierId: 0, repriceStock: false, dupSourceName: '',
  } })
  if (!res.ok()) throw new Error(await res.text())
  const { id } = await res.json()
  for (const [quantity, sellingPrice, expiry] of [['12.5', '220', '2027-03-12'], ['8', '240', '2027-05-01']])
    await page.request.post('/api/v1/admin/inventory/intake/restock', { data: { productId: id, quantity, costPrice: '', sellingPrice, wholesalePrice: '', scanned: '', batchId: 0, expiry, supplierId: 0 } })
  return name
}

// SHOTS_PATH=/admin/labels SHOTS_PREP=weightLabel
export const weightPrep: Record<string, (page: Page) => Promise<void>> = {
  async weightLabel(page) {
    const name = await weightProduct(page)
    await page.reload()
    await page.getByRole('button', { name: /From a product/ }).click()
    await page.getByRole('dialog').getByRole('textbox').first().fill(name)
    await page.getByRole('dialog').getByText(name).first().click()
    await page.getByRole('button', { name: 'Weight label' }).click()
    await page.getByLabel('Weight (kg)').fill('1.25')
    await page.waitForTimeout(500)
  },
}
