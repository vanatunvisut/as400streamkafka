/**
 * Connection CRUD Integration Tests
 *
 * End-to-end tests for managing source connections.
 */

import { describe, it, expect, beforeEach, vi } from 'vitest';
import { api } from '$lib/utils/api';
import {
	mockConnectionEndpoints,
	createMockSourceConnection,
	sourceConnectionFixtures
} from '../utils';

// Mock $app/environment
vi.mock('$app/environment', () => ({
	browser: true
}));

describe('Connection CRUD Integration', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		localStorage.clear();
		localStorage.setItem('access_token', 'test-token');
	});

	describe('Read Operations', () => {
		it('should fetch all source connections', async () => {
			mockConnectionEndpoints({
				sources: sourceConnectionFixtures.slice(0, 2)
			});

			const response = await api.get<any>('/sources');

			expect(response.data).toHaveLength(2);
			expect(response.total).toBe(2);
			expect(response.data[0].name).toBe('AS400 Production');
			expect(response.data[1].name).toBe('AS400 Staging');
		});

		it('should handle empty connection lists', async () => {
			mockConnectionEndpoints({
				sources: []
			});

			const sourcesResponse = await api.get<any>('/sources');

			expect(sourcesResponse.data).toHaveLength(0);
		});

		it('should include connection metadata', async () => {
			const testSource = createMockSourceConnection({
				status: 'online',
				last_health_check: '2024-01-20T12:00:00Z'
			});

			mockConnectionEndpoints({ sources: [testSource] });

			const response = await api.get<any>('/sources');

			expect(response.data[0]).toHaveProperty('id');
			expect(response.data[0]).toHaveProperty('created_at');
			expect(response.data[0]).toHaveProperty('updated_at');
			expect(response.data[0]).toHaveProperty('status');
			expect(response.data[0].status).toBe('online');
		});
	});

	describe('Create Operations', () => {
		it('should create new source connection', async () => {
			mockConnectionEndpoints();

			const newSource = {
				name: 'New AS400',
				host: 'new-as400.example.com',
				port: 8471,
				library: 'NEWLIB',
				username: 'newuser',
				password: 'newpass123'
			};

			const response = await api.post<any>('/sources', newSource);

			expect(response.data).toHaveProperty('id');
			expect(response.data.name).toBe(newSource.name);
			expect(response.data.host).toBe(newSource.host);
		});

		it('should handle validation errors on create', async () => {
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 400,
				json: async () => ({
					error: 'Name is required',
					code: 'VALIDATION_ERROR'
				}),
			} as any)) as any;

			try {
				await api.post('/sources', {
					host: 'incomplete.example.com'
				});
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(400);
				expect(error.message).toContain('Name is required');
			}
		});
	});

	describe('Update Operations', () => {
		it('should update source connection', async () => {
			mockConnectionEndpoints();

			const updates = {
				name: 'Updated AS400',
				host: 'updated.example.com',
				port: 8471,
				library: 'UPDLIB',
				username: 'upduser',
				password: 'updpass123'
			};

			const response = await api.put<any>('/sources/source-1', updates);

			expect(response.data.message).toContain('Updated successfully');
		});

		it('should update connection without changing password', async () => {
			mockConnectionEndpoints();

			const updates = {
				name: 'Name Change Only',
				host: 'same.example.com',
				port: 8471,
				library: 'SAMELIB',
				username: 'sameuser'
				// password intentionally omitted
			};

			const response = await api.put<any>('/sources/source-1', updates);

			expect(response.data.message).toContain('Updated successfully');
		});

		it('should handle non-existent connection on update', async () => {
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 404,
				json: async () => ({
					error: 'Connection not found'
				}),
			} as any)) as any;

			try {
				await api.put('/sources/non-existent-id', { name: 'Test' });
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(404);
			}
		});
	});

	describe('Delete Operations', () => {
		it('should delete source connection', async () => {
			mockConnectionEndpoints();

			const response = await api.delete<any>('/sources/source-1');

			expect(response.data.message).toContain('Deleted successfully');
		});

		it('should handle deleting non-existent connection', async () => {
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 404,
				json: async () => ({
					error: 'Connection not found'
				}),
			} as any)) as any;

			try {
				await api.delete('/sources/non-existent-id');
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(404);
			}
		});

		it('should prevent deletion of connection in use', async () => {
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 409,
				json: async () => ({
					error: 'Connection is in use by active streams',
					code: 'CONFLICT'
				}),
			} as any)) as any;

			try {
				await api.delete('/sources/source-in-use');
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(409);
				expect(error.message).toContain('in use');
			}
		});
	});

	describe('Test Connection Operations', () => {
		it('should test source connection successfully', async () => {
			mockConnectionEndpoints({ testSuccess: true });

			const response = await api.post<any>('/sources/source-1/test');

			expect(response.data.message).toContain('successful');
		});

		it('should handle failed connection test', async () => {
			mockConnectionEndpoints({ testSuccess: false });

			try {
				await api.post('/sources/source-1/test');
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(500);
				expect(error.message).toContain('failed');
			}
		});

		it('should handle timeout during connection test', async () => {
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 504,
				json: async () => ({
					error: 'Connection timeout',
					code: 'TIMEOUT'
				}),
			} as any)) as any;

			try {
				await api.post('/sources/source-1/test');
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(504);
			}
		});
	});

	describe('Connection Lifecycle', () => {
		it('should complete full CRUD lifecycle for source connection', async () => {
			mockConnectionEndpoints();

			// Create
			const newConnection = {
				name: 'Lifecycle Test',
				host: 'lifecycle.example.com',
				port: 8471,
				library: 'TESTLIB',
				username: 'testuser',
				password: 'testpass'
			};

			const createResponse = await api.post<any>('/sources', newConnection);
			const connectionId = createResponse.data.id;
			expect(connectionId).toBeTruthy();

			// Test
			const testResponse = await api.post<any>(`/sources/${connectionId}/test`);
			expect(testResponse.data.message).toContain('successful');

			// Update
			const updateResponse = await api.put<any>(`/sources/${connectionId}`, {
				...newConnection,
				name: 'Updated Lifecycle Test'
			});
			expect(updateResponse.data.message).toContain('Updated successfully');

			// Delete
			const deleteResponse = await api.delete<any>(`/sources/${connectionId}`);
			expect(deleteResponse.data.message).toContain('Deleted successfully');
		});
	});

	describe('Error Recovery', () => {
		it('should retry after failed connection test', async () => {
			let callCount = 0;
			global.fetch = vi.fn(() => {
				callCount++;
				if (callCount === 1) {
					return Promise.resolve({
						ok: false,
						status: 500,
						json: async () => ({ error: 'Connection failed' }),
					} as any);
				}
				return Promise.resolve({
					ok: true,
					json: async () => ({ message: 'Connection successful' }),
					status: 200,
				} as any);
			}) as any;

			// First attempt fails
			try {
				await api.post('/sources/source-1/test');
				expect.fail('First attempt should fail');
			} catch (error: any) {
				expect(error.status).toBe(500);
			}

			// Second attempt succeeds
			const response = await api.post<any>('/sources/source-1/test');
			expect(response.message).toContain('successful');
			expect(callCount).toBe(2);
		});
	});

	describe('Connection Status', () => {
		it('should reflect connection status accurately', async () => {
			const sources = [
				createMockSourceConnection({ name: 'Online', status: 'online' }),
				createMockSourceConnection({ id: 'source-2', name: 'Offline', status: 'offline' }),
				createMockSourceConnection({ id: 'source-3', name: 'Error', status: 'error' })
			];

			mockConnectionEndpoints({ sources });

			const response = await api.get<any>('/sources');

			expect(response.data[0].status).toBe('online');
			expect(response.data[1].status).toBe('offline');
			expect(response.data[2].status).toBe('error');
		});
	});
});
