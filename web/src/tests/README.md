# Frontend Test Suite

Comprehensive test coverage for the 400Stream SvelteKit frontend application.

## Overview

This test suite provides:
- **Component Tests** - Unit tests for Svelte components
- **Integration Tests** - End-to-end workflow tests
- **Test Utilities** - Mocks, fixtures, and helpers
- **Test Coverage** - Automated coverage reporting

## Directory Structure

```
web/src/tests/
├── README.md                    # This file
├── setup.ts                     # Global test configuration
├── utils/                       # Test utilities
│   ├── index.ts                # Central export
│   ├── api-mocks.ts            # API response mocking
│   ├── auth-helpers.ts         # Authentication test helpers
│   └── fixtures.ts             # Test data fixtures
├── components/                  # Component tests
│   ├── login.test.ts           # Login page tests
│   └── connections.test.ts     # Connections page tests
└── integration/                 # Integration tests
    ├── auth-flow.test.ts       # Authentication workflows
    ├── connection-crud.test.ts # Connection management
    └── cdc-job-lifecycle.test.ts # CDC job workflows
```

## Running Tests

### Run All Tests
```bash
cd web
npm test
```

### Run Tests in Watch Mode
```bash
npm run test:watch
```

### Run Tests with UI
```bash
npm run test:ui
```

### Generate Coverage Report
```bash
npm run test:coverage
```

Coverage reports are generated in `web/coverage/` with HTML output at `web/coverage/index.html`.

## Test Categories

### Component Tests

Tests for individual Svelte components in isolation.

**Location:** `src/tests/components/`

**Examples:**
- `login.test.ts` - Login form rendering, validation, submission
- `connections.test.ts` - Connection list, CRUD modals, status indicators

**What to Test:**
- Component renders correctly
- User interactions (clicks, inputs)
- Form validation
- Loading and error states
- Accessibility (labels, ARIA attributes)

### Integration Tests

End-to-end workflow tests that verify multiple components and services working together.

**Location:** `src/tests/integration/`

**Examples:**
- `auth-flow.test.ts` - Complete login/logout flows
- `connection-crud.test.ts` - Connection lifecycle management
- `cdc-job-lifecycle.test.ts` - CDC job creation, control, monitoring

**What to Test:**
- Complete user workflows
- API integration
- State management
- Error handling and recovery
- Concurrent operations

## Test Utilities

### API Mocks (`api-mocks.ts`)

Helper functions for mocking API responses:

```typescript
import { mockApiResponse, mockApiError, mockConnectionEndpoints } from '../utils';

// Mock successful response
mockApiResponse({ data: [...], total: 10 });

// Mock error response
mockApiError('Connection failed', 500);

// Mock entire endpoint group
mockConnectionEndpoints({
  sources: [createMockSourceConnection()],
  targets: [createMockTargetConnection()]
});
```

### Auth Helpers (`auth-helpers.ts`)

Authentication setup utilities:

```typescript
import { setupAuthTokens, mockLoginSuccess, clearAuthTokens } from '../utils';

// Setup authenticated environment
setupAuthTokens();
mockLoginSuccess();

// Test with specific user
const adminUser = createMockUser('admin');
mockLoginSuccess(adminUser);

// Clean up
clearAuthTokens();
```

### Fixtures (`fixtures.ts`)

Pre-built test data:

```typescript
import {
  sourceConnectionFixtures,
  targetConnectionFixtures,
  cdcJobFixtures
} from '../utils/fixtures';

// Use in tests
mockConnectionEndpoints({ sources: sourceConnectionFixtures });
```

## Writing New Tests

### Component Test Template

```typescript
import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import MyComponent from '../../routes/my-component/+page.svelte';

vi.mock('$app/environment', () => ({
  browser: true
}));

describe('MyComponent', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('should render correctly', () => {
    render(MyComponent);
    expect(screen.getByText('Expected Text')).toBeInTheDocument();
  });

  it('should handle user interaction', async () => {
    render(MyComponent);
    const button = screen.getByRole('button', { name: /click me/i });
    await fireEvent.click(button);
    await waitFor(() => {
      expect(screen.getByText('Success')).toBeInTheDocument();
    });
  });
});
```

### Integration Test Template

```typescript
import { describe, it, expect, beforeEach, vi } from 'vitest';
import { api } from '$lib/utils/api';
import { mockEndpoints } from '../utils';

describe('Feature Integration', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    localStorage.setItem('access_token', 'test-token');
  });

  it('should complete full workflow', async () => {
    mockEndpoints();

    // Step 1: Create
    const createResponse = await api.post('/resource', { name: 'Test' });
    expect(createResponse).toHaveProperty('id');

    // Step 2: Read
    const readResponse = await api.get(`/resource/${createResponse.id}`);
    expect(readResponse.name).toBe('Test');

    // Step 3: Update
    await api.put(`/resource/${createResponse.id}`, { name: 'Updated' });

    // Step 4: Delete
    await api.delete(`/resource/${createResponse.id}`);
  });
});
```

## Best Practices

### 1. Clean Up After Tests
```typescript
beforeEach(() => {
  vi.clearAllMocks();
  localStorage.clear();
  sessionStorage.clear();
});
```

### 2. Use Descriptive Test Names
```typescript
// Good
it('should display error message when login fails with invalid credentials', ...)

// Bad
it('test login', ...)
```

### 3. Test User Workflows, Not Implementation
```typescript
// Good - Tests what user sees/does
await fireEvent.click(screen.getByRole('button', { name: /sign in/i }));
expect(screen.getByText('Welcome')).toBeInTheDocument();

// Bad - Tests implementation details
expect(component.state.isLoggedIn).toBe(true);
```

### 4. Use `waitFor` for Async Operations
```typescript
await waitFor(() => {
  expect(screen.getByText('Success')).toBeInTheDocument();
});
```

### 5. Mock External Dependencies
```typescript
vi.mock('$app/navigation', () => ({
  goto: vi.fn()
}));
```

## Coverage Goals

- **Unit Tests (Components):** >80% coverage
- **Integration Tests:** All critical user paths
- **Priority Features:**
  - Authentication (login, logout, session management)
  - Connection management (CRUD, testing)
  - Table mapping (creation, column selection)
  - Job management (CDC, Initial Load)

## CI/CD Integration

Tests run automatically on:
- Pull requests
- Pushes to main branch
- Pre-commit hooks (optional)

### GitHub Actions Workflow Example
```yaml
- name: Run Frontend Tests
  run: |
    cd web
    npm install
    npm test
    npm run test:coverage
```

## Troubleshooting

### Test Fails with "Not wrapped in act(...)"
Use `waitFor` for async operations:
```typescript
await waitFor(() => {
  expect(screen.getByText('Loaded')).toBeInTheDocument();
});
```

### Mock Not Working
Ensure mock is set up before component renders:
```typescript
beforeEach(() => {
  mockEndpoints(); // Mock BEFORE render
});

it('test', () => {
  render(Component); // Now component sees mocked API
});
```

### Component Not Updating
Check if you need to await user interactions:
```typescript
await fireEvent.input(input, { target: { value: 'test' } });
await fireEvent.click(button);
```

## Resources

- [Vitest Documentation](https://vitest.dev/)
- [Testing Library - Svelte](https://testing-library.com/docs/svelte-testing-library/intro/)
- [Testing Library - Queries](https://testing-library.com/docs/queries/about)
- [SvelteKit Testing Best Practices](https://kit.svelte.dev/docs/testing)

## Contributing

When adding new features:
1. Write tests for new components
2. Add integration tests for new workflows
3. Update test utilities if needed
4. Maintain >80% coverage
5. Document test patterns in this README

## Test Maintenance

### Monthly Tasks
- Review and update fixtures with production-like data
- Check for deprecated testing patterns
- Update dependencies (Vitest, Testing Library)
- Review coverage reports and add tests for gaps

### Per Feature
- Add component tests for new UI
- Add integration tests for new workflows
- Update mocks for API changes
- Add fixtures for new data types
