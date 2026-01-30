/**
 * API Mock Utilities
 *
 * Helper functions for mocking API responses in tests.
 */

import { vi } from 'vitest';
import type {
	SourceConnection,
	Stream,
	CDCJob,
	InitialLoadJob,
	TableInfo,
	ColumnInfo
} from '$lib/utils/api';

/**
 * Mock a successful API response
 * Returns wrapped response { success: true, data } to match actual API format
 */
export function mockApiResponse<T>(data: T, status = 200) {
	return Promise.resolve({
		ok: true,
		status,
		json: async () => ({ success: true, data }),
		headers: new Headers(),
		redirected: false,
		statusText: 'OK',
		type: 'basic' as ResponseType,
		url: '',
		clone: vi.fn(),
		body: null,
		bodyUsed: false,
		arrayBuffer: vi.fn(),
		blob: vi.fn(),
		formData: vi.fn(),
		text: vi.fn(),
	} as unknown as Response);
}

/**
 * Mock a successful API list response with total count
 * Returns { success: true, data: [...], total: N }
 */
export function mockApiListResponse<T>(data: T[], status = 200) {
	return Promise.resolve({
		ok: true,
		status,
		json: async () => ({ success: true, data, total: data.length }),
		headers: new Headers(),
		redirected: false,
		statusText: 'OK',
		type: 'basic' as ResponseType,
		url: '',
		clone: vi.fn(),
		body: null,
		bodyUsed: false,
		arrayBuffer: vi.fn(),
		blob: vi.fn(),
		formData: vi.fn(),
		text: vi.fn(),
	} as unknown as Response);
}

/**
 * Mock an API error response
 */
export function mockApiError(message: string, status = 500, code?: string) {
	return Promise.resolve({
		ok: false,
		status,
		json: async () => ({ success: false, error: message, code }),
		headers: new Headers(),
		redirected: false,
		statusText: 'Error',
		type: 'basic' as ResponseType,
		url: '',
		clone: vi.fn(),
		body: null,
		bodyUsed: false,
		arrayBuffer: vi.fn(),
		blob: vi.fn(),
		formData: vi.fn(),
		text: vi.fn(),
	} as unknown as Response);
}

/**
 * Mock network error
 */
export function mockNetworkError() {
	return Promise.reject(new TypeError('Failed to fetch'));
}

/**
 * Setup fetch mock for authentication
 */
export function mockAuthEndpoints(options: {
	loginSuccess?: boolean;
	meSuccess?: boolean;
	user?: any;
} = {}) {
	const {
		loginSuccess = true,
		meSuccess = true,
		user = {
			id: 'test-user-id',
			email: 'test@example.com',
			name: 'Test User',
			role: 'admin'
		}
	} = options;

	global.fetch = vi.fn((url: string | URL | Request) => {
		const urlString = url.toString();

		// Login endpoint
		if (urlString.includes('/auth/login')) {
			if (loginSuccess) {
				return mockApiResponse({
					access_token: 'test-access-token',
					refresh_token: 'test-refresh-token',
					expires_in: 3600
				});
			} else {
				return mockApiError('Invalid credentials', 401);
			}
		}

		// Me endpoint
		if (urlString.includes('/auth/me')) {
			if (meSuccess) {
				return mockApiResponse({ user });
			} else {
				return mockApiError('Unauthorized', 401);
			}
		}

		// Default
		return mockApiError('Not found', 404);
	}) as any;
}

/**
 * Mock source connections
 */
export function createMockSourceConnection(overrides?: Partial<SourceConnection>): SourceConnection {
	return {
		id: 'source-1',
		name: 'AS400 Production',
		host: 'as400.example.com',
		port: 8471,
		library: 'PRODLIB',
		username: 'testuser',
		status: 'online',
		created_at: '2024-01-20T10:00:00Z',
		updated_at: '2024-01-20T10:00:00Z',
		...overrides
	};
}

/**
 * Mock stream
 */
export function createMockStream(overrides?: Partial<Stream>): Stream {
	return {
		id: 'stream-1',
		name: 'Customer Stream',
		source_connection_id: 'source-1',
		source_table: 'CUSTOMERS',
		kafka_topic: 'as400.prodlib.customers',
		is_active: true,
		created_at: '2024-01-20T10:00:00Z',
		updated_at: '2024-01-20T10:00:00Z',
		...overrides
	};
}

/**
 * Mock CDC job
 */
export function createMockCDCJob(overrides?: Partial<CDCJob>): CDCJob {
	return {
		id: 'cdc-1',
		name: 'Customer CDC',
		status: 'running',
		stream_id: 'stream-1',
		source_connection_id: 'source-1',
		journal_name: 'QAUDJRN',
		journal_library: 'QSYS',
		created_at: '2024-01-20T10:00:00Z',
		started_at: '2024-01-20T10:01:00Z',
		lag_ms: 250,
		records_per_sec: 150,
		last_event_at: '2024-01-20T12:00:00Z',
		...overrides
	};
}

/**
 * Mock initial load job
 */
export function createMockInitialLoadJob(overrides?: Partial<InitialLoadJob>): InitialLoadJob {
	return {
		id: 'load-1',
		name: 'Initial Customer Load',
		status: 'running',
		source_connection_id: 'source-1',
		stream_id: 'stream-1',
		total_rows: 10000,
		processed_rows: 5000,
		created_at: '2024-01-20T10:00:00Z',
		started_at: '2024-01-20T10:01:00Z',
		...overrides
	};
}

/**
 * Mock table info
 */
export function createMockTableInfo(overrides?: Partial<TableInfo>): TableInfo {
	return {
		name: 'CUSTOMERS',
		library: 'PRODLIB',
		type: 'TABLE',
		row_count: 1000,
		...overrides
	};
}

/**
 * Mock column info
 */
export function createMockColumnInfo(overrides?: Partial<ColumnInfo>): ColumnInfo {
	return {
		name: 'CUSTID',
		data_type: 'DECIMAL',
		length: 10,
		precision: 10,
		scale: 0,
		nullable: false,
		is_primary_key: true,
		position: 1,
		...overrides
	};
}

/**
 * Setup comprehensive connection mock endpoints
 */
export function mockConnectionEndpoints(options: {
	sources?: SourceConnection[];
	testSuccess?: boolean;
} = {}) {
	const {
		sources = [createMockSourceConnection()],
		testSuccess = true
	} = options;

	global.fetch = vi.fn((url: string | URL | Request, init?: RequestInit) => {
		const urlString = url.toString();
		const method = init?.method || 'GET';

		// GET sources - component expects { success: true, data: [...], total: N }
		if (urlString.includes('/sources') && method === 'GET' && !urlString.match(/\/sources\/[^/]+/)) {
			return mockApiListResponse(sources);
		}

		// POST test source
		if (urlString.match(/\/sources\/[^/]+\/test/) && method === 'POST') {
			if (testSuccess) {
				return mockApiResponse({ message: 'Connection successful' });
			} else {
				return mockApiError('Connection failed', 500);
			}
		}

		// POST create source
		if (urlString.includes('/sources') && method === 'POST') {
			return mockApiResponse({ id: 'new-source', ...JSON.parse(init?.body as string) }, 201);
		}

		// PUT update source
		if (urlString.match(/\/sources\/[^/]+$/) && method === 'PUT') {
			return mockApiResponse({ message: 'Updated successfully' });
		}

		// DELETE source
		if (urlString.match(/\/sources\/[^/]+$/) && method === 'DELETE') {
			return mockApiResponse({ message: 'Deleted successfully' });
		}

		return mockApiError('Not found', 404);
	}) as any;
}

/**
 * Setup comprehensive stream mock endpoints
 */
export function mockStreamEndpoints(options: {
	streams?: Stream[];
	tables?: TableInfo[];
	columns?: ColumnInfo[];
} = {}) {
	const {
		streams = [createMockStream()],
		tables = [createMockTableInfo()],
		columns = [createMockColumnInfo()]
	} = options;

	global.fetch = vi.fn((url: string | URL | Request, init?: RequestInit) => {
		const urlString = url.toString();
		const method = init?.method || 'GET';

		// GET streams
		if (urlString.includes('/streams') && method === 'GET' && !urlString.match(/\/streams\/[^/]+/)) {
			return mockApiListResponse(streams);
		}

		// GET single stream
		if (urlString.match(/\/streams\/[^/]+$/) && method === 'GET') {
			return mockApiResponse(streams[0]);
		}

		// GET tables
		if (urlString.match(/\/sources\/[^/]+\/tables$/) && method === 'GET') {
			return mockApiListResponse(tables);
		}

		// GET columns
		if (urlString.match(/\/sources\/[^/]+\/tables\/[^/]+\/columns$/) && method === 'GET') {
			return mockApiListResponse(columns);
		}

		// POST create stream
		if (urlString.includes('/streams') && method === 'POST') {
			return mockApiResponse({ id: 'new-stream', ...JSON.parse(init?.body as string) }, 201);
		}

		// PUT update stream
		if (urlString.match(/\/streams\/[^/]+$/) && method === 'PUT') {
			return mockApiResponse({ message: 'Updated successfully' });
		}

		// DELETE stream
		if (urlString.match(/\/streams\/[^/]+$/) && method === 'DELETE') {
			return mockApiResponse({ message: 'Deleted successfully' });
		}

		return mockApiError('Not found', 404);
	}) as any;
}

/**
 * Setup CDC job mock endpoints
 */
export function mockCDCJobEndpoints(options: {
	jobs?: CDCJob[];
	streams?: Stream[];
} = {}) {
	const {
		jobs = [createMockCDCJob()],
		streams = [createMockStream()]
	} = options;

	global.fetch = vi.fn((url: string | URL | Request, init?: RequestInit) => {
		const urlString = url.toString();
		const method = init?.method || 'GET';

		// GET CDC jobs
		if (urlString.includes('/cdc-jobs') && method === 'GET' && !urlString.match(/\/cdc-jobs\/[^/]+/)) {
			return mockApiListResponse(jobs);
		}

		// GET streams
		if (urlString.includes('/streams') && method === 'GET') {
			return mockApiListResponse(streams);
		}

		// POST create CDC job
		if (urlString.includes('/cdc-jobs') && method === 'POST' && !urlString.includes('/pause') && !urlString.includes('/resume')) {
			return mockApiResponse({ id: 'new-cdc-job', ...JSON.parse(init?.body as string) }, 201);
		}

		// POST pause
		if (urlString.match(/\/cdc-jobs\/[^/]+\/pause$/) && method === 'POST') {
			return mockApiResponse({ message: 'Job paused' });
		}

		// POST resume
		if (urlString.match(/\/cdc-jobs\/[^/]+\/resume$/) && method === 'POST') {
			return mockApiResponse({ message: 'Job resumed' });
		}

		// DELETE CDC job
		if (urlString.match(/\/cdc-jobs\/[^/]+$/) && method === 'DELETE') {
			return mockApiResponse({ message: 'Deleted successfully' });
		}

		return mockApiError('Not found', 404);
	}) as any;
}
