import { test, expect } from '@playwright/test';
test('la entrada cabe y funciona a 320 px', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 568 });
  await page.goto('/');
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  const button = page.getByRole('button', { name: 'Salir al muelle' });
  await expect(button).toBeInViewport();
  await button.click();
  await expect(page.getByRole('heading', { name: 'El muelle', exact: true })).toBeVisible();
  await expect(page.getByLabel('Ficha de invitado')).toContainText('Ánimo: 12 · Sellos: 0 · Rango: 1');
});

test('dos encargos muestran riesgo y se eligen con teclado', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: 'Salir al muelle' }).click();
  await expect(page.getByRole('button', { name: /Rescatar un farol.*Riesgo bajo/ })).toBeVisible();
  const boya = page.getByRole('button', { name: /Perseguir una boya.*Riesgo alto/ });
  await boya.focus(); await page.keyboard.press('Enter');
  await expect(page.getByText('Intercambio 1', { exact: false })).toBeVisible();
});

test('leer o saltar la bitácora da el mismo saldo', async ({ browser }) => {
  async function run(skip) {
    const context = await browser.newContext();
    const page = await context.newPage();
    await page.addInitScript(() => { Math.random = () => 0.123; });
    await page.goto('/'); await page.getByRole('button', { name: 'Salir al muelle' }).click();
    await page.getByRole('button', { name: /Rescatar un farol/ }).click();
    if (skip) { if (await page.getByRole('button', { name: 'Ver final' }).count()) await page.getByRole('button', { name: 'Ver final' }).click(); }
    else while (await page.getByRole('button', { name: 'Siguiente' }).count()) await page.getByRole('button', { name: 'Siguiente' }).click();
    const balance = await page.getByText(/Sellos:/).textContent(); await context.close(); return balance;
  }
  expect(await run(true)).toBe(await run(false));
});

test('dos viajes distintos conservan la mejora sin recargar', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: 'Salir al muelle' }).click();
  await page.getByRole('button', { name: /Rescatar un farol/ }).click();
  if (await page.getByRole('button', { name: 'Ver final' }).count()) await page.getByRole('button', { name: 'Ver final' }).click();
  await page.getByRole('button', { name: 'Volver al muelle' }).click();
  await page.getByRole('button', { name: /Mejorar luz/ }).click();
  await expect(page.getByText('Luz: 1')).toBeVisible();
  await page.getByRole('button', { name: /Perseguir una boya/ }).click();
  if (await page.getByRole('button', { name: 'Ver final' }).count()) await page.getByRole('button', { name: 'Ver final' }).click();
  await page.getByRole('button', { name: 'Volver al muelle' }).click();
  await expect(page.getByText('Luz: 1')).toBeVisible();
});

test('el cobro persiste al recargar sin duplicarse', async ({ page }) => {
  await page.goto('/'); await page.getByRole('button', { name: 'Salir al muelle' }).click();
  await page.getByRole('button', { name: /Rescatar un farol/ }).click();
  if (await page.getByRole('button', { name: 'Ver final' }).count()) await page.getByRole('button', { name: 'Ver final' }).click();
  const before = await page.evaluate(() => JSON.parse(localStorage.getItem('snf-demo-v1')));
  expect(before.version).toBe(1); expect(before.guest.movements).toHaveLength(1);
  await page.reload(); await page.getByRole('button', { name: 'Salir al muelle' }).click();
  await expect(page.getByLabel('Ficha de invitado')).toContainText(`Sellos: ${before.guest.sellos}`);
  expect(await page.evaluate(() => JSON.parse(localStorage.getItem('snf-demo-v1')).guest.movements)).toEqual(before.guest.movements);
});

for (const width of [320, 360, 390, 768, 1280, 1440]) {
  test(`recorrido local completo sin desbordamiento a ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: width < 500 ? 640 : 800 });
    const start = Date.now();
    const fits = async () => expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await page.goto('/'); await expect(page.getByText('Demo local · partida independiente')).toBeVisible(); await fits();
    await page.getByRole('button', { name: 'Salir al muelle' }).click(); await fits();
    await page.getByRole('button', { name: /Rescatar un farol/ }).click(); await fits();
    if (await page.getByRole('button', { name: 'Ver final' }).count()) await page.getByRole('button', { name: 'Ver final' }).click();
    await page.getByRole('button', { name: 'Volver al muelle' }).click();
    await page.getByRole('button', { name: /Mejorar luz/ }).click();
    await page.getByRole('button', { name: /Perseguir una boya/ }).click();
    if (await page.getByRole('button', { name: 'Ver final' }).count()) await page.getByRole('button', { name: 'Ver final' }).click();
    await page.getByRole('button', { name: 'Volver al muelle' }).click(); await expect(page.getByText('Luz: 1')).toBeVisible(); await fits();
    expect(Date.now() - start).toBeLessThan(60000);
  });
}

test('un fallo del modo conectado conserva el saldo y permite reintentar', async ({ page }) => {
  const profile = { animo: 12, sellos: 3, rango: 1, light: 0, revision: 1 };
  await page.route('**/api/v1/guests', route => route.fulfill({ json: profile }));
  let attempts = 0;
  await page.route('**/api/v1/trips', route => {
    attempts++;
    if (attempts === 1) return route.abort();
    return route.fulfill({ json: { events: ['Intercambio 1'], won: true, reward: 3, profile: { ...profile, sellos: 6 } } });
  });
  await page.goto('/');
  await page.getByRole('button', { name: 'Jugar en el servidor' }).click();
  await page.getByRole('button', { name: /Rescatar un farol/ }).click();
  const retry = page.getByRole('button', { name: 'Reintentar' });
  await expect(retry).toBeVisible();
  await expect(page.getByLabel('Ficha de invitado')).toContainText('Sellos: 3');
  await retry.click();
  await expect(page.getByText('Sellos: 6')).toBeVisible();
  expect(attempts).toBe(2);
});

test('recargar tras perder la respuesta reutiliza la misma clave', async ({ page }) => {
  const initial = { animo: 12, sellos: 0, rango: 1, light: 0, revision: 0 };
  const profile = { ...initial, sellos: 3, revision: 1 };
  const keys = [];
  const real = process.env.SNF_TEST_SERVER === '1';
  if (!real) {
    await page.route('**/api/v1/guests', route => route.fulfill({ json: initial }));
    await page.route('**/api/v1/me', route => route.fulfill({ json: profile }));
  }
  await page.route('**/api/v1/trips', async route => {
    keys.push(route.request().headers()['idempotency-key']);
    const result = real ? await route.fetch() : undefined;
    if (result) expect(result.ok()).toBe(true);
    if (keys.length === 1) return route.abort();
    return result ? route.fulfill({ response: result }) : route.fulfill({
      json: { events: ['Intercambio 1'], won: true, reward: 3, profile }
    });
  });
  await page.goto('/');
  const enter = page.getByRole('button', { name: 'Jugar en el servidor' });
  await enter.click();
  await page.getByRole('button', { name: /Rescatar un farol/ }).click();
  await expect(page.getByRole('button', { name: 'Reintentar' })).toBeVisible();
  await page.reload();
  await enter.click();
  const next = page.getByRole('button', { name: 'Ver final' });
  if (await next.isVisible()) await next.click();
  else {
    await expect(page.getByRole('heading', { name: 'En la bruma' })).toBeVisible();
    if (await next.isVisible()) await next.click();
  }
  await expect(page.getByText(/^Sellos: [13]$/)).toBeVisible();
  expect(keys[0]).toBeTruthy();
  expect(keys).toEqual([keys[0], keys[0]]);
  if (real) {
    const me = await page.request.get('/api/v1/me');
    expect((await me.json()).revision).toBe(1);
  }
  expect(await page.evaluate(() => sessionStorage.getItem('snf-pending-action-v1'))).toBeNull();
});
