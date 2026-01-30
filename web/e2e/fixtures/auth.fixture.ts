import { test as base, expect } from '@playwright/test';

/**
 * Authentication fixture for E2E tests
 *
 * Provides authenticated test context by logging in before tests
 * and storing the session state.
 */

export interface AuthFixture {
	authenticatedPage: typeof base;
}

/**
 * Default test credentials
 */
export const TEST_USER = {
	email: 'admin@400stream.local',
	password: 'admin123',
	name: 'Admin User',
	role: 'admin'
};

/**
 * Extended test with authenticated context
 */
export const test = base.extend<AuthFixture>({
	authenticatedPage: async ({ page }, use) => {
		// Navigate to login page
		await page.goto('/login');

		// Fill in credentials
		await page.fill('#email', TEST_USER.email);
		await page.fill('#password', TEST_USER.password);

		// Click sign in button
		await page.click('button[type="submit"]');

		// Wait for successful login (redirects to dashboard)
		await expect(page).toHaveURL('/', { timeout: 10000 });

		// Verify we're authenticated by checking for sidebar
		await expect(page.locator('nav')).toBeVisible();

		// Use the authenticated page
		await use(base);
	},
});

/**
 * Helper function to login manually in tests
 */
export async function login(page: any, email: string = TEST_USER.email, password: string = TEST_USER.password) {
	await page.goto('/login');
	await page.fill('#email', email);
	await page.fill('#password', password);
	await page.click('button[type="submit"]');
	await expect(page).toHaveURL('/', { timeout: 10000 });
}

/**
 * Helper function to logout
 */
export async function logout(page: any) {
	// Click user menu button (assuming it exists in header)
	const userMenu = page.locator('[data-testid="user-menu"]').or(page.locator('button:has-text("Admin")'));
	await userMenu.click();

	// Click logout option
	const logoutButton = page.locator('[data-testid="logout-button"]').or(page.locator('button:has-text("Logout")'));
	await logoutButton.click();

	// Verify we're back at login
	await expect(page).toHaveURL('/login', { timeout: 5000 });
}

export { expect };
