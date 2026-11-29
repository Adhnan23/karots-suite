import { test, type Page } from './fixtures'
import { weightProduct } from './shot-prep-weight'

// UI-gate screenshots for Weigh & print (/weigh), not a behaviour test.
//   SHOTS=weigh bunx playwright test e2e/weigh-shots.spec.ts
// Output: web/shots/<gate>/weigh-<state>-<palette>-<mode>-<width>.png
const gate = process.env.SHOTS
test.skip(!gate, 'set SHOTS=<gate> to take UI-gate screenshots')
test.describe.configure({ mode: 'serial' })

async function login(page: Page, phone: string, pin: string) {
  await page.goto('/login')
  await page.getByLabel('Phone').fill(phone)
  await page.getByLabel('PIN').fill(pin)
  await page.getByRole('button', { name: /sign in/i }).click()
  await page.waitForURL(/\/(admin|till)/)
}

for (const [palette, mode] of [['studio', 'light'], ['night', 'dark'], ['bazaar', 'light']]) {
  for (const width of [360, 768]) {
    test(`${palette} ${mode} ${width}`, async ({ page }) => {
      await page.setViewportSize({ width, height: width < 768 ? 780 : 1024 })
      await login(page, '0000000001', process.env.POS_SYSTEM_PIN ?? '2273')
      const cur = await (await page.request.get('/api/v1/system/appearance')).json()
      await page.request.put('/api/v1/system/appearance', { data: { ...cur, palette } })
      await page.context().clearCookies()
      await login(page, '0770000001', '1234')
      const name = await weightProduct(page)
      await page.context().clearCookies()
      await page.addInitScript((m) => localStorage.setItem('ks-mode', m), mode)
      await page.goto('/weigh').catch(() => page.goto('/weigh')) // a palette change may still be reloading the page
      await page.getByLabel('Phone').fill('0770000004')
      await page.getByLabel('PIN').fill('1234')
      await page.screenshot({ path: `shots/${gate}/weigh-signin-${palette}-${mode}-${width}.png` })
      await page.getByRole('button', { name: 'Sign in' }).click()
      await page.getByLabel('Find an item').fill(name)
      await page.getByRole('button', { name: new RegExp(name) }).click()
      await page.getByLabel('Weight (kg)').fill('1.25')
      await page.getByRole('button', { name: /^Print/ }).click()
      await page.getByRole('list', { name: 'Printed just now' }).waitFor()
      await page.getByLabel('Weight (kg)').fill('0.75')
      await page.waitForTimeout(500)
      await page.screenshot({ path: `shots/${gate}/weigh-bench-${palette}-${mode}-${width}.png`, fullPage: true })
    })
  }
}
