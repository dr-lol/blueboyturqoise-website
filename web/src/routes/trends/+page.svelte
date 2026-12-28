<script lang="ts">
	import { onMount } from 'svelte';

	type TrendMonth = {
		month: string;
		label: string;
		total: number;
		byType: Record<string, number>;
		byCategory: Record<string, number>;
	};

	type QuarterSummary = {
		quarter: string;
		year: number;
		q: number;
		billTotal: number;
		income: number;
	};

	type LoanSnapshot = {
		quarter: string;
		mortgage: number;
		car: number;
	};

	type TrendsData = {
		months: TrendMonth[];
		categories: string[];
		avgMonthly: number;
		trend: string;
		trendPct: number;
		historical?: QuarterSummary[];
		loanHistory?: LoanSnapshot[];
	};

	const API_BASE = 'http://localhost:8080';

	let loading = $state(true);
	let error = $state('');
	let data = $state<TrendsData | null>(null);
	let selectedCategory = $state('total');

	onMount(async () => {
		try {
			const res = await fetch(`${API_BASE}/api/trends`);
			if (!res.ok) throw new Error('Failed to fetch trends');
			data = await res.json();
		} catch (e) {
			error = e instanceof Error ? e.message : 'Unknown error';
		} finally {
			loading = false;
		}
	});

	function formatMoney(amount: number): string {
		return `$${amount.toLocaleString(undefined, { minimumFractionDigits: 0, maximumFractionDigits: 0 })}`;
	}

	function getBarHeight(value: number, max: number): number {
		if (max === 0) return 0;
		return (value / max) * 100;
	}

	let maxValue = $derived.by(() => {
		if (!data) return 0;
		if (selectedCategory === 'total') {
			return Math.max(...data.months.map(m => m.total));
		}
		return Math.max(...data.months.map(m => m.byCategory[selectedCategory] || 0));
	});

	let chartData = $derived.by(() => {
		if (!data) return [];
		return data.months.map(m => ({
			month: m.label,
			value: selectedCategory === 'total' ? m.total : (m.byCategory[selectedCategory] || 0),
			needs: m.byType['needs'] || 0,
			wants: m.byType['wants'] || 0,
			savings: m.byType['savings'] || 0,
		}));
	});

	let monthOverMonth = $derived.by(() => {
		if (!data || data.months.length < 2) return [];
		const results = [];
		for (let i = 1; i < data.months.length; i++) {
			const current = data.months[i].total;
			const previous = data.months[i - 1].total;
			const change = current - previous;
			const pct = previous > 0 ? (change / previous) * 100 : 0;
			results.push({
				month: data.months[i].label,
				current,
				previous,
				change,
				pct,
			});
		}
		return results;
	});

	let topCategories = $derived.by(() => {
		if (!data || data.months.length === 0) return [];
		const totals: Record<string, number> = {};
		for (const m of data.months) {
			for (const [cat, val] of Object.entries(m.byCategory)) {
				totals[cat] = (totals[cat] || 0) + val;
			}
		}
		return Object.entries(totals)
			.sort((a, b) => b[1] - a[1])
			.slice(0, 8)
			.map(([name, total]) => ({ name, total, avg: total / data!.months.length }));
	});
</script>

<div class="space-y-6">
	<div>
		<h2 class="text-2xl font-bold text-white">Spending Trends</h2>
		<p class="text-slate-400">12-month spending analysis</p>
	</div>

	{#if loading}
		<div class="card text-center py-12">
			<div class="text-slate-400">Loading trends...</div>
		</div>
	{:else if error}
		<div class="card border-red-500 border">
			<div class="text-red-400">Error: {error}</div>
		</div>
	{:else if data}
		<!-- Summary Cards -->
		<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
			<div class="card">
				<div class="text-slate-400 text-sm">Monthly Average</div>
				<div class="text-2xl font-bold text-white">{formatMoney(data.avgMonthly)}</div>
			</div>
			<div class="card">
				<div class="text-slate-400 text-sm">3-Month Trend</div>
				<div class="text-2xl font-bold {data.trend === 'down' ? 'text-green-400' : data.trend === 'up' ? 'text-red-400' : 'text-slate-400'}">
					{#if data.trend === 'down'}
						{data.trendPct.toFixed(1)}% lower
					{:else if data.trend === 'up'}
						+{data.trendPct.toFixed(1)}% higher
					{:else}
						Stable
					{/if}
				</div>
				<div class="text-xs text-slate-500">vs previous 3 months</div>
			</div>
			<div class="card">
				<div class="text-slate-400 text-sm">12-Month Total</div>
				<div class="text-2xl font-bold text-white">
					{formatMoney(data.months.reduce((sum, m) => sum + m.total, 0))}
				</div>
			</div>
		</div>

		<!-- Category Filter -->
		<div class="card">
			<div class="flex items-center gap-4 flex-wrap">
				<span class="text-slate-400 text-sm">View:</span>
				<button
					class="px-3 py-1 rounded-lg text-sm transition-colors {selectedCategory === 'total' ? 'bg-indigo-600 text-white' : 'bg-slate-700 text-slate-300 hover:bg-slate-600'}"
					onclick={() => selectedCategory = 'total'}
				>
					Total
				</button>
				{#each topCategories as cat}
					<button
						class="px-3 py-1 rounded-lg text-sm transition-colors {selectedCategory === cat.name ? 'bg-indigo-600 text-white' : 'bg-slate-700 text-slate-300 hover:bg-slate-600'}"
						onclick={() => selectedCategory = cat.name}
					>
						{cat.name}
					</button>
				{/each}
			</div>
		</div>

		<!-- Bar Chart -->
		<div class="card">
			<h3 class="text-lg font-semibold text-white mb-4">
				{selectedCategory === 'total' ? 'Total Spending' : selectedCategory} by Month
			</h3>
			<div class="flex items-end gap-2 h-64">
				{#each chartData as month, i}
					{@const height = getBarHeight(month.value, maxValue)}
					{@const isCurrentMonth = i === chartData.length - 1}
					<div class="flex-1 flex flex-col items-center gap-2">
						<div class="text-xs text-slate-400 h-6">{formatMoney(month.value)}</div>
						<div class="w-full bg-slate-700 rounded-t flex-1 flex items-end">
							<div
								class="w-full rounded-t transition-all duration-300 {isCurrentMonth ? 'bg-indigo-500' : 'bg-indigo-600/70'}"
								style="height: {height}%"
							></div>
						</div>
						<div class="text-xs text-slate-500 {isCurrentMonth ? 'text-white font-medium' : ''}">{month.month.split(' ')[0]}</div>
					</div>
				{/each}
			</div>
		</div>

		<!-- Spending by Type (Stacked) -->
		<div class="card">
			<h3 class="text-lg font-semibold text-white mb-4">Needs vs Wants vs Savings</h3>
			<div class="space-y-3">
				{#each chartData as month}
					{@const total = month.needs + month.wants + month.savings}
					{@const needsPct = total > 0 ? (month.needs / total) * 100 : 0}
					{@const wantsPct = total > 0 ? (month.wants / total) * 100 : 0}
					{@const savingsPct = total > 0 ? (month.savings / total) * 100 : 0}
					<div>
						<div class="flex justify-between text-sm mb-1">
							<span class="text-slate-400">{month.month}</span>
							<span class="text-slate-500">{formatMoney(total)}</span>
						</div>
						<div class="flex h-6 rounded overflow-hidden">
							<div class="bg-red-500" style="width: {needsPct}%" title="Needs: {formatMoney(month.needs)}"></div>
							<div class="bg-amber-500" style="width: {wantsPct}%" title="Wants: {formatMoney(month.wants)}"></div>
							<div class="bg-green-500" style="width: {savingsPct}%" title="Savings: {formatMoney(month.savings)}"></div>
						</div>
					</div>
				{/each}
			</div>
			<div class="flex gap-6 mt-4 text-sm">
				<div class="flex items-center gap-2">
					<div class="w-3 h-3 bg-red-500 rounded"></div>
					<span class="text-slate-400">Needs</span>
				</div>
				<div class="flex items-center gap-2">
					<div class="w-3 h-3 bg-amber-500 rounded"></div>
					<span class="text-slate-400">Wants</span>
				</div>
				<div class="flex items-center gap-2">
					<div class="w-3 h-3 bg-green-500 rounded"></div>
					<span class="text-slate-400">Savings</span>
				</div>
			</div>
		</div>

		<!-- Month over Month Changes -->
		<div class="card">
			<h3 class="text-lg font-semibold text-white mb-4">Month-over-Month Change</h3>
			<div class="overflow-x-auto">
				<table class="w-full text-sm">
					<thead>
						<tr class="text-slate-400 border-b border-slate-700">
							<th class="text-left py-2">Month</th>
							<th class="text-right py-2">Spent</th>
							<th class="text-right py-2">Change</th>
							<th class="text-right py-2">%</th>
						</tr>
					</thead>
					<tbody>
						{#each monthOverMonth.reverse() as row}
							<tr class="border-b border-slate-700/50">
								<td class="py-2 text-white">{row.month}</td>
								<td class="py-2 text-right text-slate-300">{formatMoney(row.current)}</td>
								<td class="py-2 text-right {row.change < 0 ? 'text-green-400' : row.change > 0 ? 'text-red-400' : 'text-slate-400'}">
									{row.change < 0 ? '' : '+'}{formatMoney(row.change)}
								</td>
								<td class="py-2 text-right {row.pct < 0 ? 'text-green-400' : row.pct > 0 ? 'text-red-400' : 'text-slate-400'}">
									{row.pct < 0 ? '' : '+'}{row.pct.toFixed(1)}%
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>

		<!-- Top Categories -->
		<div class="card">
			<h3 class="text-lg font-semibold text-white mb-4">Top Spending Categories (12-Month Avg)</h3>
			<div class="space-y-3">
				{#each topCategories as cat}
					{@const pct = data.avgMonthly > 0 ? (cat.avg / data.avgMonthly) * 100 : 0}
					<div>
						<div class="flex justify-between text-sm mb-1">
							<span class="text-white">{cat.name}</span>
							<span class="text-slate-400">{formatMoney(cat.avg)}/mo ({pct.toFixed(0)}%)</span>
						</div>
						<div class="progress-bar">
							<div
								class="progress-fill bg-indigo-500"
								style="width: {Math.min(pct, 100)}%"
							></div>
						</div>
					</div>
				{/each}
			</div>
		</div>

		<!-- Historical Comparison (from Bills.xlsx) -->
		{#if data.historical && data.historical.length > 0}
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Quarterly Bills History</h3>
				<p class="text-slate-400 text-sm mb-4">Fixed monthly bills by quarter (from Bills.xlsx)</p>
				<div class="overflow-x-auto">
					<table class="w-full text-sm">
						<thead>
							<tr class="text-slate-400 border-b border-slate-700">
								<th class="text-left py-2">Quarter</th>
								<th class="text-right py-2">Monthly Bills</th>
								<th class="text-right py-2">Per Paycheck</th>
								<th class="text-right py-2">YoY Change</th>
							</tr>
						</thead>
						<tbody>
							{#each data.historical.slice(0, 12) as quarter, i}
								{@const prevYear = data.historical.find(h => h.year === quarter.year - 1 && h.q === quarter.q)}
								{@const yoyChange = prevYear ? ((quarter.billTotal - prevYear.billTotal) / prevYear.billTotal) * 100 : null}
								<tr class="border-b border-slate-700/50">
									<td class="py-2 text-white">Q{quarter.q} {quarter.year}</td>
									<td class="py-2 text-right text-slate-300">{formatMoney(quarter.billTotal)}</td>
									<td class="py-2 text-right text-slate-400">{quarter.income > 0 ? formatMoney(quarter.income) : '—'}</td>
									<td class="py-2 text-right {yoyChange !== null ? (yoyChange < 0 ? 'text-green-400' : 'text-red-400') : 'text-slate-500'}">
										{#if yoyChange !== null}
											{yoyChange < 0 ? '' : '+'}{yoyChange.toFixed(1)}%
										{:else}
											—
										{/if}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</div>
		{/if}

		<!-- Loan Paydown Progress -->
		{#if data.loanHistory && data.loanHistory.length > 0}
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Loan Paydown Progress</h3>
				<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
					<!-- Mortgage -->
					<div>
						<h4 class="text-slate-300 mb-3">Mortgage Balance</h4>
						<div class="space-y-2">
							{#each data.loanHistory.filter(l => l.mortgage > 0).slice(0, 8) as loan}
								{@const maxMortgage = Math.max(...data.loanHistory.map(l => l.mortgage))}
								{@const pct = maxMortgage > 0 ? (loan.mortgage / maxMortgage) * 100 : 0}
								<div>
									<div class="flex justify-between text-xs mb-1">
										<span class="text-slate-400">{loan.quarter.replace('_', ' ')}</span>
										<span class="text-slate-300">{formatMoney(loan.mortgage)}</span>
									</div>
									<div class="h-2 bg-slate-700 rounded">
										<div class="h-full bg-blue-500 rounded" style="width: {pct}%"></div>
									</div>
								</div>
							{/each}
						</div>
					</div>
					<!-- Car -->
					<div>
						<h4 class="text-slate-300 mb-3">Car Loan Balance</h4>
						<div class="space-y-2">
							{#each data.loanHistory.filter(l => l.car > 0).slice(0, 8) as loan}
								{@const maxCar = Math.max(...data.loanHistory.filter(l => l.car > 0).map(l => l.car))}
								{@const pct = maxCar > 0 ? (loan.car / maxCar) * 100 : 0}
								<div>
									<div class="flex justify-between text-xs mb-1">
										<span class="text-slate-400">{loan.quarter.replace('_', ' ')}</span>
										<span class="text-slate-300">{formatMoney(loan.car)}</span>
									</div>
									<div class="h-2 bg-slate-700 rounded">
										<div class="h-full bg-emerald-500 rounded" style="width: {pct}%"></div>
									</div>
								</div>
							{/each}
						</div>
					</div>
				</div>
			</div>
		{/if}
	{/if}
</div>
