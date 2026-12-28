<script lang="ts">
	import { onMount } from 'svelte';

	const API_BASE = 'http://localhost:8080';

	let loading = $state(true);

	// Data from API
	let netWorth = $state({ assets: 0, liabilities: 0, total: 0 });
	let monthlyStats = $state({ income: 0, spent: 0, saved: 0, savingsRate: 0 });
	let budgetByType = $state({
		needs: { budget: 0, spent: 0, pct: 0 },
		wants: { budget: 0, spent: 0, pct: 0 },
		savings: { budget: 0, spent: 0, pct: 0 },
	});
	let goals: { name: string; current: number; target: number; pct: number; status: string }[] = $state([]);
	let accounts: { name: string; type: string; balance: number }[] = $state([]);
	let holdings: { account: string; symbol: string; value: number }[] = $state([]);

	onMount(async () => {
		try {
			const [overviewRes, goalsRes, accountsRes, holdingsRes] = await Promise.all([
				fetch(`${API_BASE}/api/overview`),
				fetch(`${API_BASE}/api/goals`),
				fetch(`${API_BASE}/api/accounts`),
				fetch(`${API_BASE}/api/holdings`),
			]);

			if (overviewRes.ok) {
				const data = await overviewRes.json();
				netWorth = data.netWorth;
				monthlyStats = data.monthlyStats;
				budgetByType = data.budgetByType;
			}
			if (goalsRes.ok) goals = await goalsRes.json();
			if (accountsRes.ok) accounts = await accountsRes.json();
			if (holdingsRes.ok) holdings = await holdingsRes.json();

			loading = false;
		} catch (e) {
			loading = false;
		}
	});

	function formatMoney(amount: number): string {
		if (Math.abs(amount) >= 10000) return `$${(amount / 1000).toFixed(1)}k`;
		return `$${amount.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
	}

	// Calculate health score (0-100)
	let healthScore = $derived(() => {
		let score = 0;
		let factors = 0;

		// Savings rate (target: 20%+) - 25 points max
		if (monthlyStats.savingsRate >= 30) score += 25;
		else if (monthlyStats.savingsRate >= 20) score += 20;
		else if (monthlyStats.savingsRate >= 10) score += 10;
		else if (monthlyStats.savingsRate >= 0) score += 5;
		factors++;

		// Emergency fund (target: 6+ months) - 25 points max
		const liquidAccounts = accounts.filter(a => ['checking', 'savings'].includes(a.type));
		const liquidCash = liquidAccounts.reduce((sum, a) => sum + a.balance, 0);
		const monthlyNeeds = budgetByType.needs.budget || monthlyStats.spent * 0.5;
		const emergencyMonths = monthlyNeeds > 0 ? liquidCash / monthlyNeeds : 0;
		if (emergencyMonths >= 9) score += 25;
		else if (emergencyMonths >= 6) score += 20;
		else if (emergencyMonths >= 3) score += 15;
		else if (emergencyMonths >= 1) score += 5;
		factors++;

		// Debt ratio (target: < 30% of assets) - 25 points max
		const debtRatio = netWorth.assets > 0 ? (netWorth.liabilities / netWorth.assets) * 100 : 0;
		if (debtRatio <= 0) score += 25;
		else if (debtRatio <= 10) score += 20;
		else if (debtRatio <= 30) score += 15;
		else if (debtRatio <= 50) score += 5;
		factors++;

		// Goal progress - 25 points max
		const avgGoalProgress = goals.length > 0
			? goals.reduce((sum, g) => sum + Math.min(g.pct, 100), 0) / goals.length
			: 0;
		if (avgGoalProgress >= 75) score += 25;
		else if (avgGoalProgress >= 50) score += 20;
		else if (avgGoalProgress >= 25) score += 15;
		else if (avgGoalProgress > 0) score += 10;
		factors++;

		return Math.round(score);
	});

	let healthGrade = $derived(() => {
		const score = healthScore();
		if (score >= 90) return { letter: 'A+', color: 'text-green-400', bg: 'bg-green-500' };
		if (score >= 80) return { letter: 'A', color: 'text-green-400', bg: 'bg-green-500' };
		if (score >= 70) return { letter: 'B', color: 'text-blue-400', bg: 'bg-blue-500' };
		if (score >= 60) return { letter: 'C', color: 'text-amber-400', bg: 'bg-amber-500' };
		if (score >= 50) return { letter: 'D', color: 'text-orange-400', bg: 'bg-orange-500' };
		return { letter: 'F', color: 'text-red-400', bg: 'bg-red-500' };
	});

	// Calculate key metrics
	let metrics = $derived(() => {
		const liquidAccounts = accounts.filter(a => ['checking', 'savings'].includes(a.type));
		const liquidCash = liquidAccounts.reduce((sum, a) => sum + a.balance, 0);
		const investmentAccounts = accounts.filter(a => ['401k', 'roth_ira', 'brokerage', 'hsa'].includes(a.type));
		const investments = investmentAccounts.reduce((sum, a) => sum + a.balance, 0);
		const monthlyNeeds = budgetByType.needs.budget || monthlyStats.spent * 0.5;
		const emergencyMonths = monthlyNeeds > 0 ? liquidCash / monthlyNeeds : 0;

		return {
			liquidCash,
			investments,
			emergencyMonths,
			debtRatio: netWorth.assets > 0 ? (netWorth.liabilities / netWorth.assets) * 100 : 0,
			needsRatio: monthlyStats.income > 0 ? (budgetByType.needs.spent / monthlyStats.income) * 100 : 0,
			wantsRatio: monthlyStats.income > 0 ? (budgetByType.wants.spent / monthlyStats.income) * 100 : 0,
		};
	});

	// Generate recommendations
	let recommendations = $derived(() => {
		const recs: { priority: 'high' | 'medium' | 'low'; title: string; description: string }[] = [];
		const m = metrics();

		// Emergency fund check
		if (m.emergencyMonths < 3) {
			recs.push({
				priority: 'high',
				title: 'Build Emergency Fund',
				description: `You have ${m.emergencyMonths.toFixed(1)} months of expenses saved. Target 3-6 months.`,
			});
		} else if (m.emergencyMonths < 6) {
			recs.push({
				priority: 'medium',
				title: 'Grow Emergency Fund',
				description: `${m.emergencyMonths.toFixed(1)} months saved. Consider building to 6-9 months.`,
			});
		}

		// Savings rate check
		if (monthlyStats.savingsRate < 10) {
			recs.push({
				priority: 'high',
				title: 'Increase Savings Rate',
				description: `Current rate: ${monthlyStats.savingsRate.toFixed(1)}%. Aim for at least 20%.`,
			});
		} else if (monthlyStats.savingsRate < 20) {
			recs.push({
				priority: 'medium',
				title: 'Boost Savings Rate',
				description: `${monthlyStats.savingsRate.toFixed(1)}% is good. Push toward 20-30% for faster wealth building.`,
			});
		}

		// 50/30/20 rule check
		if (m.needsRatio > 50) {
			recs.push({
				priority: 'medium',
				title: 'Review Fixed Expenses',
				description: `Needs are ${m.needsRatio.toFixed(0)}% of income. 50/30/20 rule suggests ≤50%.`,
			});
		}
		if (m.wantsRatio > 30) {
			recs.push({
				priority: 'low',
				title: 'Monitor Discretionary Spending',
				description: `Wants are ${m.wantsRatio.toFixed(0)}% of income. Consider trimming to ≤30%.`,
			});
		}

		// Retirement check
		const retirementAccounts = accounts.filter(a => ['401k', 'roth_ira'].includes(a.type));
		const retirementBalance = retirementAccounts.reduce((sum, a) => sum + a.balance, 0);
		if (retirementBalance > 0 && monthlyStats.income > 0) {
			const annualIncome = monthlyStats.income * 12;
			const retirementMultiple = retirementBalance / annualIncome;
			if (retirementMultiple < 1) {
				recs.push({
					priority: 'medium',
					title: 'Max Out Retirement Contributions',
					description: `Retirement savings are ${retirementMultiple.toFixed(1)}x annual income. Keep maxing contributions.`,
				});
			}
		}

		// Goal completion encouragement
		const nearlyComplete = goals.filter(g => g.pct >= 80 && g.pct < 100);
		if (nearlyComplete.length > 0) {
			recs.push({
				priority: 'low',
				title: 'Goals Almost Complete!',
				description: `${nearlyComplete.map(g => g.name).join(', ')} nearly done. Final push!`,
			});
		}

		// Positive reinforcement if doing well
		if (recs.length === 0) {
			recs.push({
				priority: 'low',
				title: 'Keep Up the Great Work!',
				description: 'Your finances are in excellent shape. Stay the course!',
			});
		}

		return recs;
	});

	const priorityColors = {
		high: 'bg-red-500/10 border-red-500/30 text-red-400',
		medium: 'bg-amber-500/10 border-amber-500/30 text-amber-400',
		low: 'bg-green-500/10 border-green-500/30 text-green-400',
	};
</script>

<div class="space-y-6">
	<div>
		<h2 class="text-2xl font-bold text-white">Financial Health Report</h2>
		<p class="text-slate-400">{new Date().toLocaleDateString('en-US', { month: 'long', year: 'numeric' })} Assessment</p>
	</div>

	{#if loading}
		<div class="card text-center py-12">
			<div class="text-slate-400">Analyzing your finances...</div>
		</div>
	{:else}
		<!-- Health Score -->
		<div class="card">
			<div class="flex items-center gap-8">
				<div class="relative w-32 h-32">
					<!-- Score circle -->
					<svg class="w-full h-full transform -rotate-90" viewBox="0 0 100 100">
						<circle
							cx="50" cy="50" r="45"
							fill="none"
							stroke="currentColor"
							stroke-width="8"
							class="text-slate-700"
						/>
						<circle
							cx="50" cy="50" r="45"
							fill="none"
							stroke="currentColor"
							stroke-width="8"
							stroke-linecap="round"
							stroke-dasharray="{healthScore() * 2.83} 283"
							class="{healthGrade().color}"
						/>
					</svg>
					<div class="absolute inset-0 flex flex-col items-center justify-center">
						<span class="text-3xl font-bold {healthGrade().color}">{healthScore()}</span>
						<span class="text-xs text-slate-500">/ 100</span>
					</div>
				</div>
				<div class="flex-1">
					<div class="flex items-center gap-3 mb-2">
						<span class="text-4xl font-bold {healthGrade().color}">{healthGrade().letter}</span>
						<span class="text-xl text-white">Financial Health Score</span>
					</div>
					<p class="text-slate-400">
						{#if healthScore() >= 80}
							Excellent! Your finances are well-managed with strong savings and goal progress.
						{:else if healthScore() >= 60}
							Good foundation. Focus on the recommendations below to level up.
						{:else if healthScore() >= 40}
							Room for improvement. Prioritize building savings and reducing debt.
						{:else}
							Action needed. Start with the high-priority items below.
						{/if}
					</p>
				</div>
			</div>
		</div>

		<!-- Key Metrics Grid -->
		<div class="grid grid-cols-2 md:grid-cols-4 gap-4">
			<div class="card">
				<div class="text-slate-400 text-sm">Net Worth</div>
				<div class="text-2xl font-bold text-white">{formatMoney(netWorth.total)}</div>
				<div class="text-xs text-slate-500">Total assets minus debt</div>
			</div>
			<div class="card">
				<div class="text-slate-400 text-sm">Savings Rate</div>
				<div class="text-2xl font-bold {monthlyStats.savingsRate >= 20 ? 'text-green-400' : 'text-amber-400'}">
					{monthlyStats.savingsRate.toFixed(1)}%
				</div>
				<div class="text-xs text-slate-500">Target: 20%+</div>
			</div>
			<div class="card">
				<div class="text-slate-400 text-sm">Emergency Fund</div>
				<div class="text-2xl font-bold {metrics().emergencyMonths >= 6 ? 'text-green-400' : metrics().emergencyMonths >= 3 ? 'text-amber-400' : 'text-red-400'}">
					{metrics().emergencyMonths.toFixed(1)} mo
				</div>
				<div class="text-xs text-slate-500">Target: 6+ months</div>
			</div>
			<div class="card">
				<div class="text-slate-400 text-sm">Investment Portfolio</div>
				<div class="text-2xl font-bold text-white">{formatMoney(metrics().investments)}</div>
				<div class="text-xs text-slate-500">401k + IRA + Brokerage</div>
			</div>
		</div>

		<!-- 50/30/20 Analysis -->
		<div class="card">
			<h3 class="text-lg font-semibold text-white mb-4">50/30/20 Budget Analysis</h3>
			<div class="grid grid-cols-1 md:grid-cols-3 gap-6">
				<!-- Needs -->
				<div>
					<div class="flex justify-between mb-2">
						<span class="text-white font-medium">Needs</span>
						<span class="{metrics().needsRatio <= 50 ? 'text-green-400' : 'text-amber-400'}">
							{metrics().needsRatio.toFixed(0)}%
						</span>
					</div>
					<div class="progress-bar h-4">
						<div
							class="progress-fill {metrics().needsRatio <= 50 ? 'bg-green-500' : 'bg-amber-500'}"
							style="width: {Math.min(metrics().needsRatio, 100)}%"
						></div>
					</div>
					<div class="flex justify-between text-xs text-slate-500 mt-1">
						<span>{formatMoney(budgetByType.needs.spent)}</span>
						<span>Target: 50%</span>
					</div>
				</div>
				<!-- Wants -->
				<div>
					<div class="flex justify-between mb-2">
						<span class="text-white font-medium">Wants</span>
						<span class="{metrics().wantsRatio <= 30 ? 'text-green-400' : 'text-amber-400'}">
							{metrics().wantsRatio.toFixed(0)}%
						</span>
					</div>
					<div class="progress-bar h-4">
						<div
							class="progress-fill {metrics().wantsRatio <= 30 ? 'bg-green-500' : 'bg-amber-500'}"
							style="width: {Math.min(metrics().wantsRatio * (100/30), 100)}%"
						></div>
					</div>
					<div class="flex justify-between text-xs text-slate-500 mt-1">
						<span>{formatMoney(budgetByType.wants.spent)}</span>
						<span>Target: 30%</span>
					</div>
				</div>
				<!-- Savings -->
				<div>
					<div class="flex justify-between mb-2">
						<span class="text-white font-medium">Savings</span>
						<span class="{monthlyStats.savingsRate >= 20 ? 'text-green-400' : 'text-amber-400'}">
							{monthlyStats.savingsRate.toFixed(0)}%
						</span>
					</div>
					<div class="progress-bar h-4">
						<div
							class="progress-fill {monthlyStats.savingsRate >= 20 ? 'bg-green-500' : 'bg-amber-500'}"
							style="width: {Math.min(monthlyStats.savingsRate * (100/20), 100)}%"
						></div>
					</div>
					<div class="flex justify-between text-xs text-slate-500 mt-1">
						<span>{formatMoney(monthlyStats.saved)}</span>
						<span>Target: 20%</span>
					</div>
				</div>
			</div>
		</div>

		<!-- Recommendations -->
		<div class="card">
			<h3 class="text-lg font-semibold text-white mb-4">Recommendations</h3>
			<div class="space-y-3">
				{#each recommendations() as rec}
					<div class="p-4 rounded-lg border {priorityColors[rec.priority]}">
						<div class="flex items-start gap-3">
							<div class="mt-0.5">
								{#if rec.priority === 'high'}
									<span class="text-red-400">!</span>
								{:else if rec.priority === 'medium'}
									<span class="text-amber-400">~</span>
								{:else}
									<span class="text-green-400">+</span>
								{/if}
							</div>
							<div>
								<div class="font-medium text-white">{rec.title}</div>
								<div class="text-sm text-slate-400">{rec.description}</div>
							</div>
						</div>
					</div>
				{/each}
			</div>
		</div>

		<!-- Goals Summary -->
		{#if goals.length > 0}
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Goals Progress Summary</h3>
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each goals as goal}
						<div class="bg-slate-800/50 rounded-lg p-4">
							<div class="flex justify-between items-start mb-2">
								<span class="text-white font-medium">{goal.name}</span>
								<span class="text-sm {goal.pct >= 100 ? 'text-green-400' : goal.pct >= 50 ? 'text-blue-400' : 'text-slate-400'}">
									{goal.pct.toFixed(0)}%
								</span>
							</div>
							<div class="progress-bar h-2 mb-2">
								<div
									class="progress-fill {goal.pct >= 100 ? 'bg-green-500' : goal.pct >= 50 ? 'bg-blue-500' : 'bg-slate-500'}"
									style="width: {Math.min(goal.pct, 100)}%"
								></div>
							</div>
							<div class="text-xs text-slate-500">
								{formatMoney(goal.current)} / {formatMoney(goal.target)}
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Account Balances -->
		<div class="card">
			<h3 class="text-lg font-semibold text-white mb-4">Account Overview</h3>
			<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
				<!-- Cash Accounts -->
				<div>
					<h4 class="text-slate-400 text-sm mb-3">Cash & Savings</h4>
					<div class="space-y-2">
						{#each accounts.filter(a => ['checking', 'savings'].includes(a.type)) as account}
							<div class="flex justify-between py-2 border-b border-slate-700/50 last:border-0">
								<span class="text-white">{account.name}</span>
								<span class="text-slate-300">{formatMoney(account.balance)}</span>
							</div>
						{/each}
					</div>
				</div>
				<!-- Investment Accounts -->
				<div>
					<h4 class="text-slate-400 text-sm mb-3">Investment Accounts</h4>
					<div class="space-y-2">
						{#each accounts.filter(a => ['401k', 'roth_ira', 'brokerage', 'hsa'].includes(a.type)) as account}
							<div class="flex justify-between py-2 border-b border-slate-700/50 last:border-0">
								<span class="text-white">{account.name}</span>
								<span class="text-slate-300">{formatMoney(account.balance)}</span>
							</div>
						{/each}
					</div>
				</div>
			</div>
		</div>

		<!-- Footer Note -->
		<div class="text-center text-sm text-slate-500 py-4">
			This report is generated from your local transaction data. Keep importing statements for more accurate insights.
		</div>
	{/if}
</div>
