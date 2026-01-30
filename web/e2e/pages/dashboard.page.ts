import { type Page, type Locator, expect } from '@playwright/test';

/**
 * Page Object Model for Dashboard Page
 */
export class DashboardPage {
	readonly page: Page;
	readonly sidebar: Locator;
	readonly header: Locator;
	readonly pageTitle: Locator;
	readonly quickStartCard: Locator;
	readonly statsCards: Locator;
	readonly wizardSteps: Locator;

	// Navigation links
	readonly sourcesLink: Locator;
	readonly targetsLink: Locator;
	readonly mappingsLink: Locator;
	readonly cdcLink: Locator;
	readonly initialLoadLink: Locator;

	constructor(page: Page) {
		this.page = page;
		this.sidebar = page.locator('nav');
		this.header = page.locator('header');
		this.pageTitle = page.locator('h1, h2').first();
		this.quickStartCard = page.locator('text=Quick Start Guide').locator('..');
		this.statsCards = page.locator('[data-testid="stats-card"]').or(page.locator('.rounded-lg.border').first());
		this.wizardSteps = page.locator('[data-testid="wizard-step"]');

		// Navigation
		this.sourcesLink = page.locator('a[href*="connections"], a:has-text("Connections")').first();
		this.targetsLink = page.locator('a[href*="connections"], a:has-text("Connections")').first();
		this.mappingsLink = page.locator('a[href*="mappings"], a:has-text("Mappings")');
		this.cdcLink = page.locator('a[href*="cdc"], a:has-text("CDC")');
		this.initialLoadLink = page.locator('a[href*="initial-load"], a:has-text("Initial Load")');
	}

	async goto() {
		await this.page.goto('/');
	}

	async expectVisible() {
		await expect(this.sidebar).toBeVisible();
		await expect(this.header).toBeVisible();
	}

	async expectPageTitle(title: string) {
		await expect(this.pageTitle).toContainText(title);
	}

	async navigateToConnections() {
		await this.sourcesLink.click();
		await expect(this.page).toHaveURL(/.*connections/);
	}

	async navigateToMappings() {
		await this.mappingsLink.click();
		await expect(this.page).toHaveURL(/.*mappings/);
	}

	async navigateToCDC() {
		await this.cdcLink.click();
		await expect(this.page).toHaveURL(/.*cdc/);
	}

	async navigateToInitialLoad() {
		await this.initialLoadLink.click();
		await expect(this.page).toHaveURL(/.*initial-load/);
	}

	async expectQuickStartGuide() {
		await expect(this.quickStartCard).toBeVisible();
	}

	async expectWizardSteps(count?: number) {
		if (count) {
			await expect(this.wizardSteps).toHaveCount(count);
		} else {
			await expect(this.wizardSteps.first()).toBeVisible();
		}
	}
}
