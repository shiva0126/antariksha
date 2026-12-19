import { test, expect } from '@playwright/test';

test('legal pages are public and the strict security policy breaks nothing', async ({ page, baseURL }) => {
  const violations: string[] = [];
  page.on('console', m => { if (/Content Security Policy|Refused to/i.test(m.text())) violations.push(m.text()); });
  // Signed out: the sign-in page links to the legal pages.
  await page.goto('/');
  await expect(page.getByRole('navigation', { name: 'Legal' })).toBeVisible();
  for (const [link, heading] of [['Privacy', 'Privacy policy'], ['Terms', 'Terms of use'], ['Disclaimer', 'Disclaimer'], ['Grievances', 'Grievances']]) {
    await page.goto('/');
    await page.getByRole('navigation', { name: 'Legal' }).getByRole('link', { name: link }).click();
    await expect(page.getByRole('heading', { level: 1, name: heading })).toBeVisible();
  }
  await expect(page.locator('[data-grievance-name]').first()).not.toBeEmpty();
  // Public panchang pages need no account.
  await page.goto('/');
  await page.getByRole('navigation', { name: 'Free without an account' }).getByRole('link', { name: 'Panchang today' }).click();
  await page.getByRole('link', { name: /Bengaluru panchang today/ }).click();
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Bengaluru panchang');
  await expect(page.locator('table')).toContainText('Rahu kaal');
  const res = await page.request.get('/legal/privacy.html');
  expect(res.headers()['content-security-policy']).toContain("frame-ancestors 'none'");
  // Signed in: the app's main sections load under the same policy.
  const headers = { Origin: baseURL! };
  expect((await page.request.post('/api/auth/register', { headers, data: { email: `legal_${Date.now()}@example.com`, password: 'legal-browser-password', birth_date: '1996-05-14', birth_time: '10:15', consent: true } })).status()).toBe(201);
  try {
    for (const p of ['/#kundali', '/#panchang', '/#matching', '/#matrimony', '/#me/privacy']) {
      await page.goto(p);
      await page.waitForLoadState('networkidle');
    }
    expect(violations).toEqual([]);
  } finally {
    await page.request.delete('/api/me', { headers });
  }
});
