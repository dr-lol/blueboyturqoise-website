<script lang="ts">
	// Goals data derived from Bills.csv
	// Monthly needs (excl housing): $2,644 | Emergency target: 9 months
	// Account balances: Sofi $20,168 | 401k $98,099 | Roth $4,168 | Stocks $10,902 | HSA $2,746
	const goals = [
		{
			name: 'Emergency Fund',
			target: 23796, // 9 months × $2,644 monthly needs
			current: 20168.84, // Sofi savings balance
			priority: 1,
			icon: '🛡️',
			description: '9 months of essential expenses ($2,644/mo)',
			monthlyContribution: 200, // $100/check × 2
		},
		{
			name: 'Max Roth IRA 2026',
			target: 7000,
			current: 4168.46, // Current Roth contributions from Bills.csv
			priority: 2,
			icon: '🌟',
			description: '2026 annual contribution limit',
			monthlyContribution: 580, // $290/check × 2
		},
		{
			name: 'Max HSA 2026',
			target: 8300,
			current: 2746.23, // Current HSA balance from Bills.csv
			priority: 3,
			icon: '🏥',
			description: '2026 annual contribution limit',
			monthlyContribution: 76, // $38/check × 2
		},
		{
			name: 'Double Robinhood',
			target: 21805, // Double current $10,902.44
			current: 10902.44, // Stocks balance from Bills.csv
			priority: 4,
			icon: '📈',
			description: 'Double brokerage to $21.8k',
			monthlyContribution: 138, // $69/check × 2
		},
		{
			name: 'House Down Payment',
			target: 25000,
			current: 0, // Not yet saving for this
			priority: 5,
			icon: '🏠',
			description: 'Future goal - 5% down payment',
			monthlyContribution: 0,
		},
		{
			name: 'Travel Fund 2027',
			target: 5000,
			current: 0,
			priority: 6,
			icon: '✈️',
			description: 'Annual travel budget',
			monthlyContribution: 0, // Not currently funded
		},
	];

	function formatMoney(amount: number): string {
		if (amount >= 1000) return `$${(amount / 1000).toFixed(1)}k`;
		return `$${amount.toFixed(0)}`;
	}

	function getMonthsToGoal(remaining: number, monthly: number): number {
		if (monthly <= 0) return Infinity;
		return Math.ceil(remaining / monthly);
	}

	function getCompletionDate(months: number): string {
		if (months === Infinity) return 'Unknown';
		const date = new Date();
		date.setMonth(date.getMonth() + months);
		return date.toLocaleDateString('en-US', { month: 'short', year: 'numeric' });
	}
</script>

<div class="space-y-6">
	<div>
		<h2 class="text-2xl font-bold text-white">Goals</h2>
		<p class="text-slate-400">Track progress toward financial goals</p>
	</div>

	<!-- Summary Stats -->
	<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
		<div class="card">
			<div class="text-slate-400 text-sm">Total Goal Value</div>
			<div class="text-2xl font-bold text-white">
				{formatMoney(goals.reduce((s, g) => s + g.target, 0))}
			</div>
		</div>
		<div class="card">
			<div class="text-slate-400 text-sm">Current Progress</div>
			<div class="text-2xl font-bold text-green-400">
				{formatMoney(goals.reduce((s, g) => s + g.current, 0))}
			</div>
		</div>
		<div class="card">
			<div class="text-slate-400 text-sm">Monthly Contributions</div>
			<div class="text-2xl font-bold text-blue-400">
				{formatMoney(goals.reduce((s, g) => s + g.monthlyContribution, 0))}
			</div>
		</div>
	</div>

	<!-- Goals Grid -->
	<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
		{#each goals as goal}
			{@const pct = (goal.current / goal.target) * 100}
			{@const remaining = goal.target - goal.current}
			{@const monthsLeft = getMonthsToGoal(remaining, goal.monthlyContribution)}
			<div class="card">
				<div class="flex items-start justify-between mb-4">
					<div class="flex items-center gap-3">
						<span class="text-3xl">{goal.icon}</span>
						<div>
							<h3 class="text-lg font-semibold text-white">{goal.name}</h3>
							<p class="text-sm text-slate-400">{goal.description}</p>
						</div>
					</div>
					<span class="px-2 py-1 text-xs rounded-full bg-slate-700 text-slate-400">
						Priority {goal.priority}
					</span>
				</div>

				<!-- Progress -->
				<div class="mb-4">
					<div class="flex justify-between text-sm mb-2">
						<span class="text-white font-medium">{pct.toFixed(1)}% complete</span>
						<span class="text-slate-400">
							{formatMoney(goal.current)} / {formatMoney(goal.target)}
						</span>
					</div>
					<div class="h-3 bg-slate-700 rounded-full overflow-hidden">
						<div
							class="h-full rounded-full transition-all duration-500 {pct >= 75 ? 'bg-green-500' : pct >= 50 ? 'bg-blue-500' : pct >= 25 ? 'bg-amber-500' : 'bg-slate-500'}"
							style="width: {pct}%"
						></div>
					</div>
				</div>

				<!-- Details -->
				<div class="grid grid-cols-2 gap-4 text-sm">
					<div>
						<div class="text-slate-400">Remaining</div>
						<div class="text-white font-medium">{formatMoney(remaining)}</div>
					</div>
					<div>
						<div class="text-slate-400">Monthly</div>
						<div class="text-white font-medium">{formatMoney(goal.monthlyContribution)}/mo</div>
					</div>
					<div>
						<div class="text-slate-400">Est. Completion</div>
						<div class="text-white font-medium">{getCompletionDate(monthsLeft)}</div>
					</div>
					<div>
						<div class="text-slate-400">Months Left</div>
						<div class="text-white font-medium">{monthsLeft === Infinity ? '—' : monthsLeft}</div>
					</div>
				</div>
			</div>
		{/each}
	</div>

	<!-- Data Source -->
	<div class="card bg-slate-800/50">
		<div class="flex items-center gap-2 text-sm">
			<span class="text-green-400">●</span>
			<span class="text-slate-400">Data synced from <span class="text-white">Bills.csv</span> • Balances as of December 2026</span>
		</div>
	</div>
</div>
