<script lang="ts">
	import '../app.css';
	import { page } from '$app/state';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const tabs = [
		{ href: '/', label: 'Overview', icon: '📊' },
		{ href: '/budget', label: 'Budget', icon: '💰' },
		{ href: '/trends', label: 'Trends', icon: '📉' },
		{ href: '/investments', label: 'Investments', icon: '📈' },
		{ href: '/goals', label: 'Goals', icon: '🎯' },
		{ href: '/insights', label: 'Insights', icon: '💡' },
		{ href: '/config', label: 'Config', icon: '⚙️' },
	];

	function isActive(href: string): boolean {
		if (href === '/') return page.url.pathname === '/';
		return page.url.pathname.startsWith(href);
	}
</script>

<div class="min-h-screen">
	<!-- Header -->
	<header class="bg-slate-800 border-b border-slate-700">
		<div class="max-w-7xl mx-auto px-4 py-4">
			<div class="flex items-center justify-between">
				<h1 class="text-2xl font-bold text-white flex items-center gap-2">
					<span>💵</span>
					<span>Finance Agent</span>
				</h1>
				<div class="text-sm text-slate-400">
					Local-first financial tracking
				</div>
			</div>
		</div>
	</header>

	<!-- Navigation Tabs -->
	<nav class="bg-slate-800/50 border-b border-slate-700">
		<div class="max-w-7xl mx-auto px-4">
			<div class="flex gap-1 py-2">
				{#each tabs as tab}
					<a
						href={tab.href}
						class="tab {isActive(tab.href) ? 'tab-active' : 'tab-inactive'}"
					>
						<span class="mr-1">{tab.icon}</span>
						{tab.label}
					</a>
				{/each}
			</div>
		</div>
	</nav>

	<!-- Main Content -->
	<main class="max-w-7xl mx-auto px-4 py-6">
		{@render children()}
	</main>

	<!-- Footer -->
	<footer class="border-t border-slate-700 mt-8">
		<div class="max-w-7xl mx-auto px-4 py-4 text-center text-slate-500 text-sm">
			Finance Agent - Local-first tracking
		</div>
	</footer>
</div>
