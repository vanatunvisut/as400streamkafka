# 400Stream Frontend Testing Guide

## Quick Start

```bash
# Run all tests
npm test

# Watch mode (auto-rerun on file changes)
npm run test:watch

# Interactive UI
npm run test:ui

# With coverage report
npm run test:coverage
```

## Test Structure

```
web/
├── src/
│   ├── tests/
│   │   └── setup.ts                    # Global test configuration
│   ├── lib/
│   │   ├── stores/
│   │   │   ├── auth.ts
│   │   │   └── auth.test.ts           # 8 tests
│   │   ├── utils/
│   │   │   ├── api.ts
│   │   │   └── api.test.ts            # 14 tests
│   │   └── components/
│   │       ├── StatsCard.svelte
│   │       └── StatsCard.test.ts      # 6 tests
│   └── routes/
│       └── login/
│           ├── +page.svelte
│           └── page.test.ts           # 6 tests
└── coverage/                           # Generated after test:coverage
    └── index.html                      # Open in browser
```

## Writing Tests

### Store Test Example

```typescript
import { describe, it, expect, beforeEach } from 'vitest';
import { get } from 'svelte/store';
import { auth } from './auth';

describe('Auth Store', () => {
  beforeEach(() => {
    localStorage.clear();
    auth.logout();
  });

  it('should login successfully', () => {
    const user = { id: '1', email: 'test@example.com', name: 'Test', role: 'admin' };
    auth.login('token', 'refresh', user);

    const state = get(auth);
    expect(state.isAuthenticated).toBe(true);
    expect(state.user).toEqual(user);
  });
});
```

### Component Test Example

```typescript
import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/svelte';
import StatsCard from './StatsCard.svelte';
import { Activity } from 'lucide-svelte';

describe('StatsCard Component', () => {
  it('should render title and value', () => {
    render(StatsCard, {
      props: { title: 'Active Jobs', value: '12', icon: Activity }
    });

    expect(screen.getByText('Active Jobs')).toBeInTheDocument();
    expect(screen.getByText('12')).toBeInTheDocument();
  });
});
```

### API Test Example

```typescript
import { describe, it, expect, beforeEach, vi } from 'vitest';
import { api } from './api';

describe('API Client', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    global.fetch = vi.fn();
  });

  it('should make GET request', async () => {
    global.fetch = vi.fn().mockResolvedValueOnce({
      ok: true,
      json: async () => ({ data: 'test' })
    });

    const result = await api.get('/endpoint');
    expect(result).toEqual({ data: 'test' });
  });
});
```

## Mocking

### SvelteKit Modules

```typescript
vi.mock('$app/navigation', () => ({
  goto: vi.fn()
}));

vi.mock('$app/environment', () => ({
  browser: true
}));
```

### Fetch Requests

```typescript
global.fetch = vi.fn().mockResolvedValueOnce({
  ok: true,
  status: 200,
  json: async () => ({ success: true })
});
```

### localStorage

Already mocked in `src/tests/setup.ts` - use directly:

```typescript
localStorage.setItem('token', 'test-token');
expect(localStorage.getItem('token')).toBe('test-token');
```

## Test Coverage Goals

- **Overall:** > 80% statements
- **Stores:** > 90% statements
- **Utils:** > 80% statements
- **Components:** > 70% statements
- **Pages:** > 70% statements

## Current Coverage

```
File               | % Stmts | % Branch | % Funcs | % Lines
-------------------|---------|----------|---------|----------
All files          |   79.5  |   43.9   |   100   |   81.69
lib/stores         |  96.42  |    70    |   100   |    100
lib/utils          |  83.01  |  53.65   |   100   |   83.01
lib/components     |  70.83  |    25    |   100   |   84.21
routes/login       |  71.42  |  44.44   |   100   |   70.9
```

## Useful Commands

```bash
# Run specific test file
npm test -- auth.test.ts

# Run tests matching pattern
npm test -- --grep "login"

# Update snapshots (if using)
npm test -- -u

# Run tests with verbose output
npm test -- --reporter=verbose

# Run single test file in watch mode
npm run test:watch -- auth.test.ts
```

## Debugging Tests

### VS Code Launch Configuration

Add to `.vscode/launch.json`:

```json
{
  "type": "node",
  "request": "launch",
  "name": "Debug Vitest Tests",
  "runtimeExecutable": "npm",
  "runtimeArgs": ["run", "test"],
  "console": "integratedTerminal",
  "internalConsoleOptions": "neverOpen"
}
```

### Console Logging

```typescript
it('should debug', () => {
  console.log('Debug info:', someValue);
  // or use screen.debug() for component tests
  render(Component);
  screen.debug(); // prints DOM
});
```

## CI/CD Integration

### GitHub Actions Example

```yaml
- name: Run Frontend Tests
  run: |
    cd web
    npm install
    npm test
    npm run test:coverage

- name: Upload Coverage
  uses: codecov/codecov-action@v3
  with:
    files: ./web/coverage/coverage-final.json
```

## Resources

- [Vitest Documentation](https://vitest.dev/)
- [Testing Library - Svelte](https://testing-library.com/docs/svelte-testing-library/intro)
- [Testing Library - Queries](https://testing-library.com/docs/queries/about)
- [jest-dom Matchers](https://github.com/testing-library/jest-dom)

## Troubleshooting

### Tests not found
- Ensure test files match pattern: `*.test.ts` or `*.spec.ts`
- Check `vite.config.ts` includes pattern

### Import errors
- Verify aliases in `vite.config.ts` match `tsconfig.json`
- Check SvelteKit modules are mocked

### DOM not available
- Ensure `environment: 'jsdom'` in vite.config.ts
- Import setup file correctly

### localStorage errors
- Check `src/tests/setup.ts` is loaded
- Verify setupFiles in vite.config.ts

## Need Help?

1. Check test output for specific error messages
2. Review existing test files for patterns
3. Consult Vitest documentation
4. Check `src/tests/setup.ts` for global configuration
