import { describe, it, expect, beforeEach, vi } from 'vitest';
import { api, ApiError } from './api';

describe('API Client', () => {
	beforeEach(() => {
		localStorage.clear();
		vi.clearAllMocks();
		// Reset fetch mock
		global.fetch = vi.fn();
	});

	describe('GET requests', () => {
		it('should make successful GET request', async () => {
			const mockData = { id: '1', name: 'Test' };
			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: true,
				json: async () => mockData
			} as Response);

			const result = await api.get('/test');

			expect(global.fetch).toHaveBeenCalledWith(
				'/api/v1/test',
				expect.objectContaining({
					method: 'GET',
					headers: expect.objectContaining({
						'Content-Type': 'application/json'
					})
				})
			);
			expect(result).toEqual(mockData);
		});

		it('should include auth token in headers when available', async () => {
			localStorage.setItem('access_token', 'test-token');

			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: true,
				json: async () => ({})
			} as Response);

			await api.get('/test');

			expect(global.fetch).toHaveBeenCalledWith(
				'/api/v1/test',
				expect.objectContaining({
					headers: expect.objectContaining({
						'Authorization': 'Bearer test-token'
					})
				})
			);
		});

		it('should include query parameters', async () => {
			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: true,
				json: async () => ({})
			} as Response);

			await api.get('/test', { name: 'foo', status: 'active' });

			expect(global.fetch).toHaveBeenCalledWith(
				'/api/v1/test?name=foo&status=active',
				expect.any(Object)
			);
		});
	});

	describe('POST requests', () => {
		it('should make successful POST request with data', async () => {
			const postData = { name: 'Test', value: 123 };
			const mockResponse = { id: '1', ...postData };

			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: true,
				json: async () => mockResponse
			} as Response);

			const result = await api.post('/test', postData);

			expect(global.fetch).toHaveBeenCalledWith(
				'/api/v1/test',
				expect.objectContaining({
					method: 'POST',
					body: JSON.stringify(postData),
					headers: expect.objectContaining({
						'Content-Type': 'application/json'
					})
				})
			);
			expect(result).toEqual(mockResponse);
		});
	});

	describe('PUT requests', () => {
		it('should make successful PUT request', async () => {
			const putData = { name: 'Updated' };

			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: true,
				json: async () => putData
			} as Response);

			const result = await api.put('/test/1', putData);

			expect(global.fetch).toHaveBeenCalledWith(
				'/api/v1/test/1',
				expect.objectContaining({
					method: 'PUT',
					body: JSON.stringify(putData)
				})
			);
			expect(result).toEqual(putData);
		});
	});

	describe('DELETE requests', () => {
		it('should make successful DELETE request', async () => {
			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: true,
				json: async () => ({ success: true })
			} as Response);

			const result = await api.delete('/test/1');

			expect(global.fetch).toHaveBeenCalledWith(
				'/api/v1/test/1',
				expect.objectContaining({
					method: 'DELETE'
				})
			);
			expect(result).toEqual({ success: true });
		});
	});

	describe('Error Handling', () => {
		it('should throw ApiError on network failure', async () => {
			global.fetch = vi.fn().mockRejectedValueOnce(new TypeError('Failed to fetch'));

			try {
				await api.get('/test');
				expect.fail('Should have thrown an error');
			} catch (error) {
				expect(error).toBeInstanceOf(ApiError);
				expect((error as ApiError).message).toContain('Cannot connect to server');
			}
		});

		it('should throw ApiError with translated message on 4xx error', async () => {
			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: false,
				status: 400,
				json: async () => ({ error: 'Bad request' })
			} as Response);

			await expect(api.get('/test')).rejects.toThrow(ApiError);
		});

		it('should throw ApiError on 500 error', async () => {
			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: false,
				status: 500,
				json: async () => ({ error: 'Internal server error' })
			} as Response);

			await expect(api.get('/test')).rejects.toThrow(ApiError);
		});

		it('should clear tokens on 401 error', async () => {
			localStorage.setItem('access_token', 'expired-token');

			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: false,
				status: 401,
				json: async () => ({ error: 'Unauthorized' })
			} as Response);

			try {
				await api.get('/test');
			} catch (error) {
				// Expected error
			}

			expect(localStorage.getItem('access_token')).toBeNull();
		});

		it('should handle non-JSON error responses', async () => {
			global.fetch = vi.fn().mockResolvedValueOnce({
				ok: false,
				status: 500,
				json: async () => {
					throw new Error('Not JSON');
				}
			} as unknown as Response);

			await expect(api.get('/test')).rejects.toThrow(ApiError);
		});
	});

	describe('ApiError', () => {
		it('should create ApiError with correct properties', () => {
			const error = new ApiError('Test error', 400, 'TEST_CODE');

			expect(error.message).toBe('Test error');
			expect(error.status).toBe(400);
			expect(error.code).toBe('TEST_CODE');
			expect(error.originalMessage).toBe('Test error');
			expect(error.name).toBe('ApiError');
		});

		it('should translate known error messages', () => {
			const error = new ApiError('connection test failed', 500);

			expect(error.message).toContain('Cannot connect to the database');
			expect(error.originalMessage).toBe('connection test failed');
		});

		it('should not translate unknown error messages', () => {
			const error = new ApiError('Unknown error message', 500);

			expect(error.message).toBe('Unknown error message');
		});
	});
});
