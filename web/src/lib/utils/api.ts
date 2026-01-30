// API utility functions

import { apiConfig } from '$lib/config/api';

const API_BASE = apiConfig.baseUrl;

interface FetchOptions extends RequestInit {
	params?: Record<string, string>;
}

// Error code to user-friendly message mapping
const ERROR_MESSAGES: Record<string, string> = {
	// Connection errors
	'connection test failed': 'Cannot connect to the database. Please verify the host, port, and credentials are correct.',
	'unknown driver': 'The database driver is not installed or configured correctly. Contact your system administrator.',
	'connection refused': 'Connection refused. The database server may be down or the port may be blocked.',
	'timeout': 'Connection timed out. The server may be unreachable or responding slowly.',
	'authentication failed': 'Authentication failed. Please check your username and password.',
	'access denied': 'Access denied. Your user account may not have the required permissions.',

	// AS/400 specific errors
	'CPF9801': 'Object not found on AS/400. Verify the library and object names are correct.',
	'CPF9802': 'Not authorized to the object. Check AS/400 permissions for your user profile.',
	'CPF7310': 'Journal not found. Verify the journal name and library are correct.',
	'CPF70D8': 'Journal receiver not attached. The journal receiver may have been detached or deleted.',

	// Job errors
	'job cannot be started': 'This job cannot be started in its current state. It may already be running or completed.',
	'job not found': 'The specified job was not found. It may have been deleted.',
	'stream not found': 'The stream was not found. It may have been deleted.',

	// General errors
	'network error': 'Network error. Please check your internet connection and try again.',
	'server error': 'Server error. Please try again later or contact support if the problem persists.',
};

function translateError(message: string): string {
	const lowerMessage = message.toLowerCase();

	// Check for known error patterns
	for (const [pattern, userMessage] of Object.entries(ERROR_MESSAGES)) {
		if (lowerMessage.includes(pattern.toLowerCase())) {
			return userMessage;
		}
	}

	// Return original message if no translation found
	return message;
}

function getHttpErrorMessage(status: number): string {
	switch (status) {
		case 400:
			return 'Invalid request. Please check your input and try again.';
		case 401:
			return 'Session expired. Please log in again.';
		case 403:
			return 'You do not have permission to perform this action.';
		case 404:
			return 'The requested resource was not found. It may have been deleted.';
		case 409:
			return 'Conflict: The operation cannot be completed because it conflicts with existing data.';
		case 422:
			return 'Invalid data provided. Please check your input and try again.';
		case 429:
			return 'Too many requests. Please wait a moment and try again.';
		case 500:
			return 'Server error. Please try again later or contact support if the problem persists.';
		case 502:
		case 503:
		case 504:
			return 'Service temporarily unavailable. Please try again later.';
		default:
			return `Request failed (HTTP ${status}). Please try again.`;
	}
}

class ApiError extends Error {
	status: number;
	code?: string;
	originalMessage: string;

	constructor(message: string, status: number, code?: string) {
		super(translateError(message));
		this.name = 'ApiError';
		this.status = status;
		this.code = code;
		this.originalMessage = message;
	}
}

class ApiClient {
	private baseUrl: string;

	constructor(baseUrl: string = API_BASE) {
		this.baseUrl = baseUrl;
	}

	private getAuthHeaders(): HeadersInit {
		const token = typeof localStorage !== 'undefined' ? localStorage.getItem('access_token') : null;
		return token ? { Authorization: `Bearer ${token}` } : {};
	}

	async fetch<T>(endpoint: string, options: FetchOptions = {}): Promise<T> {
		const { params, ...fetchOptions } = options;

		let url = `${this.baseUrl}${endpoint}`;
		if (params) {
			const searchParams = new URLSearchParams(params);
			url += `?${searchParams.toString()}`;
		}

		let response: Response;

		try {
			response = await fetch(url, {
				...fetchOptions,
				headers: {
					'Content-Type': 'application/json',
					...this.getAuthHeaders(),
					...fetchOptions.headers
				}
			});
		} catch (err) {
			// Network error (no response) - likely server not running or unreachable
			const errorMsg = err instanceof TypeError && err.message.includes('fetch')
				? 'Cannot connect to server. Please ensure the API server is running on port 8080.'
				: 'Network error. Please check your internet connection and try again.';
			throw new ApiError(errorMsg, 0, 'NETWORK_ERROR');
		}

		if (!response.ok) {
			let errorMessage: string;
			let errorCode: string | undefined;

			try {
				const errorBody = await response.json();
				errorMessage = errorBody.error || errorBody.message || getHttpErrorMessage(response.status);
				errorCode = errorBody.code;
			} catch {
				// Response is not JSON
				errorMessage = getHttpErrorMessage(response.status);
			}

			// Handle 401 - redirect to login
			if (response.status === 401) {
				if (typeof window !== 'undefined') {
					localStorage.removeItem('access_token');
					localStorage.removeItem('refresh_token');
					// Store a message for the login page to display
					sessionStorage.setItem('auth_redirect_message', 'Your session has expired. Please log in again.');
					// Don't redirect if already on login page
					if (!window.location.pathname.includes('/login')) {
						window.location.href = '/login';
					}
				}
			}

			throw new ApiError(errorMessage, response.status, errorCode);
		}

		return response.json();
	}

	// GET request
	get<T>(endpoint: string, params?: Record<string, string>): Promise<T> {
		return this.fetch<T>(endpoint, { method: 'GET', params });
	}

	// POST request
	post<T>(endpoint: string, data?: unknown): Promise<T> {
		return this.fetch<T>(endpoint, {
			method: 'POST',
			body: data ? JSON.stringify(data) : undefined
		});
	}

	// PUT request
	put<T>(endpoint: string, data?: unknown): Promise<T> {
		return this.fetch<T>(endpoint, {
			method: 'PUT',
			body: data ? JSON.stringify(data) : undefined
		});
	}

	// DELETE request
	delete<T>(endpoint: string): Promise<T> {
		return this.fetch<T>(endpoint, { method: 'DELETE' });
	}
}

export const api = new ApiClient();
export { ApiError };

// Type definitions for API responses
export interface ApiResponse<T> {
	success: boolean;
	data?: T;
	error?: string;
	total?: number;
}

export interface SourceConnection {
	id: string;
	name: string;
	host: string;
	port: number;
	library: string;
	username: string;
	status: string;
	last_health_check?: string;
	created_at: string;
	updated_at: string;
}

export interface Stream {
	id: string;
	name: string;
	source_connection_id: string;
	source_table: string;
	kafka_topic: string;
	is_active: boolean;
	created_by?: string;
	created_at: string;
	updated_at: string;
}

export interface InitialLoadJob {
	id: string;
	name: string;
	status: string;
	source_connection_id: string;
	stream_id?: string;
	total_rows: number;
	processed_rows: number;
	started_at?: string;
	completed_at?: string;
	error_message?: string;
	created_at: string;
}

export interface CDCJob {
	id: string;
	name: string;
	status: string;
	stream_id?: string;
	source_connection_id?: string;
	tables?: string;
	snapshot_mode?: string;
	connector_name?: string;
	last_kafka_offset?: string;
	journal_name: string;
	journal_library: string;
	last_journal_position?: string;
	started_at?: string;
	stopped_at?: string;
	error_message?: string;
	created_at: string;
	// Metrics fields
	lag_ms?: number;
	records_per_sec?: number;
	last_event_at?: string;
}

export interface DashboardStats {
	active_jobs: number;
	avg_latency_ms: number;
	records_per_min: number;
	active_alerts: number;
}

// Table metadata from AS/400
export interface TableInfo {
	name: string;
	library: string;
	type: string;
	row_count: number;
}

// Column metadata from AS/400
export interface ColumnInfo {
	name: string;
	data_type: string;
	length: number;
	precision: number;
	scale: number;
	nullable: boolean;
	is_primary_key: boolean;
	position: number;
}
