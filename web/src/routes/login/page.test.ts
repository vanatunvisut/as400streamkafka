import { describe, it, expect, beforeEach, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import LoginPage from './+page.svelte';

// Mock the SvelteKit modules
vi.mock('$app/navigation', () => ({
	goto: vi.fn()
}));

vi.mock('$app/environment', () => ({
	browser: true
}));

describe('Login Page', () => {
	beforeEach(() => {
		localStorage.clear();
		vi.clearAllMocks();
		global.fetch = vi.fn();
	});

	it('should render login form', () => {
		render(LoginPage);

		expect(screen.getByText('400Stream')).toBeInTheDocument();
		expect(screen.getByText('AS/400 to Kafka Replication Platform')).toBeInTheDocument();
		expect(screen.getByLabelText('Email')).toBeInTheDocument();
		expect(screen.getByLabelText('Password')).toBeInTheDocument();
		expect(screen.getByRole('button', { name: /sign in/i })).toBeInTheDocument();
	});

	it('should display default credentials hint', () => {
		render(LoginPage);

		expect(screen.getByText(/Default credentials/i)).toBeInTheDocument();
		expect(screen.getByText(/admin@400stream.local/i)).toBeInTheDocument();
	});

	it('should update email and password fields on input', async () => {
		render(LoginPage);

		const emailInput = screen.getByLabelText('Email') as HTMLInputElement;
		const passwordInput = screen.getByLabelText('Password') as HTMLInputElement;

		await fireEvent.input(emailInput, { target: { value: 'test@example.com' } });
		await fireEvent.input(passwordInput, { target: { value: 'password123' } });

		expect(emailInput.value).toBe('test@example.com');
		expect(passwordInput.value).toBe('password123');
	});

	it('should show loading state during login', async () => {
		render(LoginPage);

		// Setup a pending fetch
		global.fetch = vi.fn().mockImplementation(() =>
			new Promise(resolve => setTimeout(resolve, 1000))
		);

		const emailInput = screen.getByLabelText('Email') as HTMLInputElement;
		const passwordInput = screen.getByLabelText('Password') as HTMLInputElement;
		const submitButton = screen.getByRole('button', { name: /sign in/i });

		await fireEvent.input(emailInput, { target: { value: 'test@example.com' } });
		await fireEvent.input(passwordInput, { target: { value: 'password123' } });
		await fireEvent.click(submitButton);

		// Should show loading state
		expect(screen.getByText(/Signing in/i)).toBeInTheDocument();
	});

	it('should display error message on failed login', async () => {
		render(LoginPage);

		// Mock failed login
		global.fetch = vi.fn().mockResolvedValueOnce({
			ok: false,
			status: 401,
			json: async () => ({ error: 'Invalid credentials' })
		} as Response);

		const emailInput = screen.getByLabelText('Email') as HTMLInputElement;
		const passwordInput = screen.getByLabelText('Password') as HTMLInputElement;
		const submitButton = screen.getByRole('button', { name: /sign in/i });

		await fireEvent.input(emailInput, { target: { value: 'wrong@example.com' } });
		await fireEvent.input(passwordInput, { target: { value: 'wrongpassword' } });
		await fireEvent.click(submitButton);

		await waitFor(() => {
			expect(screen.getByText(/Invalid email or password/i)).toBeInTheDocument();
		});
	});

	it('should require email and password fields', () => {
		render(LoginPage);

		const emailInput = screen.getByLabelText('Email') as HTMLInputElement;
		const passwordInput = screen.getByLabelText('Password') as HTMLInputElement;

		expect(emailInput.required).toBe(true);
		expect(passwordInput.required).toBe(true);
	});
});
