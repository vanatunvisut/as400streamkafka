# Route Guards

This directory contains authentication and authorization guards for protecting routes.

## Auth Guard

The `auth.ts` file provides utilities for protecting routes and checking user permissions.

### Usage

#### Basic Route Protection

To protect a route, use the `requireAuth()` function in your route's `+page.ts` or `+page.svelte`:

**Option 1: In `+page.ts` (Recommended)**

```typescript
// src/routes/protected-route/+page.ts
import { requireAuth } from '$lib/guards/auth';

export async function load() {
	// This will redirect to login if not authenticated
	await requireAuth();

	// Your route logic here
	return {
		// ... your data
	};
}
```

**Option 2: In `+page.svelte`**

```typescript
// src/routes/protected-route/+page.svelte
<script lang="ts">
	import { onMount } from 'svelte';
	import { requireAuth } from '$lib/guards/auth';

	onMount(async () => {
		await requireAuth();
	});
</script>
```

#### Role-Based Access Control

To check if a user has a required role:

```typescript
import { requireAuth, requireRole } from '$lib/guards/auth';

export async function load() {
	// Check authentication
	await requireAuth();

	// Check role
	if (!requireRole('admin')) {
		throw error(403, 'Forbidden: Admin access required');
	}

	return {
		// ... admin data
	};
}
```

### Role Hierarchy

The system uses a hierarchical role system:
- `admin` (level 3) - Full access
- `user` (level 2) - Standard user access
- `viewer` (level 1) - Read-only access

Users with higher-level roles can access routes requiring lower-level roles.

### Redirect Flow

1. User tries to access protected route
2. If not authenticated:
   - Current URL is stored in `sessionStorage`
   - User is redirected to `/login`
   - Message is displayed: "Please log in to continue."
3. After successful login:
   - User is redirected back to the original URL
   - If no stored URL, redirects to dashboard (`/`)

### Token Expiration

When a token expires:
1. API client detects 401 response
2. Tokens are cleared from `localStorage`
3. Message is stored in `sessionStorage`: "Your session has expired. Please log in again."
4. User is redirected to `/login`
5. Message is displayed on login page
6. After login, user can continue their session

## Functions

### `requireAuth(): Promise<boolean>`
Checks if the user is authenticated. Redirects to login if not.

**Returns:** `true` if authenticated, `false` if redirected to login

**Side Effects:**
- Stores redirect URL in sessionStorage
- Redirects to `/login` if not authenticated

### `requireRole(requiredRole: string): boolean`
Checks if the current user has the required role or higher.

**Parameters:**
- `requiredRole` - The minimum role required ('admin', 'user', or 'viewer')

**Returns:** `true` if user has sufficient role, `false` otherwise

### `redirectAfterLogin(): void`
Redirects to the originally intended destination after login.

**Behavior:**
- Checks for stored redirect URL in sessionStorage
- Redirects to stored URL if available
- Otherwise redirects to dashboard (`/`)
- Clears the stored URL from sessionStorage

## Implementation Details

### Current Route Protection

The application uses a multi-layer approach:

1. **Global Layout (`/src/routes/+layout.ts`)**: Checks authentication on every route load
2. **Loading State (`/src/routes/+layout.svelte`)**: Shows loading screen during auth check
3. **Auth Store (`/src/lib/stores/auth.ts`)**: Manages authentication state
4. **API Client (`/src/lib/utils/api.ts`)**: Handles 401 responses and token cleanup
5. **Route Guards (`/src/lib/guards/auth.ts`)**: Provides utility functions for route protection

### Public Routes

The following routes are publicly accessible:
- `/login` - Login page

All other routes require authentication.

### Preventing Flash of Content

The layout uses a loading state to prevent flashing protected content:

```svelte
{#if $auth.loading}
	<!-- Loading spinner -->
{:else if isLoginPage}
	<!-- Login page -->
{:else}
	<!-- Protected content -->
{/if}
```

This ensures users never see protected content before authentication is verified.
