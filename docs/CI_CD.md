# CI/CD Documentation

This document explains the CI/CD pipelines for the 400Stream project.

## Table of Contents

- [Overview](#overview)
- [Workflows](#workflows)
- [Branch Protection](#branch-protection)
- [Secrets Configuration](#secrets-configuration)
- [How to Release](#how-to-release)
- [Debugging Failed Builds](#debugging-failed-builds)
- [Status Badges](#status-badges)

## Overview

400Stream uses GitHub Actions for continuous integration and deployment. We have three main workflows:

1. **CI** - Runs on every push and pull request
2. **Build** - Builds and pushes Docker images on tag creation
3. **Release** - Creates GitHub releases with binaries

## Workflows

### 1. CI Workflow (`.github/workflows/ci.yml`)

**Triggers:**
- Push to `main` or `develop` branches
- Pull requests to `main` or `develop` branches

**Jobs:**

#### Backend (Go)
- **Matrix Strategy**: Tests against Go 1.19, 1.20, 1.21, 1.22
- **Steps:**
  - Checkout code
  - Set up Go with caching
  - Download and verify dependencies
  - Run tests with race detector
  - Generate coverage report (Go 1.22 only)
  - Upload coverage to Codecov (Go 1.22 only)
  - Archive coverage artifacts

#### Backend Lint
- Run golangci-lint with 10-minute timeout
- Check code formatting with `gofmt`
- Fail if any files are not properly formatted

#### Backend Build
- Build API binary using `make build-api`
- Upload binary as artifact (retained for 7 days)

#### Frontend (SvelteKit)
- **Matrix Strategy**: Tests against Node.js 18, 20, 21
- **Steps:**
  - Checkout code
  - Set up Node.js with NPM cache
  - Install dependencies with `npm ci`
  - Run type checking (`npm run check`)
  - Run linter (`npm run lint`)
  - Run tests (`npm run test`)
  - Generate coverage report (Node 20 only)
  - Upload coverage to Codecov (Node 20 only)

#### Frontend Build
- Build production bundle with `npm run build`
- Upload build artifacts (retained for 7 days)

#### JT400 Connector (Java)
- **Matrix Strategy**: Tests against Java 11, 17, 21
- **Steps:**
  - Checkout code
  - Set up JDK with Maven cache
  - Build with Maven
  - Run tests
  - Upload JAR artifact (Java 21 only)

#### Docker Build Verification
- Build all Docker images (API, CDC, Web, Connector)
- Uses GitHub Actions cache for faster builds
- Does NOT push images (verification only)

#### CI Success Gate
- Aggregates results from all jobs
- Fails if any job fails or is cancelled
- Required for branch protection

**Optimizations:**
- Parallel execution of independent jobs
- Aggressive caching (Go modules, NPM packages, Maven dependencies)
- Build cache for Docker images
- Concurrency control to cancel outdated runs

### 2. Build Workflow (`.github/workflows/build.yml`)

**Triggers:**
- Push to tags matching `v*.*.*` (e.g., `v1.0.0`)
- Manual workflow dispatch

**Jobs:**

#### Build and Push Docker Images
- **Matrix Strategy**: Builds API, CDC, Web, Connector services
- **Steps:**
  - Checkout code
  - Set up Docker Buildx
  - Log in to GitHub Container Registry
  - Extract metadata (tags, labels)
  - Build and push multi-platform images (linux/amd64, linux/arm64)

**Image Tags:**
- `v1.0.0` (exact version)
- `v1.0` (major.minor)
- `v1` (major)
- `latest` (for default branch)
- `main-abc1234` (branch-sha)

**Build Arguments:**
- `VERSION` - Git tag name
- `BUILD_DATE` - Commit timestamp
- `GIT_COMMIT` - Full commit SHA

#### Verify Images
- Pull and inspect all built images
- Ensure images are accessible
- Create summary with image names

#### Create Deployment Manifest
- Generate versioned `docker-compose.yml`
- Includes all service configurations
- Upload as artifact (retained for 90 days)

### 3. Release Workflow (`.github/workflows/release.yml`)

**Triggers:**
- Push to tags matching `v*.*.*`
- Manual workflow dispatch

**Jobs:**

#### Build Binaries
- **Matrix Strategy**:
  - linux/amd64, linux/arm64
  - darwin/amd64, darwin/arm64
  - windows/amd64
- **Steps:**
  - Build API binary for each platform
  - Embed version and build time
  - Upload platform-specific artifacts

#### Build JT400 Connector
- Build JAR with Maven
- Rename with version tag
- Upload as artifact

#### Generate Changelog
- Compare current tag with previous tag
- Categorize commits:
  - Features (feat:, feature:)
  - Bug Fixes (fix:, bug:)
  - Performance (perf:, performance:)
  - Documentation (docs:, doc:)
  - Other changes
- Generate full changelog link

#### Create GitHub Release
- Download all artifacts
- Organize release assets
- Generate SHA256 checksums
- Create release with:
  - Generated changelog
  - All binaries (Linux, macOS, Windows)
  - JT400 Connector JAR
  - Deployment manifest
  - Checksums file
- Mark as prerelease if tag contains alpha/beta/rc

#### Notify Release
- Create GitHub Step Summary
- Include release information
- Provide Docker pull commands
- Include deployment instructions

## Branch Protection

Recommended branch protection rules for `main` and `develop`:

### Required Status Checks
Enable the following checks before merging:

```
CI Success
backend (1.19)
backend (1.20)
backend (1.21)
backend (1.22)
backend-lint
backend-build
frontend (18)
frontend (20)
frontend (21)
frontend-build
connector (11)
connector (17)
connector (21)
docker-build
```

### Branch Protection Settings
```yaml
# .github/branch-protection.yml (example for discussion)
main:
  required_status_checks:
    strict: true  # Require branches to be up to date
    contexts:
      - "CI Success"

  required_pull_request_reviews:
    required_approving_review_count: 1
    dismiss_stale_reviews: true
    require_code_owner_reviews: true

  enforce_admins: true
  required_linear_history: true
  allow_force_pushes: false
  allow_deletions: false

develop:
  required_status_checks:
    strict: true
    contexts:
      - "CI Success"

  required_pull_request_reviews:
    required_approving_review_count: 1
    dismiss_stale_reviews: false
```

### How to Enable

1. Go to repository Settings
2. Click "Branches" in sidebar
3. Click "Add rule" for each branch
4. Configure as shown above
5. Click "Create" or "Save changes"

## Secrets Configuration

### Required Secrets

#### Automatic Secrets (No Configuration Needed)
- `GITHUB_TOKEN` - Automatically provided by GitHub Actions
  - Used for: Package registry authentication, creating releases

#### Optional Secrets
- `CODECOV_TOKEN` - Codecov integration
  - Get from: https://codecov.io/
  - Used for: Uploading test coverage reports
  - Note: Failure is non-blocking (fail_ci_if_error: false)

### How to Add Secrets

1. Go to repository Settings
2. Click "Secrets and variables" > "Actions"
3. Click "New repository secret"
4. Enter name and value
5. Click "Add secret"

### Environment-Specific Secrets

For production deployments, you may need:
- `DATABASE_DSN` - Database connection string
- `ENCRYPTION_KEY` - 32-byte encryption key
- `JWT_SECRET` - JWT signing secret
- `POSTGRES_PASSWORD` - PostgreSQL password

**Note:** These are configured in your deployment environment, not in GitHub Actions secrets.

## How to Release

### Semantic Versioning

We follow [Semantic Versioning](https://semver.org/):
- **MAJOR** version (v2.0.0) - Incompatible API changes
- **MINOR** version (v1.1.0) - New backwards-compatible features
- **PATCH** version (v1.0.1) - Backwards-compatible bug fixes

### Pre-release Tags
- `v1.0.0-alpha.1` - Alpha release
- `v1.0.0-beta.1` - Beta release
- `v1.0.0-rc.1` - Release candidate

### Release Process

#### 1. Prepare for Release

```bash
# Ensure you're on main branch
git checkout main
git pull origin main

# Run tests locally
make test
cd web && npm test && cd ..

# Check that everything builds
make build
cd web && npm run build && cd ..
```

#### 2. Create and Push Tag

```bash
# Create annotated tag
git tag -a v1.0.0 -m "Release v1.0.0"

# Push tag to trigger workflows
git push origin v1.0.0
```

#### 3. Monitor Workflows

1. Go to repository Actions tab
2. Watch the following workflows:
   - **Build and Push Docker Images** (builds and pushes images)
   - **Release** (creates GitHub release with binaries)

#### 4. Verify Release

After workflows complete:

1. **Check Docker Images:**
```bash
# Pull images from GitHub Container Registry
docker pull ghcr.io/your-org/datasync-api:v1.0.0
docker pull ghcr.io/your-org/datasync-web:v1.0.0
docker pull ghcr.io/your-org/datasync-connector:v1.0.0
```

2. **Check GitHub Release:**
   - Go to repository Releases page
   - Verify all binaries are attached:
     - `datasync-api-linux-amd64`
     - `datasync-api-linux-arm64`
     - `datasync-api-darwin-amd64`
     - `datasync-api-darwin-arm64`
     - `datasync-api-windows-amd64.exe`
     - `jt400-connector-v1.0.0.jar`
     - `docker-compose.v1.0.0.yml`
     - `checksums.txt`

#### 5. Announce Release

Update the following:
- Repository README.md with latest version
- Changelog or Release Notes
- Notify team via Slack/Email

### Hotfix Release

For urgent bug fixes:

```bash
# Create hotfix branch from tag
git checkout -b hotfix/v1.0.1 v1.0.0

# Make fixes
git commit -m "fix: critical bug"

# Merge to main
git checkout main
git merge hotfix/v1.0.1

# Create new tag
git tag -a v1.0.1 -m "Hotfix v1.0.1"
git push origin main v1.0.1
```

## Debugging Failed Builds

### Common Issues

#### 1. Test Failures

**Symptom:** CI workflow fails at test step

**Debug Steps:**
```bash
# Run tests locally
make test

# Run with verbose output
go test -v ./...

# Run specific package
go test -v ./internal/services

# Run with race detector
go test -race ./...
```

**Common Causes:**
- Race conditions (caught by `-race` flag)
- Flaky tests (timing issues)
- Environment-specific behavior

#### 2. Lint Failures

**Symptom:** Backend lint job fails

**Debug Steps:**
```bash
# Run linter locally
make lint

# Check formatting
make fmt

# Auto-fix issues
golangci-lint run --fix
```

**Common Causes:**
- Unformatted code
- Unused imports/variables
- Code complexity issues

#### 3. Docker Build Failures

**Symptom:** Docker build verification fails

**Debug Steps:**
```bash
# Build locally
docker build -f deploy/docker/Dockerfile.api -t datasync-api:test .

# Check build logs
docker build --progress=plain -f deploy/docker/Dockerfile.api .

# Test multi-stage build
docker build --target builder -f deploy/docker/Dockerfile.api .
```

**Common Causes:**
- Missing dependencies in Dockerfile
- Incorrect COPY paths
- Base image issues

#### 4. Frontend Build Failures

**Symptom:** Frontend build job fails

**Debug Steps:**
```bash
cd web

# Clean install
rm -rf node_modules package-lock.json
npm install

# Check TypeScript errors
npm run check

# Build with verbose output
npm run build -- --verbose
```

**Common Causes:**
- TypeScript errors
- Missing dependencies
- Build configuration issues

#### 5. Release Workflow Failures

**Symptom:** Release workflow fails

**Debug Steps:**

**Permissions Issue:**
```yaml
# Ensure workflow has correct permissions
permissions:
  contents: write
  packages: write
```

**Missing Tag:**
```bash
# Verify tag exists
git tag -l

# Recreate tag if needed
git tag -d v1.0.0
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin --force v1.0.0
```

### Viewing Workflow Logs

1. Go to repository **Actions** tab
2. Click on failed workflow run
3. Click on failed job
4. Expand failed step
5. Review error messages

### Re-running Failed Workflows

1. Go to failed workflow run
2. Click "Re-run failed jobs" or "Re-run all jobs"
3. Monitor progress

### Advanced Debugging

#### Enable Debug Logging

Add secrets to repository:
- `ACTIONS_RUNNER_DEBUG` = `true`
- `ACTIONS_STEP_DEBUG` = `true`

This enables verbose logging for all workflow steps.

#### Use `tmate` for Interactive Debugging

Add this step to workflow:

```yaml
- name: Setup tmate session
  if: failure()
  uses: mxschmitt/action-tmate@v3
  timeout-minutes: 30
```

This allows SSH access to the runner for debugging.

## Status Badges

Add these badges to your README.md:

```markdown
[![CI](https://github.com/your-org/datasync/workflows/CI/badge.svg)](https://github.com/your-org/datasync/actions/workflows/ci.yml)
[![Build](https://github.com/your-org/datasync/workflows/Build%20and%20Push%20Docker%20Images/badge.svg)](https://github.com/your-org/datasync/actions/workflows/build.yml)
[![Release](https://github.com/your-org/datasync/workflows/Release/badge.svg)](https://github.com/your-org/datasync/actions/workflows/release.yml)
[![codecov](https://codecov.io/gh/your-org/datasync/branch/main/graph/badge.svg)](https://codecov.io/gh/your-org/datasync)
```

Replace `your-org` with your actual GitHub organization/username.

## Best Practices

### Commit Messages

Use conventional commits for automatic changelog generation:

```
feat: add new feature
fix: resolve bug
docs: update documentation
chore: update dependencies
perf: improve performance
refactor: refactor code
test: add tests
```

### Pull Request Workflow

1. Create feature branch from `develop`
2. Make changes and commit
3. Push branch and create PR
4. Wait for CI to pass
5. Request review from code owners
6. Address review comments
7. Merge when approved and CI passes

### Dependency Updates

- Dependabot creates PRs weekly
- Review and test dependency updates
- Merge if CI passes
- Watch for breaking changes in major updates

### Docker Image Optimization

- Use multi-stage builds
- Layer caching with GitHub Actions cache
- Minimize image size
- Regular security scanning

## Troubleshooting Checklist

Before seeking help, check:

- [ ] Builds pass locally
- [ ] Tests pass locally
- [ ] Code is formatted (`make fmt`, `npm run format`)
- [ ] Linter passes (`make lint`, `npm run lint`)
- [ ] Dependencies are up to date (`go mod tidy`, `npm install`)
- [ ] Workflow logs reviewed
- [ ] Similar past issues checked
- [ ] Documentation reviewed

## Support

For CI/CD issues:
1. Check this documentation
2. Review workflow logs
3. Check GitHub Actions status page
4. Ask in team Slack channel
5. Open issue with full logs

## Additional Resources

- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [Docker Multi-platform Builds](https://docs.docker.com/build/building/multi-platform/)
- [Semantic Versioning](https://semver.org/)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [golangci-lint](https://golangci-lint.run/)
