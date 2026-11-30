import { expect, test } from '@playwright/test'

test('login page shows brand and credentials form', async ({ page }) => {
  await page.goto('/login')
  await expect(page.getByText('聚合平台')).toBeVisible()
  await expect(page.getByLabel('用户名')).toBeVisible()
  await expect(page.getByLabel('密码')).toBeVisible()
  await expect(page.locator('form button[type="submit"]')).toBeVisible()
})
