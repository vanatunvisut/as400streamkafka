/**
 * Test Fixtures
 *
 * Common test data and fixture generators.
 */

import type {
	SourceConnection,
	Stream,
	CDCJob,
	InitialLoadJob,
	TableInfo,
	ColumnInfo
} from '$lib/utils/api';

/**
 * Source Connection Fixtures
 */
export const sourceConnectionFixtures: SourceConnection[] = [
	{
		id: 'source-1',
		name: 'AS400 Production',
		host: 'as400-prod.example.com',
		port: 8471,
		library: 'PRODLIB',
		username: 'produser',
		status: 'online',
		last_health_check: '2024-01-20T12:00:00Z',
		created_at: '2024-01-15T10:00:00Z',
		updated_at: '2024-01-20T12:00:00Z'
	},
	{
		id: 'source-2',
		name: 'AS400 Staging',
		host: 'as400-stage.example.com',
		port: 8471,
		library: 'STAGELIB',
		username: 'stageuser',
		status: 'online',
		last_health_check: '2024-01-20T12:00:00Z',
		created_at: '2024-01-16T10:00:00Z',
		updated_at: '2024-01-20T12:00:00Z'
	},
	{
		id: 'source-3',
		name: 'AS400 Offline',
		host: 'as400-offline.example.com',
		port: 8471,
		library: 'OFFLINELIB',
		username: 'offlineuser',
		status: 'offline',
		last_health_check: '2024-01-19T10:00:00Z',
		created_at: '2024-01-10T10:00:00Z',
		updated_at: '2024-01-19T10:00:00Z'
	}
];

/**
 * Stream Fixtures
 */
export const streamFixtures: Stream[] = [
	{
		id: 'stream-1',
		name: 'Customer Stream',
		source_connection_id: 'source-1',
		source_table: 'CUSTOMERS',
		kafka_topic: 'as400.prodlib.customers',
		is_active: true,
		created_at: '2024-01-15T10:00:00Z',
		updated_at: '2024-01-20T10:00:00Z'
	},
	{
		id: 'stream-2',
		name: 'Orders Stream',
		source_connection_id: 'source-1',
		source_table: 'ORDERS',
		kafka_topic: 'as400.prodlib.orders',
		is_active: true,
		created_at: '2024-01-16T10:00:00Z',
		updated_at: '2024-01-20T10:00:00Z'
	},
	{
		id: 'stream-3',
		name: 'Products Stream (Inactive)',
		source_connection_id: 'source-1',
		source_table: 'PRODUCTS',
		kafka_topic: 'as400.prodlib.products',
		is_active: false,
		created_at: '2024-01-17T10:00:00Z',
		updated_at: '2024-01-18T10:00:00Z'
	}
];

/**
 * CDC Job Fixtures
 */
export const cdcJobFixtures: CDCJob[] = [
	{
		id: 'cdc-1',
		name: 'Customer CDC',
		status: 'running',
		stream_id: 'stream-1',
		source_connection_id: 'source-1',
		journal_name: 'QAUDJRN',
		journal_library: 'QSYS',
		last_journal_position: '12345678',
		started_at: '2024-01-20T09:00:00Z',
		created_at: '2024-01-20T08:55:00Z',
		lag_ms: 150,
		records_per_sec: 200,
		last_event_at: '2024-01-20T12:00:00Z'
	},
	{
		id: 'cdc-2',
		name: 'Orders CDC',
		status: 'paused',
		stream_id: 'stream-2',
		source_connection_id: 'source-1',
		journal_name: 'QAUDJRN',
		journal_library: 'QSYS',
		last_journal_position: '12345600',
		started_at: '2024-01-20T09:00:00Z',
		stopped_at: '2024-01-20T11:00:00Z',
		created_at: '2024-01-20T08:55:00Z',
		lag_ms: 0,
		records_per_sec: 0
	},
	{
		id: 'cdc-3',
		name: 'Products CDC (Error)',
		status: 'error',
		stream_id: 'stream-3',
		source_connection_id: 'source-1',
		journal_name: 'QAUDJRN',
		journal_library: 'QSYS',
		started_at: '2024-01-20T09:00:00Z',
		stopped_at: '2024-01-20T09:30:00Z',
		error_message: 'Connection lost to AS/400',
		created_at: '2024-01-20T08:55:00Z'
	}
];

/**
 * Initial Load Job Fixtures
 */
export const initialLoadJobFixtures: InitialLoadJob[] = [
	{
		id: 'load-1',
		name: 'Customer Initial Load',
		status: 'running',
		source_connection_id: 'source-1',
		stream_id: 'stream-1',
		total_rows: 15000,
		processed_rows: 7500,
		started_at: '2024-01-20T10:00:00Z',
		created_at: '2024-01-20T09:55:00Z'
	},
	{
		id: 'load-2',
		name: 'Full Database Load',
		status: 'completed',
		source_connection_id: 'source-1',
		stream_id: 'stream-2',
		total_rows: 100000,
		processed_rows: 100000,
		started_at: '2024-01-19T08:00:00Z',
		completed_at: '2024-01-19T12:00:00Z',
		created_at: '2024-01-19T07:55:00Z'
	},
	{
		id: 'load-3',
		name: 'Failed Load',
		status: 'error',
		source_connection_id: 'source-3',
		stream_id: 'stream-3',
		total_rows: 50000,
		processed_rows: 20000,
		started_at: '2024-01-18T10:00:00Z',
		error_message: 'Source connection unavailable',
		created_at: '2024-01-18T09:55:00Z'
	}
];

/**
 * Table Info Fixtures (AS/400 metadata)
 */
export const tableInfoFixtures: TableInfo[] = [
	{
		name: 'CUSTOMERS',
		library: 'PRODLIB',
		type: 'TABLE',
		row_count: 5000
	},
	{
		name: 'ORDERS',
		library: 'PRODLIB',
		type: 'TABLE',
		row_count: 25000
	},
	{
		name: 'PRODUCTS',
		library: 'PRODLIB',
		type: 'TABLE',
		row_count: 1500
	},
	{
		name: 'ORDERLINES',
		library: 'PRODLIB',
		type: 'TABLE',
		row_count: 75000
	}
];

/**
 * Column Info Fixtures (AS/400 metadata)
 */
export const columnInfoFixtures: ColumnInfo[] = [
	{
		name: 'CUSTID',
		data_type: 'DECIMAL',
		length: 10,
		precision: 10,
		scale: 0,
		nullable: false,
		is_primary_key: true,
		position: 1
	},
	{
		name: 'CUSTNAME',
		data_type: 'VARCHAR',
		length: 100,
		precision: 0,
		scale: 0,
		nullable: false,
		is_primary_key: false,
		position: 2
	},
	{
		name: 'EMAIL',
		data_type: 'VARCHAR',
		length: 255,
		precision: 0,
		scale: 0,
		nullable: true,
		is_primary_key: false,
		position: 3
	},
	{
		name: 'PHONE',
		data_type: 'VARCHAR',
		length: 20,
		precision: 0,
		scale: 0,
		nullable: true,
		is_primary_key: false,
		position: 4
	},
	{
		name: 'CREATEDATE',
		data_type: 'DATE',
		length: 10,
		precision: 0,
		scale: 0,
		nullable: false,
		is_primary_key: false,
		position: 5
	},
	{
		name: 'BALANCE',
		data_type: 'DECIMAL',
		length: 15,
		precision: 15,
		scale: 2,
		nullable: false,
		is_primary_key: false,
		position: 6
	}
];
