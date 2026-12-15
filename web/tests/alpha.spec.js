import { test, expect } from '@playwright/test';

for (const width of [320, 390, 768, 1440]) {
  test(`viajar, comprar y recargar a ${width} px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 760 });
    const connected = process.env.SNF_TEST_SERVER === '1';
    const enter = page.getByRole('button', { name: connected ? 'Jugar en el servidor' : 'Salir al muelle' });
    const route = page.getByRole('button', { name: /Rescatar un farol/ });
    const profile = page.getByLabel('Ficha de invitado');
    const light = page.getByRole('button', { name: /Mejorar luz/ });
    const fit = async () => expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);

    await page.goto('/');
    await fit();
    await enter.click();
    await expect(profile).toContainText('Sellos: 0');
    await fit();
    await route.click();
    await expect(page.getByRole('heading', { name: 'En la bruma' })).toBeVisible();
    await fit();
    await page.getByRole('button', { name: 'Ver final' }).click();
    await expect(page.getByText(/^Sellos: [13]$/)).toBeVisible();
    await fit();
    await page.getByRole('button', { name: 'Volver al muelle' }).click();
    const before = Number((await profile.innerText()).match(/Sellos: (\d+)/)[1]);
    await light.click();
    await expect(profile).toContainText('Luz: 1');
    await expect(profile).toContainText(`Sellos: ${before - 1}`);
    await fit();

    await page.reload();
    await enter.click();
    await expect(profile).toContainText('Luz: 1');
    await expect(profile).toContainText(`Sellos: ${before - 1}`);
    await fit();
  });
}

test('el resultado se anuncia una vez y el foco vuelve al encargo', async ({ page }) => {
  await page.goto('/');
  const live = page.locator('#announcement');
  await expect(live).toHaveAttribute('role', 'status');
  await expect(live).toBeEmpty();
  await live.evaluate(node => {
    window.announcements = [];
    new MutationObserver(() => {
      if (node.textContent) window.announcements.push(node.textContent);
    }).observe(node, { childList: true });
  });
  await page.getByRole('button', { name: 'Salir al muelle' }).click();
  const route = page.getByRole('button', { name: /Rescatar un farol/ });
  await route.click();
  await page.getByRole('button', { name: 'Ver final' }).click();
  await expect(live).toContainText(/Recibes [13] sellos?/);
  await page.keyboard.press('Escape');
  await expect(route).toBeFocused();
  expect(await page.evaluate(() => window.announcements)).toHaveLength(1);
});

test('la preferencia de movimiento reducido muestra el resultado directamente', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.goto('/');
  await page.getByRole('button', { name: 'Salir al muelle' }).click();
  await page.getByRole('button', { name: /Rescatar un farol/ }).click();
  await expect(page.getByRole('button', { name: 'Volver al muelle' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Siguiente' })).toHaveCount(0);
});
