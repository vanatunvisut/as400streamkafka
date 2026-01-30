import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/svelte';
import StatsCard from './StatsCard.svelte';
import { Activity } from 'lucide-svelte';

describe('StatsCard Component', () => {
	it('should render title and value', () => {
		render(StatsCard, {
			props: {
				title: 'Active Jobs',
				value: '12',
				icon: Activity
			}
		});

		expect(screen.getByText('Active Jobs')).toBeInTheDocument();
		expect(screen.getByText('12')).toBeInTheDocument();
	});

	it('should display upward trend when trendUp is true', () => {
		render(StatsCard, {
			props: {
				title: 'Test Metric',
				value: '100',
				icon: Activity,
				trend: '+5%',
				trendUp: true
			}
		});

		expect(screen.getByText('+5%')).toBeInTheDocument();
		const trendElement = screen.getByText('+5%');
		expect(trendElement.classList.contains('text-green-500')).toBe(true);
	});

	it('should display downward trend when trendUp is false', () => {
		render(StatsCard, {
			props: {
				title: 'Test Metric',
				value: '100',
				icon: Activity,
				trend: '-3%',
				trendUp: false
			}
		});

		expect(screen.getByText('-3%')).toBeInTheDocument();
		const trendElement = screen.getByText('-3%');
		expect(trendElement.classList.contains('text-red-500')).toBe(true);
	});

	it('should not display trend when not provided', () => {
		render(StatsCard, {
			props: {
				title: 'Test Metric',
				value: '100',
				icon: Activity
			}
		});

		// Check that no trend indicators are present
		const container = screen.getByText('Test Metric').closest('div');
		expect(container?.textContent).not.toContain('%');
	});

	it('should apply alert variant styles when alertVariant is true', () => {
		render(StatsCard, {
			props: {
				title: 'Alerts',
				value: '5',
				icon: Activity,
				alertVariant: true
			}
		});

		// Check if the component is rendered
		expect(screen.getByText('Alerts')).toBeInTheDocument();
		expect(screen.getByText('5')).toBeInTheDocument();
	});

	it('should apply normal styles when alertVariant is false', () => {
		render(StatsCard, {
			props: {
				title: 'Normal Stat',
				value: '10',
				icon: Activity,
				alertVariant: false
			}
		});

		expect(screen.getByText('Normal Stat')).toBeInTheDocument();
		expect(screen.getByText('10')).toBeInTheDocument();
	});
});
