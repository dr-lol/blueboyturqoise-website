<script lang="ts">
	import { onMount } from 'svelte';

	type BudgetCategory = {
		name: string;
		type: string;
		budget: number;
		spent: number;
		pct: number;
		color: string;
	};

	type Month = {
		month: string;
		label: string;
		transactions: number;
		totalSpent: number;
	};

	type Transaction = {
		id: number;
		date: string;
		desc: string;
		amount: number;
		merchant: string;
	};

	type DrilldownData = {
		category: string;
		month: string;
		total: number;
		count: number;
		transactions: Transaction[];
	};

	let months = $state<Month[]>([]);
	let selectedMonth = $state('');
	let budgetData = $state<BudgetCategory[]>([]);
	let loading = $state(true);
	let error = $state('');

	// Drilldown state
	let drilldownOpen = $state(false);
	let drilldownData = $state<DrilldownData | null>(null);
	let drilldownLoading = $state(false);

	const API_BASE = 'http://localhost:8080';

	async function fetchMonths() {
		const res = await fetch(`${API_BASE}/api/months`);
		if (!res.ok) throw new Error('Failed to fetch months');
		return res.json();
	}

	async function fetchBudget(month: string) {
		const res = await fetch(`${API_BASE}/api/budget?month=${month}`);
		if (!res.ok) throw new Error('Failed to fetch budget');
		return res.json();
	}

	async function openDrilldown(category: string) {
		drilldownOpen = true;
		drilldownLoading = true;
		drilldownData = null;

		try {
			const res = await fetch(`${API_BASE}/api/category-transactions?category=${encodeURIComponent(category)}&month=${selectedMonth}`);
			if (!res.ok) throw new Error('Failed to fetch transactions');
			drilldownData = await res.json();
		} catch (e) {
			console.error(e);
		} finally {
			drilldownLoading = false;
		}
	}

	function closeDrilldown() {
		drilldownOpen = false;
		drilldownData = null;
	}

	onMount(async () => {
		try {
			months = await fetchMonths();
			if (months.length > 0) {
				selectedMonth = months[0].month;
				budgetData = await fetchBudget(selectedMonth);
			}
		} catch (e) {
			error = e instanceof Error ? e.message : 'Unknown error';
		} finally {
			loading = false;
		}
	});

	async function selectMonth(month: string) {
		selectedMonth = month;
		loading = true;
		closeDrilldown();
		try {
			budgetData = await fetchBudget(month);
		} catch (e) {
			error = e instanceof Error ? e.message : 'Unknown error';
		} finally {
			loading = false;
		}
	}

	let needs = $derived(budgetData.filter(c => c.type === 'needs'));
	let wants = $derived(budgetData.filter(c => c.type === 'wants'));
	let savings = $derived(budgetData.filter(c => c.type === 'savings'));
	let overBudget = $derived(budgetData.filter(c => c.spent > c.budget && c.budget > 0));
	let underBudget = $derived(budgetData.filter(c => c.spent < c.budget && c.budget > 0));

	function calcTotal(cats: BudgetCategory[]) {
		return {
			budget: cats.reduce((sum, c) => sum + c.budget, 0),
			spent: cats.reduce((sum, c) => sum + c.spent, 0),
		};
	}

	let needsTotal = $derived(calcTotal(needs));
	let wantsTotal = $derived(calcTotal(wants));
	let savingsTotal = $derived(calcTotal(savings));

	function formatMoney(amount: number): string {
		return `$${amount.toLocaleString(undefined, { minimumFractionDigits: 0, maximumFractionDigits: 0 })}`;
	}

	function formatMoneyFull(amount: number): string {
		return `$${amount.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
	}

	function getStatus(spent: number, budget: number): { icon: string; class: string; label: string } {
		if (budget === 0) return { icon: '—', class: 'text-slate-400', label: 'No budget' };
		const pct = (spent / budget) * 100;
		if (pct >= 100) return { icon: '!', class: 'text-red-400', label: 'Over budget' };
		if (pct >= 80) return { icon: '!', class: 'text-amber-400', label: 'Near limit' };
		return { icon: '', class: 'text-green-400', label: 'On track' };
	}

	function getDiff(spent: number, budget: number): { text: string; class: string } {
		const diff = budget - spent;
		if (diff > 0) return { text: `${formatMoney(diff)} under`, class: 'text-green-400' };
		if (diff < 0) return { text: `${formatMoney(Math.abs(diff))} over`, class: 'text-red-400' };
		return { text: 'On target', class: 'text-slate-400' };
	}

	let selectedLabel = $derived(months.find(m => m.month === selectedMonth)?.label || '');
</script>

<div class="space-y-6">
	<!-- Header with Month Selector -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h2 class="text-2xl font-bold text-white">Budget</h2>
			<p class="text-slate-400">{selectedLabel} spending vs budget</p>
		</div>

		{#if months.length > 0}
			<div class="flex items-center gap-2">
				<select
					class="bg-slate-800 text-white border border-slate-700 rounded-lg px-4 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
					value={selectedMonth}
					onchange={(e) => selectMonth(e.currentTarget.value)}
				>
					{#each months as month}
						<option value={month.month}>{month.label}</option>
					{/each}
				</select>
			</div>
		{/if}
	</div>

	{#if loading}
		<div class="card text-center py-12">
			<div class="text-slate-400">Loading budget data...</div>
		</div>
	{:else if error}
		<div class="card border-red-500 border">
			<div class="text-red-400">Error: {error}</div>
		</div>
	{:else if budgetData.length === 0}
		<div class="card text-center py-12">
			<div class="text-slate-400">No budget data for this month</div>
		</div>
	{:else}
		<!-- Summary Cards -->
		<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
			<div class="card border-l-4 border-red-500">
				<div class="flex justify-between items-start">
					<div class="text-slate-400 text-sm">Needs</div>
					<span class="{getDiff(needsTotal.spent, needsTotal.budget).class} text-xs font-medium">
						{getDiff(needsTotal.spent, needsTotal.budget).text}
					</span>
				</div>
				<div class="text-xl font-bold text-white mt-1">
					{formatMoney(needsTotal.spent)} / {formatMoney(needsTotal.budget)}
				</div>
				<div class="progress-bar mt-2">
					<div
						class="progress-fill bg-red-500"
						style="width: {needsTotal.budget > 0 ? Math.min((needsTotal.spent / needsTotal.budget) * 100, 100) : 0}%"
					></div>
				</div>
			</div>

			<div class="card border-l-4 border-amber-500">
				<div class="flex justify-between items-start">
					<div class="text-slate-400 text-sm">Wants</div>
					<span class="{getDiff(wantsTotal.spent, wantsTotal.budget).class} text-xs font-medium">
						{getDiff(wantsTotal.spent, wantsTotal.budget).text}
					</span>
				</div>
				<div class="text-xl font-bold text-white mt-1">
					{formatMoney(wantsTotal.spent)} / {formatMoney(wantsTotal.budget)}
				</div>
				<div class="progress-bar mt-2">
					<div
						class="progress-fill bg-amber-500"
						style="width: {wantsTotal.budget > 0 ? Math.min((wantsTotal.spent / wantsTotal.budget) * 100, 100) : 0}%"
					></div>
				</div>
			</div>

			<div class="card border-l-4 border-green-500">
				<div class="flex justify-between items-start">
					<div class="text-slate-400 text-sm">Savings</div>
					<span class="{getDiff(savingsTotal.spent, savingsTotal.budget).class} text-xs font-medium">
						{getDiff(savingsTotal.spent, savingsTotal.budget).text}
					</span>
				</div>
				<div class="text-xl font-bold text-white mt-1">
					{formatMoney(savingsTotal.spent)} / {formatMoney(savingsTotal.budget)}
				</div>
				<div class="progress-bar mt-2">
					<div
						class="progress-fill bg-green-500"
						style="width: {savingsTotal.budget > 0 ? Math.min((savingsTotal.spent / savingsTotal.budget) * 100, 100) : 0}%"
					></div>
				</div>
			</div>
		</div>

		<!-- Over/Under Budget Summary -->

		{#if overBudget.length > 0 || underBudget.length > 0}
			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				{#if overBudget.length > 0}
					<div class="card border border-red-500/30 bg-red-500/5">
						<h3 class="text-red-400 font-semibold mb-3">Over Budget ({overBudget.length})</h3>
						<div class="space-y-2">
							{#each overBudget.sort((a, b) => (b.spent - b.budget) - (a.spent - a.budget)) as cat}
								<div class="flex justify-between items-center text-sm">
									<span class="text-white">{cat.name}</span>
									<span class="text-red-400 font-medium">+{formatMoney(cat.spent - cat.budget)}</span>
								</div>
							{/each}
						</div>
					</div>
				{/if}

				{#if underBudget.length > 0}
					<div class="card border border-green-500/30 bg-green-500/5">
						<h3 class="text-green-400 font-semibold mb-3">Under Budget ({underBudget.length})</h3>
						<div class="space-y-2">
							{#each underBudget.sort((a, b) => (b.budget - b.spent) - (a.budget - a.spent)).slice(0, 5) as cat}
								<div class="flex justify-between items-center text-sm">
									<span class="text-white">{cat.name}</span>
									<span class="text-green-400 font-medium">-{formatMoney(cat.budget - cat.spent)}</span>
								</div>
							{/each}
							{#if underBudget.length > 5}
								<div class="text-slate-500 text-xs">+{underBudget.length - 5} more categories</div>
							{/if}
						</div>
					</div>
				{/if}
			</div>
		{/if}

		<!-- Detailed Breakdown -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- Needs -->
			<div class="card">
				<h3 class="text-lg font-semibold text-red-400 mb-4">Needs</h3>
				<div class="space-y-4">
					{#each needs as cat}
						{@const pct = cat.budget > 0 ? (cat.spent / cat.budget) * 100 : 0}
						{@const status = getStatus(cat.spent, cat.budget)}
						<button class="w-full text-left hover:bg-slate-700/50 rounded-lg p-2 -m-2 transition-colors cursor-pointer" onclick={() => openDrilldown(cat.name)}>
							<div class="flex justify-between text-sm mb-1">
								<span class="text-white">{cat.name}</span>
								<span class="{status.class}">
									{#if status.icon}{status.icon}{/if}
									{pct.toFixed(0)}%
								</span>
							</div>
							<div class="progress-bar">
								<div
									class="progress-fill"
									style="width: {Math.min(pct, 100)}%; background-color: {cat.color || '#EF4444'}"
								></div>
							</div>
							<div class="text-xs text-slate-500 mt-1">
								{formatMoney(cat.spent)} / {formatMoney(cat.budget)}
								{#if cat.budget - cat.spent > 0}
									<span class="text-green-400">({formatMoney(cat.budget - cat.spent)} left)</span>
								{:else if cat.spent > cat.budget}
									<span class="text-red-400">(+{formatMoney(cat.spent - cat.budget)} over)</span>
								{/if}
							</div>
						</button>
					{/each}
					{#if needs.length === 0}
						<div class="text-slate-500 text-sm">No needs categories</div>
					{/if}
				</div>
			</div>

			<!-- Wants -->
			<div class="card">
				<h3 class="text-lg font-semibold text-amber-400 mb-4">Wants</h3>
				<div class="space-y-4">
					{#each wants as cat}
						{@const pct = cat.budget > 0 ? (cat.spent / cat.budget) * 100 : 0}
						{@const status = getStatus(cat.spent, cat.budget)}
						<button class="w-full text-left hover:bg-slate-700/50 rounded-lg p-2 -m-2 transition-colors cursor-pointer" onclick={() => openDrilldown(cat.name)}>
							<div class="flex justify-between text-sm mb-1">
								<span class="text-white">{cat.name}</span>
								<span class="{status.class}">
									{#if status.icon}{status.icon}{/if}
									{pct.toFixed(0)}%
								</span>
							</div>
							<div class="progress-bar">
								<div
									class="progress-fill"
									style="width: {Math.min(pct, 100)}%; background-color: {cat.color || '#F59E0B'}"
								></div>
							</div>
							<div class="text-xs text-slate-500 mt-1">
								{formatMoney(cat.spent)} / {formatMoney(cat.budget)}
								{#if cat.budget - cat.spent > 0}
									<span class="text-green-400">({formatMoney(cat.budget - cat.spent)} left)</span>
								{:else if cat.spent > cat.budget}
									<span class="text-red-400">(+{formatMoney(cat.spent - cat.budget)} over)</span>
								{/if}
							</div>
						</button>
					{/each}
					{#if wants.length === 0}
						<div class="text-slate-500 text-sm">No wants categories</div>
					{/if}
				</div>
			</div>

			<!-- Savings -->
			<div class="card">
				<h3 class="text-lg font-semibold text-green-400 mb-4">Savings</h3>
				<div class="space-y-4">
					{#each savings as cat}
						{@const pct = cat.budget > 0 ? (cat.spent / cat.budget) * 100 : 0}
						<button class="w-full text-left hover:bg-slate-700/50 rounded-lg p-2 -m-2 transition-colors cursor-pointer" onclick={() => openDrilldown(cat.name)}>
							<div class="flex justify-between text-sm mb-1">
								<span class="text-white">{cat.name}</span>
								<span class="text-green-400">{pct.toFixed(0)}%</span>
							</div>
							<div class="progress-bar">
								<div
									class="progress-fill"
									style="width: {Math.min(pct, 100)}%; background-color: {cat.color || '#22C55E'}"
								></div>
							</div>
							<div class="text-xs text-slate-500 mt-1">
								{formatMoney(cat.spent)} / {formatMoney(cat.budget)}
							</div>
						</button>
					{/each}
					{#if savings.length === 0}
						<div class="text-slate-500 text-sm">No savings categories</div>
					{/if}
				</div>
			</div>
		</div>
	{/if}

	<!-- Data Source -->
	<div class="card bg-slate-800/50">
		<div class="flex items-center gap-2 text-sm">
			<span class="text-green-400">*</span>
			<span class="text-slate-400">Data from Chase statements ({months.length} months available)</span>
		</div>
	</div>
</div>

<!-- Drilldown Modal -->
{#if drilldownOpen}
	<div class="fixed inset-0 bg-black/50 z-40" onclick={closeDrilldown}></div>
	<div class="fixed right-0 top-0 h-full w-full max-w-lg bg-slate-900 border-l border-slate-700 z-50 overflow-y-auto shadow-2xl">
		<div class="sticky top-0 bg-slate-900 border-b border-slate-700 p-4 flex justify-between items-center">
			<div>
				<h3 class="text-lg font-semibold text-white">
					{drilldownData?.category || 'Loading...'}
				</h3>
				<p class="text-sm text-slate-400">{selectedLabel}</p>
			</div>
			<button onclick={closeDrilldown} class="text-slate-400 hover:text-white p-2 rounded-lg hover:bg-slate-800 transition-colors">
				<svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
				</svg>
			</button>
		</div>

		<div class="p-4">
			{#if drilldownLoading}
				<div class="text-center py-12">
					<div class="text-slate-400">Loading transactions...</div>
				</div>
			{:else if drilldownData}
				<!-- Summary -->
				<div class="card mb-4 bg-slate-800/50">
					<div class="flex justify-between items-center">
						<div>
							<div class="text-sm text-slate-400">{drilldownData.count} transactions</div>
							<div class="text-2xl font-bold text-white">{formatMoneyFull(drilldownData.total)}</div>
						</div>
						<div class="text-right text-sm text-slate-400">
							Avg: {formatMoneyFull(drilldownData.total / Math.max(drilldownData.count, 1))}
						</div>
					</div>
				</div>

				<!-- Transactions List -->
				{#if drilldownData.transactions.length === 0}
					<div class="text-slate-500 text-center py-8">No transactions in this category</div>
				{:else}
					<div class="space-y-2">
						{#each drilldownData.transactions as tx}
							<div class="p-3 bg-slate-800/50 rounded-lg border border-slate-700/50">
								<div class="flex justify-between items-start">
									<div class="flex-1 min-w-0">
										<div class="text-white text-sm font-medium truncate" title={tx.desc}>
											{tx.merchant || tx.desc}
										</div>
										{#if tx.merchant && tx.merchant !== tx.desc}
											<div class="text-xs text-slate-500 truncate" title={tx.desc}>
												{tx.desc}
											</div>
										{/if}
										<div class="text-xs text-slate-500 mt-1">{tx.date}</div>
									</div>
									<div class="text-white font-medium ml-4">
										{formatMoneyFull(tx.amount)}
									</div>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			{/if}
		</div>
	</div>
{/if}
