import { test, expect } from '@playwright/test';
test('la entrada cabe y funciona a 320 px', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 568 });
  await page.goto('/');
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  const button = page.getByRole('button', { name: 'Salir al muelle' });
  await expect(button).toBeInViewport();
  await button.click();
  await expect(page.getByRole('heading', { name: 'El muelle' })).toBeVisible();
  await expect(page.getByLabel('Ficha de invitado')).toContainText('Ánimo: 12 · Sellos: 0 · Rango: 1');
});
