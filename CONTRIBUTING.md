# Contributing to 400Stream

Thank you for considering contributing to 400Stream! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Coding Standards](#coding-standards)
- [Testing](#testing)
- [Pull Request Process](#pull-request-process)
- [Commit Message Guidelines](#commit-message-guidelines)
- [Branch Protection](#branch-protection)
- [CI/CD Pipeline](#cicd-pipeline)

## Code of Conduct

We expect all contributors to be respectful and professional. Please:
- Be welcoming to newcomers
- Respect differing viewpoints
- Accept constructive criticism gracefully
- Focus on what's best for the community

## Getting Started

### Prerequisites

- Go 1.19 or higher
- Node.js 18 or higher
- Docker and Docker Compose
- Git

### Setup Development Environment

1. **Fork the repository** on GitHub

2. **Clone your fork:**
```bash
git clone https://github.com/YOUR_USERNAME/datasync.git
cd datasync
```

3. **Add upstream remote:**
```bash
git remote add upstream https://github.com/ORIGINAL_OWNER/datasync.git
```

4. **Install development tools:**
```bash
make install-tools
```

5. **Start infrastructure:**
```bash
docker compose up -d postgres dragonfly
```

6. **Run database migrations:**
```bash
make db-migrate
```

7. **Install frontend dependencies:**
```bash
cd web && npm install
```

8. **Verify setup:**
```bash
# Run backend tests
make test

# Run frontend tests
cd web && npm test
```

## Development Workflow

### 1. Create a Feature Branch

```bash
# Update your main branch
git checkout main
git pull upstream main

# Create feature branch
git checkout -b feature/your-feature-name

# Or for bug fixes
git checkout -b fix/bug-description
```

### 2. Make Changes

- Write clean, readable code
- Follow coding standards (see below)
- Add tests for new features
- Update documentation as needed

### 3. Test Your Changes

```bash
# Backend
make test
make lint

# Frontend
cd web
npm test
npm run lint
npm run check  # TypeScript type checking

# Build verification
make build
cd web && npm run build
```

### 4. Commit Your Changes

Follow our [commit message guidelines](#commit-message-guidelines):

```bash
git add .
git commit -m "feat: add new feature"
```

### 5. Push and Create Pull Request

```bash
git push origin feature/your-feature-name
```

Then create a pull request on GitHub.

## Coding Standards

### Go (Backend)

#### Style Guide
- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting (enforced by CI)
- Use `golangci-lint` for linting

#### Best Practices
```go
// Good: Clear function names, documented
// GetUserByID retrieves a user by their ID
func (s *Service) GetUserByID(ctx context.Context, id string) (*User, error) {
    // Implementation
}

// Bad: Unclear naming, no documentation
func (s *Service) Get(id string) (*User, error) {
    // Implementation
}
```

#### Error Handling
```go
// Good: Wrap errors with context
if err != nil {
    return fmt.Errorf("failed to get user %s: %w", id, err)
}

// Bad: Return raw error
if err != nil {
    return err
}
```

#### Testing
- Write table-driven tests
- Use testify for assertions
- Mock external dependencies

```go
func TestGetUserByID(t *testing.T) {
    tests := []struct {
        name    string
        userID  string
        want    *User
        wantErr bool
    }{
        {
            name:   "valid user",
            userID: "123",
            want:   &User{ID: "123", Name: "Test"},
        },
        // More test cases...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := GetUserByID(tt.userID)
            if tt.wantErr {
                assert.Error(t, err)
                return
            }
            assert.NoError(t, err)
            assert.Equal(t, tt.want, got)
        })
    }
}
```

### TypeScript/JavaScript (Frontend)

#### Style Guide
- Use Prettier for formatting (enforced by CI)
- Use ESLint for linting
- Follow Svelte best practices

#### Best Practices
```typescript
// Good: Typed, clear interface
interface User {
  id: string;
  name: string;
  email: string;
}

async function getUser(id: string): Promise<User> {
  const response = await fetch(`/api/users/${id}`);
  if (!response.ok) {
    throw new Error(`Failed to fetch user: ${response.statusText}`);
  }
  return response.json();
}

// Bad: No types, poor error handling
async function getUser(id) {
  const response = await fetch(`/api/users/${id}`);
  return response.json();
}
```

#### Svelte Components
```svelte
<script lang="ts">
  // Props at top
  export let user: User;
  export let onUpdate: (user: User) => void;

  // State
  let isEditing = false;

  // Derived state
  $: fullName = `${user.firstName} ${user.lastName}`;

  // Functions
  function handleEdit() {
    isEditing = true;
  }
</script>

<!-- Clear, semantic HTML -->
<div class="user-card">
  <h2>{fullName}</h2>
  <p>{user.email}</p>
  <button on:click={handleEdit}>Edit</button>
</div>

<style>
  /* Component-scoped styles */
  .user-card {
    padding: 1rem;
    border: 1px solid var(--border-color);
  }
</style>
```

### Java (JT400 Connector)

#### Style Guide
- Follow [Google Java Style Guide](https://google.github.io/styleguide/javaguide.html)
- Use Maven for dependency management

#### Best Practices
```java
// Good: Clear naming, proper exception handling
public List<TableInfo> getTables(String library) throws SQLException {
    Objects.requireNonNull(library, "library must not be null");

    try (Connection conn = getConnection();
         PreparedStatement stmt = conn.prepareStatement(QUERY)) {

        stmt.setString(1, library);
        try (ResultSet rs = stmt.executeQuery()) {
            List<TableInfo> tables = new ArrayList<>();
            while (rs.next()) {
                tables.add(mapResultSetToTableInfo(rs));
            }
            return tables;
        }
    } catch (SQLException e) {
        logger.error("Failed to fetch tables for library: {}", library, e);
        throw new SQLException("Database query failed", e);
    }
}
```

## Testing

### Test Requirements

All new code must include tests:
- **Backend (Go)**: Unit tests with >80% coverage
- **Frontend (TypeScript)**: Component and integration tests
- **Java**: Unit tests for business logic

### Running Tests

```bash
# Backend
make test              # Run all tests
make test-coverage     # Generate coverage report

# Frontend
cd web
npm test               # Run tests once
npm run test:watch     # Run in watch mode
npm run test:coverage  # Generate coverage

# Java Connector
cd jt400-connector
mvn test
```

### Writing Good Tests

#### Test Naming
```go
// Good: Describes what is being tested and expected outcome
func TestGetUserByID_ValidID_ReturnsUser(t *testing.T) { }
func TestGetUserByID_InvalidID_ReturnsError(t *testing.T) { }

// Bad: Unclear what is being tested
func TestGetUser(t *testing.T) { }
func TestError(t *testing.T) { }
```

#### Test Coverage
- Cover happy path
- Cover error cases
- Cover edge cases (nil, empty, boundary values)
- Cover security scenarios

#### Test Independence
```go
// Good: Each test is independent
func TestGetUser(t *testing.T) {
    // Setup
    db := setupTestDB(t)
    defer db.Close()

    user := createTestUser(t, db)

    // Test
    result, err := GetUser(user.ID)

    // Assert
    assert.NoError(t, err)
    assert.Equal(t, user.ID, result.ID)

    // Cleanup
    deleteTestUser(t, db, user.ID)
}

// Bad: Tests depend on each other
var globalUser *User

func TestCreateUser(t *testing.T) {
    globalUser = CreateUser(...)  // Side effect
}

func TestGetUser(t *testing.T) {
    GetUser(globalUser.ID)  // Depends on previous test
}
```

## Pull Request Process

### Before Creating a PR

1. **Ensure all tests pass:**
```bash
make test
make lint
cd web && npm test && npm run lint
```

2. **Update documentation:**
- Update README.md if adding features
- Update API documentation
- Add comments to complex code

3. **Commit with conventional commits** (see below)

4. **Rebase on latest main:**
```bash
git fetch upstream
git rebase upstream/main
```

### Creating a PR

1. **Push your branch:**
```bash
git push origin feature/your-feature-name
```

2. **Create Pull Request on GitHub**
   - Use a clear, descriptive title
   - Fill out the PR template
   - Link related issues
   - Add screenshots for UI changes

3. **PR Template:**
```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
- [ ] Tests pass locally
- [ ] Added new tests
- [ ] Manual testing completed

## Checklist
- [ ] Code follows style guidelines
- [ ] Self-review completed
- [ ] Documentation updated
- [ ] No new warnings
```

### PR Requirements

Before merging, your PR must:
- ✅ Pass all CI checks (see [CI/CD Pipeline](#cicd-pipeline))
- ✅ Have at least 1 approving review
- ✅ Be up to date with main branch
- ✅ Have no merge conflicts
- ✅ Pass code owner review (if applicable)

### Review Process

1. **Automated Checks:** CI runs automatically
2. **Code Owner Review:** Assigned based on CODEOWNERS
3. **Address Feedback:** Make requested changes
4. **Re-request Review:** After addressing feedback
5. **Merge:** Once approved and CI passes

### After Merge

- Delete your feature branch (GitHub can do this automatically)
- Pull latest main: `git checkout main && git pull upstream main`

## Commit Message Guidelines

We use [Conventional Commits](https://www.conventionalcommits.org/) for automatic changelog generation.

### Format

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Types

- **feat**: New feature
- **fix**: Bug fix
- **docs**: Documentation only
- **style**: Code style (formatting, no code change)
- **refactor**: Code refactoring
- **perf**: Performance improvement
- **test**: Adding tests
- **chore**: Maintenance tasks
- **ci**: CI/CD changes

### Examples

```bash
# Feature
feat(api): add user authentication endpoint

# Bug fix
fix(cdc): resolve memory leak in connector

# Documentation
docs: update installation guide

# Breaking change
feat(api)!: change authentication to OAuth2

BREAKING CHANGE: Authentication now uses OAuth2 instead of JWT.
Users must update their authentication flow.

# With scope and body
feat(web): add dark mode toggle

Add user preference for dark mode. Persists selection
in localStorage and applies theme across all pages.

Closes #123
```

### Best Practices

- Use imperative mood ("add" not "added")
- Keep subject line under 50 characters
- Capitalize first letter
- No period at end of subject
- Separate subject and body with blank line
- Wrap body at 72 characters
- Reference issues and PRs in footer

## Branch Protection

The `main` and `develop` branches are protected with the following rules:

### Required Status Checks

All of these must pass before merging:
- ✅ CI Success (aggregate check)
- ✅ Backend tests (Go 1.19, 1.20, 1.21, 1.22)
- ✅ Backend lint
- ✅ Backend build
- ✅ Frontend tests (Node 18, 20, 21)
- ✅ Frontend build
- ✅ JT400 Connector (Java 11, 17, 21)
- ✅ Docker build verification

### Branch Rules

- **Require pull request reviews**: 1 approving review
- **Dismiss stale reviews**: Enabled on main
- **Require review from code owners**: Enabled
- **Require status checks to pass**: Enabled
- **Require branches to be up to date**: Enabled
- **Require linear history**: Enabled
- **No force pushes**: Disabled
- **No branch deletion**: Disabled

## CI/CD Pipeline

### Continuous Integration (CI)

**Triggers:**
- Every push to `main` or `develop`
- Every pull request to `main` or `develop`

**What It Does:**
1. Runs backend tests (Go 1.19, 1.20, 1.21, 1.22)
2. Runs backend linter (golangci-lint)
3. Builds backend binaries
4. Runs frontend tests (Node 18, 20, 21)
5. Runs frontend linter (Prettier, ESLint)
6. Builds frontend production bundle
7. Tests JT400 connector (Java 11, 17, 21)
8. Verifies Docker builds
9. Uploads coverage to Codecov

**Duration:** ~5-10 minutes

### Docker Build

**Triggers:**
- Push to tags matching `v*.*.*` (e.g., `v1.0.0`)

**What It Does:**
1. Builds Docker images for all services
2. Pushes to GitHub Container Registry
3. Tags with version numbers
4. Creates multi-platform builds (amd64, arm64)
5. Generates deployment manifest

### Release

**Triggers:**
- Push to tags matching `v*.*.*`

**What It Does:**
1. Builds binaries for multiple platforms
2. Builds JT400 connector JAR
3. Generates changelog from commits
4. Creates GitHub release
5. Attaches all binaries and manifests
6. Generates checksums

### Viewing CI Results

1. Go to **Pull Request** or **Commit**
2. Click **Details** next to status check
3. View logs and artifacts
4. Re-run failed jobs if needed

### Debugging CI Failures

See [CI/CD Documentation](docs/CI_CD.md#debugging-failed-builds) for detailed troubleshooting steps.

## Development Tips

### Hot Reload

```bash
# Backend (requires air)
make dev

# Frontend
cd web && npm run dev
```

### Database Migrations

```bash
# Apply migrations
make db-migrate

# Rollback last migration
make db-rollback

# Create new migration
touch db/migrations/$(date +%s)_description.up.sql
touch db/migrations/$(date +%s)_description.down.sql
```

### Docker Development

```bash
# Start infrastructure only
docker compose up -d postgres dragonfly

# Start with Kafka (for CDC testing)
docker compose --profile kafka up -d

# View logs
docker compose logs -f api

# Rebuild single service
docker compose build api
docker compose up -d api
```

## Getting Help

- **Documentation**: Check `docs/` directory
- **API Docs**: Run app and visit `/swagger/`
- **Issues**: Search existing issues or create new one
- **Discussions**: Use GitHub Discussions for questions

## License

By contributing, you agree that your contributions will be licensed under the same license as the project (MIT License).

## Thank You!

Your contributions make 400Stream better for everyone. We appreciate your time and effort! 🚀
