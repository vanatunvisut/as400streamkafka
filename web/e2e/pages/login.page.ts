import { type Page, type Locator, expect } from '@playwright/test';

/**
 * Page Object Model for Login Page
 */
export class LoginPage {
	readonly page: Page;
	readonly emailInput: Locator;
	readonly passwordInput: Locator;
	readonly submitButton: Locator;
	readonly errorMessage: Locator;
	readonly infoMessage: Locator;

	constructor(page: Page) {
		this.page = page;
		this.emailInput = page.locator('#email');
		this.passwordInput = page.locator('#password');
		this.submitButton = page.locator('button[type="submit"]');
		this.errorMessage = page.locator('div.text-destructive');
		this.infoMessage = page.locator('div.text-blue-600, div.text-blue-400');
	}

	async goto() {
		await this.page.goto('/login');
	}

	async login(email: string, password: string) {
		await this.emailInput.fill(email);
		await this.passwordInput.fill(password);
		await this.submitButton.click();
	}

	async expectError(message?: string) {
		await expect(this.errorMessage).toBeVisible();
		if (message) {
			await expect(this.errorMessage).toContainText(message);
		}
	}

	async expectInfo(message?: string) {
		await expect(this.infoMessage).toBeVisible();
		if (message) {
			await expect(this.infoMessage).toContainText(message);
		}
	}

	async expectLoading() {
		await expect(this.submitButton).toBeDisabled();
		await expect(this.page.locator('text=Signing in...')).toBeVisible();
	}

	async expectRedirectToDashboard() {
		await expect(this.page).toHaveURL('/', { timeout: 10000 });
	}
}
