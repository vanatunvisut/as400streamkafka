import { type Page, type Locator, expect } from '@playwright/test';

/**
 * Page Object Model for Table Mappings Page
 */
export class MappingsPage {
	readonly page: Page;
	readonly createMappingButton: Locator;
	readonly mappingsTable: Locator;
	readonly modal: Locator;
	readonly saveButton: Locator;
	readonly cancelButton: Locator;
	readonly deleteButton: Locator;
	readonly successToast: Locator;
	readonly errorToast: Locator;

	// Form fields
	readonly nameInput: Locator;
	readonly sourceConnectionSelect: Locator;
	readonly targetConnectionSelect: Locator;
	readonly sourceTableSelect: Locator;
	readonly targetTableInput: Locator;
	readonly isActiveCheckbox: Locator;
	readonly columnMappingsSection: Locator;

	constructor(page: Page) {
		this.page = page;
		this.createMappingButton = page.locator('button:has-text("Create Mapping")').or(page.locator('[data-testid="create-mapping-button"]'));
		this.mappingsTable = page.locator('[data-testid="mappings-table"]').or(page.locator('table').first());
		this.modal = page.locator('[role="dialog"]').or(page.locator('.modal'));
		this.saveButton = this.modal.locator('button:has-text("Save")').or(this.modal.locator('button:has-text("Create")'));
		this.cancelButton = this.modal.locator('button:has-text("Cancel")');
		this.deleteButton = page.locator('button:has-text("Delete")').or(page.locator('[data-testid="delete-button"]'));
		this.successToast = page.locator('[data-testid="toast-success"]').or(page.locator('.sonner-toast-success'));
		this.errorToast = page.locator('[data-testid="toast-error"]').or(page.locator('.sonner-toast-error'));

		// Form fields
		this.nameInput = page.locator('#name').or(page.locator('input[name="name"]'));
		this.sourceConnectionSelect = page.locator('#source_connection_id').or(page.locator('select[name="source_connection_id"]'));
		this.targetConnectionSelect = page.locator('#target_connection_id').or(page.locator('select[name="target_connection_id"]'));
		this.sourceTableSelect = page.locator('#source_table').or(page.locator('select[name="source_table"]'));
		this.targetTableInput = page.locator('#target_table').or(page.locator('input[name="target_table"]'));
		this.isActiveCheckbox = page.locator('#is_active').or(page.locator('input[name="is_active"]'));
		this.columnMappingsSection = page.locator('[data-testid="column-mappings"]');
	}

	async goto() {
		await this.page.goto('/mappings');
	}

	async clickCreateMapping() {
		await this.createMappingButton.click();
		await expect(this.modal).toBeVisible();
	}

	async fillMappingForm(data: {
		name: string;
		sourceConnectionId: string;
		targetConnectionId: string;
		sourceTable: string;
		targetTable: string;
		isActive?: boolean;
	}) {
		await this.nameInput.fill(data.name);
		await this.sourceConnectionSelect.selectOption(data.sourceConnectionId);

		// Wait for source tables to load
		await this.page.waitForTimeout(500);

		await this.targetConnectionSelect.selectOption(data.targetConnectionId);
		await this.sourceTableSelect.selectOption(data.sourceTable);
		await this.targetTableInput.fill(data.targetTable);

		if (data.isActive !== undefined) {
			const isChecked = await this.isActiveCheckbox.isChecked();
			if (isChecked !== data.isActive) {
				await this.isActiveCheckbox.click();
			}
		}
	}

	async clickSave() {
		await this.saveButton.click();
	}

	async clickCancel() {
		await this.cancelButton.click();
		await expect(this.modal).not.toBeVisible();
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

	async expectMappingInTable(name: string) {
		const row = this.mappingsTable.locator(`tr:has-text("${name}")`);
		await expect(row).toBeVisible();
	}

	async expectMappingActive(name: string, isActive: boolean) {
		const row = this.mappingsTable.locator(`tr:has-text("${name}")`);
		await expect(row).toBeVisible();

		if (isActive) {
			await expect(row.locator('text=Active')).toBeVisible();
		} else {
			await expect(row.locator('text=Inactive')).toBeVisible();
		}
	}

	async toggleMappingStatus(name: string) {
		const row = this.mappingsTable.locator(`tr:has-text("${name}")`);
		const toggleButton = row.locator('button').filter({ hasText: /Activate|Deactivate/ });
		await toggleButton.click();
		await this.page.waitForTimeout(500);
	}

	async openMapping(name: string) {
		const row = this.mappingsTable.locator(`tr:has-text("${name}")`);
		await row.click();
	}

	async deleteMapping(name: string) {
		const row = this.mappingsTable.locator(`tr:has-text("${name}")`);
		await row.hover();
		const deleteBtn = row.locator(this.deleteButton).or(
			row.locator('button[aria-label*="Delete"]')
		);
		await deleteBtn.click();

		// Confirm deletion
		const confirmButton = this.page.locator('button:has-text("Delete")').last();
		if (await confirmButton.isVisible()) {
			await confirmButton.click();
		}

		await expect(row).not.toBeVisible({ timeout: 5000 });
	}

	async expectColumnMappings(count?: number) {
		await expect(this.columnMappingsSection).toBeVisible();
		if (count !== undefined) {
			const rows = this.columnMappingsSection.locator('tr').filter({ hasText: /COLUMN|column/ });
			await expect(rows).toHaveCount(count);
		}
	}

	async verifyColumnMapping(sourceColumn: string, targetColumn: string) {
		const mapping = this.columnMappingsSection.locator(`tr:has-text("${sourceColumn}")`);
		await expect(mapping).toBeVisible();
		await expect(mapping).toContainText(targetColumn);
	}
}
