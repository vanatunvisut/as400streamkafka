import { type Page, type Locator, expect } from '@playwright/test';

/**
 * Page Object Model for Connections Page
 */
export class ConnectionsPage {
	readonly page: Page;
	readonly addSourceButton: Locator;
	readonly addTargetButton: Locator;
	readonly sourcesList: Locator;
	readonly targetsList: Locator;
	readonly modal: Locator;
	readonly modalTitle: Locator;
	readonly saveButton: Locator;
	readonly cancelButton: Locator;
	readonly deleteButton: Locator;
	readonly testConnectionButton: Locator;
	readonly successToast: Locator;
	readonly errorToast: Locator;

	// Form fields
	readonly nameInput: Locator;
	readonly hostInput: Locator;
	readonly portInput: Locator;
	readonly libraryInput: Locator;
	readonly databaseInput: Locator;
	readonly schemaInput: Locator;
	readonly usernameInput: Locator;
	readonly passwordInput: Locator;
	readonly dbTypeSelect: Locator;

	constructor(page: Page) {
		this.page = page;
		this.addSourceButton = page.locator('button:has-text("Add Source")').or(page.locator('[data-testid="add-source-button"]'));
		this.addTargetButton = page.locator('button:has-text("Add Target")').or(page.locator('[data-testid="add-target-button"]'));
		this.sourcesList = page.locator('[data-testid="sources-list"]').or(page.locator('h2:has-text("Source Connections")').locator('..').locator('..'));
		this.targetsList = page.locator('[data-testid="targets-list"]').or(page.locator('h2:has-text("Target Connections")').locator('..').locator('..'));
		this.modal = page.locator('[role="dialog"]').or(page.locator('.modal'));
		this.modalTitle = this.modal.locator('h2, h3').first();
		this.saveButton = this.modal.locator('button:has-text("Save")').or(this.modal.locator('button:has-text("Create")'));
		this.cancelButton = this.modal.locator('button:has-text("Cancel")');
		this.deleteButton = page.locator('button:has-text("Delete")').or(page.locator('[data-testid="delete-button"]'));
		this.testConnectionButton = page.locator('button:has-text("Test Connection")').or(page.locator('[data-testid="test-connection-button"]'));
		this.successToast = page.locator('[data-testid="toast-success"]').or(page.locator('.sonner-toast-success'));
		this.errorToast = page.locator('[data-testid="toast-error"]').or(page.locator('.sonner-toast-error'));

		// Form fields
		this.nameInput = page.locator('#name').or(page.locator('input[name="name"]'));
		this.hostInput = page.locator('#host').or(page.locator('input[name="host"]'));
		this.portInput = page.locator('#port').or(page.locator('input[name="port"]'));
		this.libraryInput = page.locator('#library').or(page.locator('input[name="library"]'));
		this.databaseInput = page.locator('#database').or(page.locator('input[name="database"]'));
		this.schemaInput = page.locator('#schema').or(page.locator('input[name="schema"]'));
		this.usernameInput = page.locator('#username').or(page.locator('input[name="username"]'));
		this.passwordInput = page.locator('#password').or(page.locator('input[name="password"]'));
		this.dbTypeSelect = page.locator('#db_type').or(page.locator('select[name="db_type"]'));
	}

	async goto() {
		await this.page.goto('/connections');
	}

	async clickAddSource() {
		await this.addSourceButton.click();
		await expect(this.modal).toBeVisible();
	}

	async clickAddTarget() {
		await this.addTargetButton.click();
		await expect(this.modal).toBeVisible();
	}

	async fillSourceForm(data: {
		name: string;
		host: string;
		port?: number;
		library: string;
		username: string;
		password: string;
	}) {
		await this.nameInput.fill(data.name);
		await this.hostInput.fill(data.host);
		if (data.port) {
			await this.portInput.fill(data.port.toString());
		}
		await this.libraryInput.fill(data.library);
		await this.usernameInput.fill(data.username);
		await this.passwordInput.fill(data.password);
	}

	async fillTargetForm(data: {
		name: string;
		db_type: string;
		host: string;
		port?: number;
		database: string;
		schema?: string;
		username: string;
		password: string;
	}) {
		await this.nameInput.fill(data.name);
		await this.dbTypeSelect.selectOption(data.db_type);
		await this.hostInput.fill(data.host);
		if (data.port) {
			await this.portInput.fill(data.port.toString());
		}
		await this.databaseInput.fill(data.database);
		if (data.schema) {
			await this.schemaInput.fill(data.schema);
		}
		await this.usernameInput.fill(data.username);
		await this.passwordInput.fill(data.password);
	}

	async clickSave() {
		await this.saveButton.click();
	}

	async clickCancel() {
		await this.cancelButton.click();
		await expect(this.modal).not.toBeVisible();
	}

	async clickTestConnection() {
		await this.testConnectionButton.click();
	}

	async expectSuccess(message?: string) {
		await expect(this.successToast).toBeVisible({ timeout: 5000 });
		if (message) {
			await expect(this.successToast).toContainText(message);
		}
	}

	async expectError(message?: string) {
		await expect(this.errorToast).toBeVisible({ timeout: 5000 });
		if (message) {
			await expect(this.errorToast).toContainText(message);
		}
	}

	async expectSourceInList(name: string) {
		const source = this.sourcesList.locator(`text=${name}`);
		await expect(source).toBeVisible();
	}

	async expectTargetInList(name: string) {
		const target = this.targetsList.locator(`text=${name}`);
		await expect(target).toBeVisible();
	}

	async deleteSource(name: string) {
		const sourceRow = this.sourcesList.locator(`tr:has-text("${name}")`).or(
			this.sourcesList.locator(`div:has-text("${name}")`)
		);
		await sourceRow.hover();
		const deleteBtn = sourceRow.locator(this.deleteButton).or(
			sourceRow.locator('button[aria-label*="Delete"]')
		);
		await deleteBtn.click();

		// Confirm deletion if modal appears
		const confirmButton = this.page.locator('button:has-text("Delete")').last();
		if (await confirmButton.isVisible()) {
			await confirmButton.click();
		}

		await expect(sourceRow).not.toBeVisible({ timeout: 5000 });
	}

	async deleteTarget(name: string) {
		const targetRow = this.targetsList.locator(`tr:has-text("${name}")`).or(
			this.targetsList.locator(`div:has-text("${name}")`)
		);
		await targetRow.hover();
		const deleteBtn = targetRow.locator(this.deleteButton).or(
			targetRow.locator('button[aria-label*="Delete"]')
		);
		await deleteBtn.click();

		// Confirm deletion if modal appears
		const confirmButton = this.page.locator('button:has-text("Delete")').last();
		if (await confirmButton.isVisible()) {
			await confirmButton.click();
		}

		await expect(targetRow).not.toBeVisible({ timeout: 5000 });
	}
}
