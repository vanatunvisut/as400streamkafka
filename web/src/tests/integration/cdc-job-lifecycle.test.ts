/**
 * CDC Job Lifecycle Integration Tests
 *
 * End-to-end tests for CDC job creation, management, and monitoring.
 */

import { describe, it, expect, beforeEach, vi } from 'vitest';
import { api } from '$lib/utils/api';
import {
	mockCDCJobEndpoints,
	createMockCDCJob,
	createMockStream,
	cdcJobFixtures,
	streamFixtures
} from '../utils';

// Mock $app/environment
vi.mock('$app/environment', () => ({
	browser: true
}));

describe('CDC Job Lifecycle Integration', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		localStorage.clear();
		localStorage.setItem('access_token', 'test-token');
	});

	describe('Job Creation', () => {
		it('should create CDC job successfully', async () => {
			mockCDCJobEndpoints();

			const newJob = {
				name: 'Customer CDC',
				stream_id: 'stream-1',
				source_connection_id: 'source-1',
				journal_name: 'QAUDJRN',
				journal_library: 'QSYS',
				snapshot_mode: 'initial'
			};

			const response = await api.post<any>('/cdc-jobs', newJob);

			expect(response.data).toHaveProperty('id');
			expect(response.data.name).toBe(newJob.name);
			expect(response.data.stream_id).toBe(newJob.stream_id);
		});

		it('should create CDC job with snapshot mode "never"', async () => {
			mockCDCJobEndpoints();

			const newJob = {
				name: 'Incremental CDC',
				stream_id: 'stream-1',
				source_connection_id: 'source-1',
				journal_name: 'QAUDJRN',
				journal_library: 'QSYS',
				snapshot_mode: 'never'
			};

			const response = await api.post<any>('/cdc-jobs', newJob);

			expect(response.data).toHaveProperty('id');
			expect(response.data.snapshot_mode).toBe('never');
		});

		it('should create CDC job for multiple streams', async () => {
			mockCDCJobEndpoints();

			const newJob = {
				name: 'Multi-stream CDC',
				stream_id: 'stream-1',
				source_connection_id: 'source-1',
				tables: ['CUSTOMERS', 'ORDERS', 'PRODUCTS'],
				journal_name: 'QAUDJRN',
				journal_library: 'QSYS',
				snapshot_mode: 'initial'
			};

			const response = await api.post<any>('/cdc-jobs', newJob);

			expect(response.data).toHaveProperty('id');
			expect(response.data.tables).toBeDefined();
		});

		it('should validate required fields on creation', async () => {
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 400,
				json: async () => ({
					error: 'journal_name is required',
					code: 'VALIDATION_ERROR'
				}),
			} as any)) as any;

			try {
				await api.post('/cdc-jobs', {
					name: 'Incomplete Job',
					stream_id: 'stream-1'
				});
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(400);
				expect(error.message).toContain('journal_name');
			}
		});
	});

	describe('Job Listing', () => {
		it('should fetch all CDC jobs', async () => {
			mockCDCJobEndpoints({
				jobs: cdcJobFixtures
			});

			const response = await api.get<any>('/cdc-jobs');

			expect(response.data).toHaveLength(cdcJobFixtures.length);
			expect(response.total).toBe(cdcJobFixtures.length);
		});

		it('should include job metrics in listing', async () => {
			const jobWithMetrics = createMockCDCJob({
				lag_ms: 250,
				records_per_sec: 150,
				last_event_at: '2024-01-20T12:00:00Z'
			});

			mockCDCJobEndpoints({ jobs: [jobWithMetrics] });

			const response = await api.get<any>('/cdc-jobs');

			expect(response.data[0].lag_ms).toBe(250);
			expect(response.data[0].records_per_sec).toBe(150);
			expect(response.data[0].last_event_at).toBeTruthy();
		});

		it('should handle empty job list', async () => {
			mockCDCJobEndpoints({ jobs: [] });

			const response = await api.get<any>('/cdc-jobs');

			expect(response.data).toHaveLength(0);
			expect(response.total).toBe(0);
		});

		it('should show different job statuses', async () => {
			const jobs = [
				createMockCDCJob({ id: 'cdc-1', status: 'running' }),
				createMockCDCJob({ id: 'cdc-2', status: 'paused' }),
				createMockCDCJob({ id: 'cdc-3', status: 'stopped' }),
				createMockCDCJob({ id: 'cdc-4', status: 'error' })
			];

			mockCDCJobEndpoints({ jobs });

			const response = await api.get<any>('/cdc-jobs');

			expect(response.data).toHaveLength(4);
			expect(response.data[0].status).toBe('running');
			expect(response.data[1].status).toBe('paused');
			expect(response.data[2].status).toBe('stopped');
			expect(response.data[3].status).toBe('error');
		});
	});

	describe('Job Control Operations', () => {
		it('should pause running job', async () => {
			mockCDCJobEndpoints();

			const response = await api.post<any>('/cdc-jobs/cdc-1/pause');

			expect(response.data.message).toContain('paused');
		});

		it('should resume paused job', async () => {
			mockCDCJobEndpoints();

			const response = await api.post<any>('/cdc-jobs/cdc-1/resume');

			expect(response.data.message).toContain('resumed');
		});

		it('should not pause already paused job', async () => {
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 409,
				json: async () => ({
					error: 'Job is already paused',
					code: 'CONFLICT'
				}),
			} as any)) as any;

			try {
				await api.post('/cdc-jobs/cdc-paused/pause');
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(409);
				expect(error.message).toContain('already paused');
			}
		});

		it('should not resume running job', async () => {
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 409,
				json: async () => ({
					error: 'Job is already running',
					code: 'CONFLICT'
				}),
			} as any)) as any;

			try {
				await api.post('/cdc-jobs/cdc-running/resume');
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(409);
			}
		});
	});

	describe('Job Deletion', () => {
		it('should delete CDC job', async () => {
			mockCDCJobEndpoints();

			const response = await api.delete<any>('/cdc-jobs/cdc-1');

			expect(response.data.message).toContain('Deleted successfully');
		});

		it('should stop and delete running job', async () => {
			mockCDCJobEndpoints();

			// First stop the job (implicitly done by delete)
			const response = await api.delete<any>('/cdc-jobs/cdc-running');

			expect(response.data.message).toContain('Deleted successfully');
		});

		it('should handle deleting non-existent job', async () => {
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 404,
				json: async () => ({
					error: 'Job not found'
				}),
			} as any)) as any;

			try {
				await api.delete('/cdc-jobs/non-existent');
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(404);
			}
		});
	});

	describe('Job Monitoring', () => {
		it('should fetch job with current lag metrics', async () => {
			const jobWithLag = createMockCDCJob({
				lag_ms: 500,
				records_per_sec: 100
			});

			mockCDCJobEndpoints({ jobs: [jobWithLag] });

			const response = await api.get<any>('/cdc-jobs');

			expect(response.data[0].lag_ms).toBe(500);
			expect(response.data[0].records_per_sec).toBe(100);
		});

		it('should track last journal position', async () => {
			const jobWithPosition = createMockCDCJob({
				last_journal_position: '123456789'
			});

			mockCDCJobEndpoints({ jobs: [jobWithPosition] });

			const response = await api.get<any>('/cdc-jobs');

			expect(response.data[0].last_journal_position).toBe('123456789');
		});

		it('should show error message for failed jobs', async () => {
			const failedJob = createMockCDCJob({
				status: 'error',
				error_message: 'Connection lost to AS/400'
			});

			mockCDCJobEndpoints({ jobs: [failedJob] });

			const response = await api.get<any>('/cdc-jobs');

			expect(response.data[0].status).toBe('error');
			expect(response.data[0].error_message).toBe('Connection lost to AS/400');
		});
	});

	describe('Job with Streams', () => {
		it('should fetch jobs and their associated streams', async () => {
			mockCDCJobEndpoints({
				jobs: cdcJobFixtures,
				streams: streamFixtures
			});

			const [jobsResponse, streamsResponse] = await Promise.all([
				api.get<any>('/cdc-jobs'),
				api.get<any>('/streams')
			]);

			expect(jobsResponse.data).toHaveLength(cdcJobFixtures.length);
			expect(streamsResponse.data).toHaveLength(streamFixtures.length);

			// Verify job references valid stream
			const job = jobsResponse.data.find((j: any) => j.stream_id === 'stream-1');
			const stream = streamsResponse.data.find((s: any) => s.id === 'stream-1');

			expect(job).toBeDefined();
			expect(stream).toBeDefined();
		});

		it('should handle job with missing stream', async () => {
			const orphanedJob = createMockCDCJob({
				stream_id: 'non-existent-stream'
			});

			mockCDCJobEndpoints({
				jobs: [orphanedJob],
				streams: streamFixtures
			});

			const response = await api.get<any>('/cdc-jobs');

			expect(response.data[0].stream_id).toBe('non-existent-stream');
			// Application should handle this gracefully
		});
	});

	describe('Complete CDC Lifecycle', () => {
		it('should complete full CDC job lifecycle', async () => {
			mockCDCJobEndpoints();

			// 1. Create job
			const createResponse = await api.post<any>('/cdc-jobs', {
				name: 'Lifecycle Test CDC',
				stream_id: 'stream-1',
				source_connection_id: 'source-1',
				journal_name: 'QAUDJRN',
				journal_library: 'QSYS',
				snapshot_mode: 'initial'
			});
			const jobId = createResponse.data.id;
			expect(jobId).toBeTruthy();

			// 2. Job should be running (auto-started)
			// In real scenario, would fetch job status

			// 3. Pause job
			const pauseResponse = await api.post<any>(`/cdc-jobs/${jobId}/pause`);
			expect(pauseResponse.data.message).toContain('paused');

			// 4. Resume job
			const resumeResponse = await api.post<any>(`/cdc-jobs/${jobId}/resume`);
			expect(resumeResponse.data.message).toContain('resumed');

			// 5. Delete job
			const deleteResponse = await api.delete<any>(`/cdc-jobs/${jobId}`);
			expect(deleteResponse.data.message).toContain('Deleted successfully');
		});
	});

	describe('Concurrent Job Management', () => {
		it('should handle multiple jobs for different streams', async () => {
			mockCDCJobEndpoints();

			const jobs = [
				{
					name: 'Customer CDC',
					stream_id: 'stream-1',
					source_connection_id: 'source-1',
					journal_name: 'QAUDJRN',
					journal_library: 'QSYS',
					snapshot_mode: 'never'
				},
				{
					name: 'Orders CDC',
					stream_id: 'stream-2',
					source_connection_id: 'source-1',
					journal_name: 'QAUDJRN',
					journal_library: 'QSYS',
					snapshot_mode: 'never'
				}
			];

			const responses = await Promise.all(
				jobs.map(job => api.post<any>('/cdc-jobs', job))
			);

			expect(responses).toHaveLength(2);
			responses.forEach(response => {
				expect(response.data).toHaveProperty('id');
			});
		});

		it('should prevent duplicate jobs for same stream', async () => {
			global.fetch = vi.fn(() => Promise.resolve({
				ok: false,
				status: 409,
				json: async () => ({
					error: 'CDC job already exists for this stream',
					code: 'DUPLICATE_JOB'
				}),
			} as any)) as any;

			try {
				await api.post('/cdc-jobs', {
					name: 'Duplicate CDC',
					stream_id: 'stream-1',
					source_connection_id: 'source-1',
					journal_name: 'QAUDJRN',
					journal_library: 'QSYS'
				});
				expect.fail('Should have thrown error');
			} catch (error: any) {
				expect(error.status).toBe(409);
				expect(error.message).toContain('already exists');
			}
		});
	});

	describe('Real-time Metrics Updates', () => {
		it('should reflect updated metrics on subsequent fetches', async () => {
			let callCount = 0;

			global.fetch = vi.fn(() => {
				callCount++;
				const lagMs = callCount === 1 ? 500 : 250; // Lag improved on second call

				return Promise.resolve({
					ok: true,
					json: async () => ({
						data: [createMockCDCJob({ lag_ms: lagMs, records_per_sec: 150 })],
						total: 1
					}),
					status: 200,
				} as any);
			}) as any;

			// First fetch
			const firstResponse = await api.get<any>('/cdc-jobs');
			expect(firstResponse.data[0].lag_ms).toBe(500);

			// Second fetch (simulating auto-refresh)
			const secondResponse = await api.get<any>('/cdc-jobs');
			expect(secondResponse.data[0].lag_ms).toBe(250);
			expect(callCount).toBe(2);
		});
	});

	describe('Error Recovery', () => {
		it('should handle transient errors during job creation', async () => {
			let attempt = 0;

			global.fetch = vi.fn(() => {
				attempt++;
				if (attempt === 1) {
					return Promise.resolve({
						ok: false,
						status: 503,
						json: async () => ({ error: 'Service temporarily unavailable' }),
					} as any);
				}
				return Promise.resolve({
					ok: true,
					json: async () => ({
						id: 'new-job',
						name: 'Retry Success',
						stream_id: 'stream-1'
					}),
					status: 201,
				} as any);
			}) as any;

			// First attempt fails
			try {
				await api.post('/cdc-jobs', { name: 'Retry Test' });
				expect.fail('Should have failed on first attempt');
			} catch (error: any) {
				expect(error.status).toBe(503);
			}

			// Retry succeeds
			const response = await api.post<any>('/cdc-jobs', { name: 'Retry Success' });
			expect(response).toHaveProperty('id');
		});
	});
});
