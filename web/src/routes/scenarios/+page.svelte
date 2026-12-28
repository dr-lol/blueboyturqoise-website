<script lang="ts">
	// Mock scenario data
	const scenarios = [
		{
			id: 'job-loss',
			name: 'Job Loss',
			icon: '🚨',
			description: 'What if you lose your job?',
			status: 'warning',
		},
		{
			id: 'crash',
			name: 'Market Crash',
			icon: '📉',
			description: 'What if the market drops 30%?',
			status: 'info',
		},
		{
			id: 'inflation',
			name: 'High Inflation',
			icon: '💸',
			description: 'What if inflation hits 8%?',
			status: 'info',
		},
	];

	let selectedScenario = $state<string | null>(null);

	// Data derived from Bills.csv
	// Monthly needs (excl housing): $2,644
	// Liquid savings: Sofi $20,168.84 + Chase $1,620.05 = $21,788.89
	// Portfolio: 401k $98,099 + Stocks $10,902 + Roth $4,168 + HSA $2,746 = $115,915
	const jobLossData = {
		monthlyNeeds: 2644, // Real monthly needs from Bills.csv (excl housing)
		liquidSavings: 21789, // Sofi + Chase
		runwayNoUI: 8.2, // $21,789 / $2,644 = 8.2 months
		runwayWithUI: 19.6, // With ~$500/week UI reducing burn to ~$544/mo
		weeklyUI: 500,
	};

	const crashData = {
		currentPortfolio: 115916, // 401k + Stocks + Roth + HSA from Bills.csv
		crashPercent: 30,
		postCrash: 81141, // $115,916 × 0.70
		paperLoss: 34775, // $115,916 × 0.30
	};

	const inflationData = {
		rate: 8,
		yearlyIncome: 76656, // $6,388 × 12 from Bills.csv
		year1Erosion: 6132, // $76,656 × 0.08
		year5Erosion: 24878, // Compound erosion over 5 years
	};

	function formatMoney(amount: number): string {
		if (amount >= 1000) return `$${(amount / 1000).toFixed(1)}k`;
		return `$${amount.toFixed(0)}`;
	}
</script>

<div class="space-y-6">
	<div>
		<h2 class="text-2xl font-bold text-white">Scenarios</h2>
		<p class="text-slate-400">Plan for financial risks and uncertainties</p>
	</div>

	<!-- Scenario Cards -->
	<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
		{#each scenarios as scenario}
			<button
				class="card text-left transition-all hover:ring-2 hover:ring-blue-500 {selectedScenario === scenario.id ? 'ring-2 ring-blue-500' : ''}"
				onclick={() => selectedScenario = selectedScenario === scenario.id ? null : scenario.id}
			>
				<div class="text-3xl mb-2">{scenario.icon}</div>
				<h3 class="text-lg font-semibold text-white">{scenario.name}</h3>
				<p class="text-sm text-slate-400 mt-1">{scenario.description}</p>
			</button>
		{/each}
	</div>

	<!-- Selected Scenario Details -->
	{#if selectedScenario === 'job-loss'}
		<div class="card">
			<h3 class="text-xl font-semibold text-white mb-4">🚨 Job Loss Scenario</h3>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
				<div>
					<h4 class="text-lg font-medium text-slate-300 mb-3">📊 Current Situation</h4>
					<div class="space-y-2">
						<div class="flex justify-between">
							<span class="text-slate-400">Monthly needs (essentials)</span>
							<span class="text-white">{formatMoney(jobLossData.monthlyNeeds)}</span>
						</div>
						<div class="flex justify-between">
							<span class="text-slate-400">Liquid savings</span>
							<span class="text-white">{formatMoney(jobLossData.liquidSavings)}</span>
						</div>
					</div>
				</div>

				<div>
					<h4 class="text-lg font-medium text-slate-300 mb-3">⏱️ Runway Analysis</h4>
					<div class="space-y-2">
						<div class="flex justify-between">
							<span class="text-slate-400">Without unemployment</span>
							<span class="text-amber-400">{jobLossData.runwayNoUI.toFixed(1)} months</span>
						</div>
						<div class="flex justify-between">
							<span class="text-slate-400">With unemployment (~${jobLossData.weeklyUI}/week)</span>
							<span class="text-green-400">{jobLossData.runwayWithUI.toFixed(1)} months</span>
						</div>
					</div>
				</div>
			</div>

			<div class="mt-6 p-4 bg-green-500/10 border border-green-500/30 rounded-lg">
				<h4 class="text-green-400 font-medium mb-2">✓ You're Well Prepared</h4>
				<ul class="text-sm text-slate-300 space-y-1">
					<li>• Emergency fund at {(jobLossData.liquidSavings / jobLossData.monthlyNeeds).toFixed(1)} months - close to 9 month target!</li>
					<li>• Continue building toward full 9-month runway ($23,796)</li>
					<li>• If job loss occurs: cancel subscriptions ($67/mo), reduce dining/shopping</li>
					<li>• File for unemployment immediately - extends runway significantly</li>
				</ul>
			</div>
		</div>
	{:else if selectedScenario === 'crash'}
		<div class="card">
			<h3 class="text-xl font-semibold text-white mb-4">📉 Market Crash Scenario (-{crashData.crashPercent}%)</h3>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
				<div>
					<h4 class="text-lg font-medium text-slate-300 mb-3">📊 Portfolio Impact</h4>
					<div class="space-y-2">
						<div class="flex justify-between">
							<span class="text-slate-400">Current value</span>
							<span class="text-white">{formatMoney(crashData.currentPortfolio)}</span>
						</div>
						<div class="flex justify-between">
							<span class="text-slate-400">After -{crashData.crashPercent}% crash</span>
							<span class="text-red-400">{formatMoney(crashData.postCrash)}</span>
						</div>
						<div class="flex justify-between">
							<span class="text-slate-400">Paper loss</span>
							<span class="text-red-400">-{formatMoney(crashData.paperLoss)}</span>
						</div>
					</div>
				</div>

				<div>
					<h4 class="text-lg font-medium text-slate-300 mb-3">📈 Historical Recovery</h4>
					<div class="text-sm text-slate-400 space-y-1">
						<p>• 2008 crash (-50%): ~4 years to recover</p>
						<p>• 2020 crash (-34%): ~6 months to recover</p>
						<p>• Average bear market: ~2-3 years to recover</p>
					</div>
				</div>
			</div>

			<div class="mt-6 p-4 bg-blue-500/10 border border-blue-500/30 rounded-lg">
				<h4 class="text-blue-400 font-medium mb-2">🎯 Recommendations</h4>
				<ul class="text-sm text-slate-300 space-y-1">
					<li>✓ Don't panic sell</li>
					<li>✓ Continue dollar-cost averaging</li>
					<li>✓ Consider rebalancing if allocation drifts</li>
					<li>✓ Look for tax-loss harvesting opportunities</li>
				</ul>
			</div>
		</div>
	{:else if selectedScenario === 'inflation'}
		<div class="card">
			<h3 class="text-xl font-semibold text-white mb-4">💸 High Inflation Scenario ({inflationData.rate}%)</h3>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
				<div>
					<h4 class="text-lg font-medium text-slate-300 mb-3">📊 Purchasing Power Erosion</h4>
					<div class="space-y-2">
						<div class="flex justify-between">
							<span class="text-slate-400">Annual income</span>
							<span class="text-white">{formatMoney(inflationData.yearlyIncome)}</span>
						</div>
						<div class="flex justify-between">
							<span class="text-slate-400">Year 1 erosion</span>
							<span class="text-red-400">-{formatMoney(inflationData.year1Erosion)}</span>
						</div>
						<div class="flex justify-between">
							<span class="text-slate-400">5-year erosion</span>
							<span class="text-red-400">-{formatMoney(inflationData.year5Erosion)}</span>
						</div>
					</div>
				</div>

				<div>
					<h4 class="text-lg font-medium text-slate-300 mb-3">🛡️ Inflation Protection</h4>
					<div class="text-sm text-slate-400 space-y-1">
						<p>• I-Bonds: Up to $10k/year, tracks CPI</p>
						<p>• TIPS: Treasury Inflation-Protected Securities</p>
						<p>• Stocks: Historically outpace inflation long-term</p>
						<p>• Real estate: Property values often rise with inflation</p>
					</div>
				</div>
			</div>

			<div class="mt-6 p-4 bg-green-500/10 border border-green-500/30 rounded-lg">
				<h4 class="text-green-400 font-medium mb-2">🎯 Recommendations</h4>
				<ul class="text-sm text-slate-300 space-y-1">
					<li>✓ Negotiate salary increase to keep pace</li>
					<li>✓ Max out I-Bond purchases ($10k/year)</li>
					<li>✓ Avoid holding excess cash</li>
					<li>✓ Lock in fixed-rate debt (mortgages, etc.)</li>
				</ul>
			</div>
		</div>
	{:else}
		<div class="card text-center py-12">
			<div class="text-4xl mb-4">👆</div>
			<p class="text-slate-400">Select a scenario above to see detailed analysis</p>
		</div>
	{/if}

	<!-- Data Source -->
	<div class="card bg-slate-800/50">
		<div class="flex items-center gap-2 text-sm">
			<span class="text-green-400">●</span>
			<span class="text-slate-400">Calculations based on <span class="text-white">Bills.csv</span> • Income $6,388/mo • Liquid savings $21,789</span>
		</div>
	</div>
</div>
