<script lang="ts">
	import { onMount } from 'svelte';

	const API_BASE = 'http://localhost:8080';

	// State
	let loading = $state(true);
	let error = $state('');
	let syncing = $state(false);
	let syncResult = $state<{
		success: boolean;
		accountsUpdated: number;
		filesImported: number;
		transactionsNew: number;
		errors: string[];
	} | null>(null);

	let netWorth = $state({ assets: 0, liabilities: 0, total: 0 });
	let monthlyStats = $state({ income: 0, spent: 0, saved: 0, savingsRate: 0 });
	let budgetSummary = $state({
		needs: { budget: 0, spent: 0, pct: 0 },
		wants: { budget: 0, spent: 0, pct: 0 },
		savings: { budget: 0, spent: 0, pct: 0 },
	});
	let goals: { name: string; current: number; target: number; pct: number }[] = $state([]);
	let recentTransactions: { date: string; desc: string; category: string; amount: number }[] = $state([]);
	let alerts: { type: string; severity: string; message: string }[] = $state([]);

	onMount(async () => {
		try {
			// Fetch overview data
			const overviewRes = await fetch(`${API_BASE}/api/overview`);
			if (!overviewRes.ok) throw new Error('Failed to fetch overview');
			const overview = await overviewRes.json();

			netWorth = overview.netWorth;
			monthlyStats = overview.monthlyStats;
			budgetSummary = overview.budgetByType;

			// Fetch goals
			const goalsRes = await fetch(`${API_BASE}/api/goals`);
			if (goalsRes.ok) {
				goals = await goalsRes.json();
			}

			// Fetch transactions
			const txRes = await fetch(`${API_BASE}/api/transactions`);
			if (txRes.ok) {
				const txns = await txRes.json();
				recentTransactions = txns.slice(0, 10);
			}

			// Fetch alerts
			const alertsRes = await fetch(`${API_BASE}/api/alerts`);
			if (alertsRes.ok) {
				const alertData = await alertsRes.json();
				alerts = alertData.map((a: { severity: string; message: string }) => ({
					type: a.severity === 'warning' ? 'warning' : 'info',
					message: a.message,
				}));
			}

			loading = false;
		} catch (e) {
			error = e instanceof Error ? e.message : 'Failed to load data';
			loading = false;
		}
	});

	function formatMoney(amount: number): string {
		if (Math.abs(amount) >= 1000) {
			return `$${(amount / 1000).toFixed(1)}k`;
		}
		return `$${Math.abs(amount).toFixed(2)}`;
	}

	function formatMoneyFull(amount: number): string {
		return `$${Math.abs(amount).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
	}

	async function handleSync() {
		syncing = true;
		syncResult = null;

		try {
			const res = await fetch(`${API_BASE}/api/sync`, { method: 'POST' });
			syncResult = await res.json();

			// Refresh data after sync
			if (syncResult?.success || syncResult?.accountsUpdated > 0) {
				const overviewRes = await fetch(`${API_BASE}/api/overview`);
				if (overviewRes.ok) {
					const overview = await overviewRes.json();
					netWorth = overview.netWorth;
					monthlyStats = overview.monthlyStats;
					budgetSummary = overview.budgetByType;
				}

				const txRes = await fetch(`${API_BASE}/api/transactions`);
				if (txRes.ok) {
					const txns = await txRes.json();
					recentTransactions = txns.slice(0, 10);
				}
			}
		} catch (e) {
			syncResult = {
				success: false,
				accountsUpdated: 0,
				filesImported: 0,
				transactionsNew: 0,
				errors: [e instanceof Error ? e.message : 'Sync failed'],
			};
		}

		syncing = false;
	}
</script>

<div class="space-y-6">
	<!-- Page Title -->
	<div class="flex justify-between items-start">
		<div>
			<h2 class="text-2xl font-bold text-white">Overview</h2>
			<p class="text-slate-400">{new Date().toLocaleDateString('en-US', { month: 'long', year: 'numeric' })}</p>
		</div>
		<button
			onclick={handleSync}
			disabled={syncing}
			class="px-4 py-2 bg-blue-600 hover:bg-blue-700 disabled:bg-blue-800 disabled:cursor-wait text-white rounded-lg font-medium transition-colors flex items-center gap-2"
		>
			{#if syncing}
				<span class="animate-spin">...</span> Syncing
			{:else}
				Sync Data
			{/if}
		</button>
	</div>

	<!-- Sync Result -->
	{#if syncResult}
		<div class="card {syncResult.success ? 'bg-green-500/10 border border-green-500/30' : 'bg-amber-500/10 border border-amber-500/30'}">
			<div class="flex justify-between items-start">
				<div>
					{#if syncResult.accountsUpdated > 0}
						<p class="text-green-400">{syncResult.accountsUpdated} account(s) updated from Bills.xlsx</p>
					{/if}
					{#if syncResult.filesImported > 0}
						<p class="text-green-400">{syncResult.filesImported} file(s) imported, {syncResult.transactionsNew} new transactions</p>
					{/if}
					{#if syncResult.errors.length > 0}
						{#each syncResult.errors as err}
							<p class="text-amber-400 text-sm">{err}</p>
						{/each}
					{/if}
					{#if syncResult.accountsUpdated === 0 && syncResult.filesImported === 0 && syncResult.errors.length === 0}
						<p class="text-slate-400">No updates found</p>
					{/if}
				</div>
				<button onclick={() => syncResult = null} class="text-slate-500 hover:text-slate-300">x</button>
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="card text-center py-12">
			<div class="text-slate-400">Loading...</div>
		</div>
	{:else if error}
		<div class="card bg-red-500/10 border border-red-500/30">
			<div class="text-red-400">Error: {error}</div>
			<div class="text-sm text-slate-400 mt-2">Make sure the API server is running: <code>go run ./cmd/api</code></div>
		</div>
	{:else}
		<!-- Top Stats -->
		<div class="grid grid-cols-1 md:grid-cols-4 gap-4">
			<div class="card">
				<div class="text-slate-400 text-sm">Net Worth</div>
				<div class="text-2xl font-bold text-white">{formatMoney(netWorth.total)}</div>
				<div class="text-xs text-slate-500">
					Assets: {formatMoney(netWorth.assets)}
					{#if netWorth.liabilities > 0}
						<span class="text-red-400"> - Debt: {formatMoney(netWorth.liabilities)}</span>
					{/if}
				</div>
			</div>
			<div class="card">
				<div class="text-slate-400 text-sm">Monthly Income</div>
				<div class="text-2xl font-bold text-white">{formatMoney(monthlyStats.income)}</div>
			</div>
			<div class="card">
				<div class="text-slate-400 text-sm">Spent This Month</div>
				<div class="text-2xl font-bold text-white">{formatMoney(monthlyStats.spent)}</div>
			</div>
			<div class="card">
				<div class="text-slate-400 text-sm">Savings Rate</div>
				<div class="text-2xl font-bold {monthlyStats.savingsRate >= 20 ? 'text-green-400' : 'text-amber-400'}">{monthlyStats.savingsRate.toFixed(1)}%</div>
				{#if monthlyStats.savingsRateWithMatch}
					<div class="text-xs text-slate-500">{monthlyStats.savingsRateWithMatch.toFixed(1)}% with 401k match</div>
				{/if}
			</div>
		</div>

		<!-- Main Grid -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- Budget Summary -->
			<div class="card lg:col-span-2">
				<h3 class="text-lg font-semibold text-white mb-4">Budget Summary</h3>
				<div class="space-y-4">
					<!-- Needs -->
					<div>
						<div class="flex justify-between text-sm mb-1">
							<span class="text-red-400">Needs</span>
							<span class="text-slate-400">
								{formatMoneyFull(budgetSummary.needs.spent)} / {formatMoneyFull(budgetSummary.needs.budget)}
							</span>
						</div>
						<div class="progress-bar">
							<div
								class="progress-fill bg-red-500"
								style="width: {Math.min(budgetSummary.needs.pct, 100)}%"
							></div>
						</div>
					</div>
					<!-- Wants -->
					<div>
						<div class="flex justify-between text-sm mb-1">
							<span class="text-amber-400">Wants</span>
							<span class="text-slate-400">
								{formatMoneyFull(budgetSummary.wants.spent)} / {formatMoneyFull(budgetSummary.wants.budget)}
							</span>
						</div>
						<div class="progress-bar">
							<div
								class="progress-fill bg-amber-500"
								style="width: {Math.min(budgetSummary.wants.pct, 100)}%"
							></div>
						</div>
					</div>
					<!-- Savings -->
					<div>
						<div class="flex justify-between text-sm mb-1">
							<span class="text-green-400">Savings</span>
							<span class="text-slate-400">
								{formatMoneyFull(budgetSummary.savings.spent)} / {formatMoneyFull(budgetSummary.savings.budget)}
							</span>
						</div>
						<div class="progress-bar">
							<div
								class="progress-fill bg-green-500"
								style="width: {Math.min(budgetSummary.savings.pct, 100)}%"
							></div>
						</div>
					</div>
				</div>
			</div>

			<!-- Alerts -->
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Alerts</h3>
				{#if alerts.length === 0}
					<div class="text-slate-500 text-sm">No pending alerts</div>
				{:else}
					<div class="space-y-3">
						{#each alerts as alert}
							<div class="flex items-start gap-2 p-3 rounded-lg {alert.type === 'warning' ? 'bg-amber-500/10 border border-amber-500/30' : 'bg-blue-500/10 border border-blue-500/30'}">
								<span class="text-sm text-slate-300">{alert.message}</span>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</div>

		<!-- Goals and Transactions -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
			<!-- Goals Progress -->
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Goals Progress</h3>
				{#if goals.length === 0}
					<div class="text-slate-500 text-sm">No goals set yet</div>
				{:else}
					<div class="space-y-4">
						{#each goals as goal}
							<div>
								<div class="flex justify-between text-sm mb-1">
									<span class="text-white">{goal.name}</span>
									<span class="text-slate-400">{goal.pct.toFixed(0)}%</span>
								</div>
								<div class="progress-bar">
									<div
										class="progress-fill {goal.pct >= 75 ? 'bg-green-500' : goal.pct >= 50 ? 'bg-blue-500' : 'bg-slate-500'}"
										style="width: {Math.min(goal.pct, 100)}%"
									></div>
								</div>
								<div class="text-xs text-slate-500 mt-1">
									{formatMoney(goal.current)} / {formatMoney(goal.target)}
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Recent Transactions -->
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Recent Transactions</h3>
				{#if recentTransactions.length === 0}
					<div class="text-slate-500 text-sm">No transactions yet</div>
				{:else}
					<div class="space-y-2">
						{#each recentTransactions as tx}
							<div class="flex justify-between items-center py-2 border-b border-slate-700 last:border-0">
								<div>
									<div class="text-white text-sm truncate max-w-[200px]" title={tx.desc}>{tx.desc.length > 30 ? tx.desc.slice(0, 30) + '...' : tx.desc}</div>
									<div class="text-xs text-slate-500">{tx.date} - {tx.category}</div>
								</div>
								<div class="{tx.amount >= 0 ? 'text-green-400' : 'text-slate-300'} text-sm">
									{tx.amount >= 0 ? '+' : '-'}{formatMoneyFull(tx.amount)}
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>
