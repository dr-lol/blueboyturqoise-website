<script lang="ts">
	import { onMount } from 'svelte';

	const API_BASE = 'http://localhost:8080';

	let loading = $state(true);
	let accounts: { id: number; name: string; type: string; balance: number }[] = $state([]);
	let holdings: { account: string; symbol: string; name: string; shares: number; value: number; assetClass: string }[] = $state([]);
	let allocation: { assetClass: string; target: number; actual: number; value: number }[] = $state([]);
	let contributions: { accountType: string; accountName: string; limit: number; contributed: number; remaining: number; pct: number }[] = $state([]);

	onMount(async () => {
		try {
			const [accRes, holdRes, allocRes, contribRes] = await Promise.all([
				fetch(`${API_BASE}/api/accounts`),
				fetch(`${API_BASE}/api/holdings`),
				fetch(`${API_BASE}/api/allocation`),
				fetch(`${API_BASE}/api/contributions`),
			]);

			if (accRes.ok) accounts = await accRes.json();
			if (holdRes.ok) holdings = await holdRes.json();
			if (allocRes.ok) allocation = await allocRes.json();
			if (contribRes.ok) contributions = await contribRes.json();

			loading = false;
		} catch (e) {
			loading = false;
		}
	});

	function formatMoney(amount: number): string {
		if (amount >= 10000) return `$${(amount / 1000).toFixed(1)}k`;
		return `$${amount.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
	}

	// Filter to investment accounts
	let investmentAccounts = $derived(
		accounts.filter(a => ['401k', 'roth_ira', 'brokerage', 'hsa'].includes(a.type))
	);

	let totalPortfolio = $derived(
		investmentAccounts.reduce((sum, a) => sum + a.balance, 0)
	);

	// Group holdings by account
	let holdingsByAccount = $derived(
		holdings.reduce((acc, h) => {
			if (!acc[h.account]) acc[h.account] = [];
			acc[h.account].push(h);
			return acc;
		}, {} as Record<string, typeof holdings>)
	);

	// Tax-advantaged accounts for contribution tracking
	const taxAdvantaged = ['roth_ira', 'hsa', '401k'];

	// Asset class display
	const classLabels: Record<string, string> = {
		us_stocks: 'US Stocks',
		international: 'International',
		bonds: 'Bonds',
		cash: 'Cash',
		other: 'Other/Target Date',
	};

	const classColors: Record<string, string> = {
		us_stocks: '#3B82F6',
		international: '#8B5CF6',
		bonds: '#14B8A6',
		cash: '#6B7280',
		other: '#EC4899',
	};
</script>

<div class="space-y-6">
	<div>
		<h2 class="text-2xl font-bold text-white">Investments</h2>
		<p class="text-slate-400">Portfolio overview and allocation</p>
	</div>

	{#if loading}
		<div class="card text-center py-12">
			<div class="text-slate-400">Loading...</div>
		</div>
	{:else}
		<!-- Portfolio Summary -->
		<div class="grid grid-cols-1 md:grid-cols-5 gap-4">
			<div class="card">
				<div class="text-slate-400 text-sm">Total Portfolio</div>
				<div class="text-2xl font-bold text-white">{formatMoney(totalPortfolio)}</div>
			</div>
			{#each investmentAccounts as account}
				<div class="card">
					<div class="text-slate-400 text-sm">{account.type.replace('_', ' ').toUpperCase()}</div>
					<div class="text-xl font-bold text-white">{formatMoney(account.balance)}</div>
					<div class="text-xs text-slate-500">{account.name}</div>
				</div>
			{/each}
		</div>

		<!-- Allocation & Contributions -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
			<!-- Asset Allocation -->
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Asset Allocation</h3>
				{#if allocation.length > 0}
					<div class="space-y-4">
						{#each [...allocation].sort((a, b) => b.value - a.value) as a}
							{@const drift = a.actual - a.target}
							<div>
								<div class="flex justify-between text-sm mb-1">
									<span class="text-white">{classLabels[a.assetClass] || a.assetClass}</span>
									<div class="flex gap-4">
										<span class="text-slate-400">Target: {a.target.toFixed(0)}%</span>
										<span class="{Math.abs(drift) > 5 ? 'text-amber-400' : 'text-slate-400'}">
											Actual: {a.actual.toFixed(1)}%
											{#if drift > 0.5}
												<span class="text-amber-400">(+{drift.toFixed(1)}%)</span>
											{:else if drift < -0.5}
												<span class="text-blue-400">({drift.toFixed(1)}%)</span>
											{/if}
										</span>
									</div>
								</div>
								<div class="flex gap-1 h-5">
									<div
										class="rounded"
										style="width: {Math.min(a.actual, 100)}%; background-color: {classColors[a.assetClass] || '#6B7280'}"
									></div>
									{#if a.target > a.actual}
										<div
											class="rounded border-2 border-dashed opacity-30"
											style="width: {a.target - a.actual}%; border-color: {classColors[a.assetClass] || '#6B7280'}"
										></div>
									{/if}
								</div>
								<div class="text-xs text-slate-500 mt-1">{formatMoney(a.value)}</div>
							</div>
						{/each}
					</div>
				{:else}
					<div class="text-slate-500">No allocation data</div>
				{/if}
			</div>

			<!-- Contribution Tracker -->
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">2026 YTD Contributions</h3>
				<div class="space-y-4">
					{#each contributions.filter(c => c.limit > 0) as contrib}
						<div>
							<div class="flex justify-between text-sm mb-1">
								<span class="text-white">{contrib.accountName}</span>
								<span class="{contrib.remaining > 0 ? 'text-green-400' : 'text-amber-400'}">
									{#if contrib.remaining > 0}
										${contrib.remaining.toLocaleString(undefined, {maximumFractionDigits: 0})} remaining
									{:else}
										Maxed out!
									{/if}
								</span>
							</div>
							<div class="progress-bar">
								<div class="progress-fill {contrib.pct >= 100 ? 'bg-green-500' : 'bg-blue-500'}" style="width: {Math.min(contrib.pct, 100)}%"></div>
							</div>
							<div class="flex justify-between text-xs text-slate-500 mt-1">
								<span>${contrib.contributed.toLocaleString(undefined, {maximumFractionDigits: 0})} contributed</span>
								<span>Limit: ${contrib.limit.toLocaleString()}/year</span>
							</div>
						</div>
					{/each}
					<!-- Brokerage (no limit) -->
					{#each contributions.filter(c => c.limit === 0 && c.contributed > 0) as contrib}
						<div>
							<div class="flex justify-between text-sm mb-1">
								<span class="text-white">{contrib.accountName}</span>
								<span class="text-slate-400">No limit</span>
							</div>
							<div class="text-xs text-slate-500">
								${contrib.contributed.toLocaleString(undefined, {maximumFractionDigits: 0})} invested YTD
							</div>
						</div>
					{/each}
					{#if contributions.some(c => c.accountType === '401k' && c.contributed === 0)}
						<div class="text-xs text-slate-500 mt-2 italic">
							* 401(k) contributions come from payroll and aren't tracked here
						</div>
					{/if}
				</div>
			</div>
		</div>

		<!-- Holdings by Account -->
		<div class="card">
			<h3 class="text-lg font-semibold text-white mb-4">Holdings by Account</h3>
			<div class="grid grid-cols-1 lg:grid-cols-2 xl:grid-cols-3 gap-6">
				{#each Object.entries(holdingsByAccount) as [accountName, accountHoldings]}
					<div class="bg-slate-800/50 rounded-lg p-4">
						<h4 class="text-white font-medium mb-3">{accountName}</h4>
						<div class="space-y-2 max-h-64 overflow-y-auto">
							{#each [...accountHoldings].sort((a, b) => b.value - a.value) as h}
								<div class="flex justify-between items-center py-1 border-b border-slate-700/50 last:border-0">
									<div>
										<div class="text-white font-mono text-sm">{h.symbol}</div>
										<div class="text-xs text-slate-500">{h.shares.toFixed(2)} shares</div>
									</div>
									<div class="text-right">
										<div class="text-white text-sm">{formatMoney(h.value)}</div>
									</div>
								</div>
							{/each}
						</div>
						<div class="mt-3 pt-2 border-t border-slate-700 flex justify-between">
							<span class="text-slate-400 text-sm">Total</span>
							<span class="text-white font-medium">
								{formatMoney(accountHoldings.reduce((s, h) => s + h.value, 0))}
							</span>
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>
