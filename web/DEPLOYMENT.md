# 400Stream Frontend Deployment Guide

This guide covers deploying the 400Stream frontend (SvelteKit application) in various environments.

## Table of Contents

- [Environment Variables](#environment-variables)
- [Development Setup](#development-setup)
- [Production Build](#production-build)
- [Deployment Scenarios](#deployment-scenarios)
- [Docker Deployment](#docker-deployment)
- [Troubleshooting](#troubleshooting)

## Environment Variables

The frontend uses environment variables for configuration. Copy `.env.example` to `.env` and configure as needed.

### Available Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PUBLIC_API_URL` | Backend API server URL (server-side only) | `http://localhost:8080` | Yes (Production) |
| `PUBLIC_API_BASE_PATH` | API base path (browser-accessible) | `/api/v1` | No |

### Environment Variable Details

#### `PUBLIC_API_URL`

This variable configures the backend API URL used by the **server-side proxy** in `src/hooks.server.ts`.

- **Development**: `http://localhost:8080` (Go API server)
- **Production**: Full URL to your API server (e.g., `https://api.400stream.com`)
- **Docker**: `http://api:8080` (internal Docker network)

**Important**: This variable is only used on the server side and is NOT exposed to the browser.

#### `PUBLIC_API_BASE_PATH`

Optional. Overrides the API base path used by the frontend API client.

- **Default**: `/api/v1`
- **Use case**: If your API uses a different base path or versioning scheme

## Development Setup

1. Copy environment file:
   ```bash
   cd web
   cp .env.example .env
   ```

2. Install dependencies:
   ```bash
   npm install
   ```

3. Start development server:
   ```bash
   npm run dev
   ```

4. The app will be available at `http://localhost:5173`

### Development Architecture

In development mode:
- Frontend runs on port 5173 (Vite dev server)
- API calls go to `/api/v1/*` (relative URLs)
- SvelteKit's `hooks.server.ts` proxies requests to `http://localhost:8080`
- Backend API must be running on port 8080

```
Browser → http://localhost:5173/api/v1/auth/login
          ↓ (proxied by hooks.server.ts)
          → http://localhost:8080/api/v1/auth/login
```

## Production Build

### Build Steps

1. Set production environment variables:
   ```bash
   export PUBLIC_API_URL=https://api.400stream.com
   ```

2. Build the application:
   ```bash
   npm run build
   ```

3. The build output will be in `./build/`

### Running Production Build

Using Node.js adapter (default):

```bash
cd build
node index.js
```

Or use the provided script:

```bash
npm run preview
```

### Production Architecture

In production:
- Frontend runs on port 3000 (Node.js server)
- API calls still go to `/api/v1/*` (relative URLs)
- SvelteKit server proxies to the backend API configured via `PUBLIC_API_URL`

```
Browser → https://400stream.com/api/v1/auth/login
          ↓ (proxied by SvelteKit server)
          → https://api.400stream.com/api/v1/auth/login
```

## Deployment Scenarios

### Scenario 1: Frontend and Backend on Same Host

If both services run on the same server:

```bash
# .env
PUBLIC_API_URL=http://localhost:8080
```

```
Frontend: https://400stream.com:3000
Backend:  http://localhost:8080 (internal only)
```

Use a reverse proxy (nginx, Caddy) to route:
- `400stream.com/*` → Frontend (port 3000)
- Backend accessible only via frontend proxy

### Scenario 2: Frontend and Backend on Different Hosts

If services run on separate servers:

```bash
# .env
PUBLIC_API_URL=https://api.400stream.com
```

```
Frontend: https://app.400stream.com (port 3000)
Backend:  https://api.400stream.com (port 8080)
```

Ensure:
- Backend is accessible from frontend server
- CORS is properly configured on backend
- SSL/TLS certificates are valid

### Scenario 3: Behind API Gateway

If using an API gateway or load balancer:

```bash
# .env
PUBLIC_API_URL=http://internal-api-gateway:8080
```

```
Browser → https://400stream.com
          ↓
API Gateway → Frontend (port 3000)
          ↓
          → Backend (port 8080)
```

### Scenario 4: Kubernetes/Docker Compose

Using service discovery:

```bash
# .env
PUBLIC_API_URL=http://api:8080
```

```yaml
# docker-compose.yml
services:
  web:
    environment:
      - PUBLIC_API_URL=http://api:8080
  api:
    # Backend service
```

## Docker Deployment

### Using Docker Compose

The project includes Docker Compose configuration:

```bash
# Start full stack
docker compose up -d

# Frontend will be available on port 3000
# Backend on port 8080
```

### Environment Variables in Docker

Set in `docker-compose.yml`:

```yaml
services:
  web:
    environment:
      - PUBLIC_API_URL=http://api:8080
      - NODE_ENV=production
```

Or use `.env` file (automatically loaded by Docker Compose):

```bash
# .env
PUBLIC_API_URL=http://api:8080
NODE_ENV=production
```

### Custom Dockerfile

If building a custom image:

```dockerfile
FROM node:20-alpine

WORKDIR /app

# Copy package files
COPY package*.json ./
RUN npm ci --only=production

# Copy built application
COPY build ./build

# Set environment variables
ENV PUBLIC_API_URL=http://api:8080
ENV PORT=3000

EXPOSE 3000

CMD ["node", "build"]
```

Build and run:

```bash
docker build -t 400stream-web .
docker run -p 3000:3000 \
  -e PUBLIC_API_URL=http://api:8080 \
  400stream-web
```

## Troubleshooting

### Issue: API requests fail with CORS errors

**Solution**: Ensure the backend API has proper CORS configuration. Check `config.yaml`:

```yaml
server:
  allowed_origins:
    - "https://400stream.com"
    - "http://localhost:5173"  # Development
```

### Issue: API requests show "Cannot connect to server"

**Possible causes**:
1. Backend is not running
2. `PUBLIC_API_URL` is incorrect
3. Network connectivity issues
4. Firewall blocking requests

**Debug steps**:
```bash
# Check if backend is accessible from frontend server
curl http://localhost:8080/api/v1/health

# Check Docker network (if using Docker)
docker network inspect 400stream_default

# Check container logs
docker compose logs api
```

### Issue: Environment variables not being applied

**Solutions**:
1. Ensure variables are set before building:
   ```bash
   export PUBLIC_API_URL=https://api.400stream.com
   npm run build
   ```

2. For Docker, check `docker-compose.yml` or pass via command:
   ```bash
   docker compose up -d -e PUBLIC_API_URL=http://api:8080
   ```

3. Verify variables are loaded:
   ```bash
   # In container
   printenv | grep PUBLIC
   ```

### Issue: 404 errors on page refresh

**Cause**: Server not configured for SPA routing.

**Solution**: Ensure SvelteKit's Node adapter is being used (already configured in `svelte.config.js`). This handles routing automatically.

### Issue: Build fails

**Common causes**:
1. Missing dependencies: `npm install`
2. TypeScript errors: `npm run check`
3. Node version mismatch: Use Node 18+

```bash
# Check Node version
node --version

# Should be >= 18.0.0
```

## Additional Resources

- [SvelteKit Documentation](https://kit.svelte.dev/docs)
- [SvelteKit Adapter Node](https://github.com/sveltejs/kit/tree/master/packages/adapter-node)
- [Environment Variables in SvelteKit](https://kit.svelte.dev/docs/modules#$env-static-public)

## Security Considerations

1. **Never commit `.env` files** - They may contain sensitive URLs or tokens
2. **Use HTTPS in production** - Especially for authentication endpoints
3. **Validate PUBLIC_API_URL** - Ensure it points to your actual backend
4. **Rate limiting** - Configure backend rate limits appropriately
5. **CORS** - Restrict allowed origins in production

## Performance Tips

1. **Use a CDN** - Serve static assets via CDN in production
2. **Enable compression** - Use gzip/brotli compression
3. **Reverse proxy** - Use nginx/Caddy for better performance
4. **Connection pooling** - Configure HTTP keep-alive
5. **Monitoring** - Monitor API response times and errors

## Support

For issues or questions:
- Check the main `CLAUDE.md` for architecture details
- Review `README.md` for general project information
- Check Docker logs: `docker compose logs web`
