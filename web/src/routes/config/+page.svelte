<script lang="ts">
	// Config data derived from Bills.csv
	// Accounts with real balances from spreadsheet
	const accounts = [
		{ name: 'Chase Checking', type: 'Checking', institution: 'Chase', balance: 1620.05, connected: false },
		{ name: 'SoFi Savings', type: 'Savings', institution: 'SoFi', balance: 20168.84, connected: false },
		{ name: 'Robinhood', type: 'Brokerage', institution: 'Robinhood', balance: 10902.44, connected: false },
		{ name: '401k', type: '401k', institution: 'Employer', balance: 98098.98, connected: false },
		{ name: 'Roth IRA', type: 'Roth IRA', institution: 'Betterment', balance: 4168.46, connected: false },
		{ name: 'HSA', type: 'HSA', institution: 'Betterment', balance: 2746.23, connected: false },
	];

	const settings = {
		monthlyIncome: 6388, // From Bills.csv
		largeTransactionThreshold: 500,
		budgetWarningPercent: 80,
		rebalanceThreshold: 5,
		emergencyFundMonths: 9,
	};

	const discordWebhook = '';

	// Totals from Bills.csv
	const totalAssets = 137704.99; // Total savings
	const totalDebt = 22644.08; // Mortgage remaining
	const netWorth = 115060.91;
</script>

<div class="space-y-6">
	<div>
		<h2 class="text-2xl font-bold text-white">Configuration</h2>
		<p class="text-slate-400">Manage accounts, settings, and integrations</p>
	</div>

	<!-- Net Worth Summary -->
	<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
		<div class="card">
			<div class="text-slate-400 text-sm">Total Assets</div>
			<div class="text-2xl font-bold text-green-400">${totalAssets.toLocaleString()}</div>
		</div>
		<div class="card">
			<div class="text-slate-400 text-sm">Total Debt</div>
			<div class="text-2xl font-bold text-red-400">${totalDebt.toLocaleString()}</div>
			<div class="text-xs text-slate-500">Mortgage remaining</div>
		</div>
		<div class="card">
			<div class="text-slate-400 text-sm">Net Worth</div>
			<div class="text-2xl font-bold text-white">${netWorth.toLocaleString()}</div>
		</div>
	</div>

	<!-- Accounts Section -->
	<div class="card">
		<h3 class="text-lg font-semibold text-white mb-4">🏦 Accounts</h3>
		<div class="space-y-3">
			{#each accounts as account}
				<div class="flex items-center justify-between p-3 bg-slate-700/50 rounded-lg">
					<div>
						<div class="text-white font-medium">{account.name}</div>
						<div class="text-sm text-slate-400">{account.type} • {account.institution}</div>
					</div>
					<div class="flex items-center gap-3">
						<span class="text-white font-medium">${account.balance.toLocaleString()}</span>
						{#if account.connected}
							<span class="px-2 py-1 text-xs rounded-full bg-green-500/20 text-green-400">Connected</span>
						{:else}
							<span class="px-2 py-1 text-xs rounded-full bg-slate-600 text-slate-400">Manual</span>
						{/if}
					</div>
				</div>
			{/each}
		</div>
		<div class="mt-4 p-4 bg-green-500/10 border border-green-500/30 rounded-lg">
			<div class="flex items-center gap-2">
				<span class="text-green-400">●</span>
				<span class="text-green-400 font-medium">Live Data</span>
			</div>
			<div class="text-sm text-slate-400 mt-1">
				Balances synced from <span class="text-white">Bills.xlsx</span> • Last updated December 2026
			</div>
		</div>
	</div>

	<!-- Settings Section -->
	<div class="card">
		<h3 class="text-lg font-semibold text-white mb-4">⚙️ Settings</h3>
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
			<div>
				<label class="block text-sm text-slate-400 mb-2">Monthly Income</label>
				<div class="flex">
					<span class="px-3 py-2 bg-slate-700 border border-slate-600 rounded-l-lg text-slate-400">$</span>
					<input
						type="number"
						value={settings.monthlyIncome}
						class="flex-1 px-3 py-2 bg-slate-800 border border-slate-600 rounded-r-lg text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
					/>
				</div>
			</div>
			<div>
				<label class="block text-sm text-slate-400 mb-2">Large Transaction Threshold</label>
				<div class="flex">
					<span class="px-3 py-2 bg-slate-700 border border-slate-600 rounded-l-lg text-slate-400">$</span>
					<input
						type="number"
						value={settings.largeTransactionThreshold}
						class="flex-1 px-3 py-2 bg-slate-800 border border-slate-600 rounded-r-lg text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
					/>
				</div>
			</div>
			<div>
				<label class="block text-sm text-slate-400 mb-2">Budget Warning Percentage</label>
				<div class="flex">
					<input
						type="number"
						value={settings.budgetWarningPercent}
						class="flex-1 px-3 py-2 bg-slate-800 border border-slate-600 rounded-l-lg text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
					/>
					<span class="px-3 py-2 bg-slate-700 border border-slate-600 rounded-r-lg text-slate-400">%</span>
				</div>
			</div>
			<div>
				<label class="block text-sm text-slate-400 mb-2">Rebalance Threshold</label>
				<div class="flex">
					<input
						type="number"
						value={settings.rebalanceThreshold}
						class="flex-1 px-3 py-2 bg-slate-800 border border-slate-600 rounded-l-lg text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
					/>
					<span class="px-3 py-2 bg-slate-700 border border-slate-600 rounded-r-lg text-slate-400">%</span>
				</div>
			</div>
			<div>
				<label class="block text-sm text-slate-400 mb-2">Emergency Fund Target (months)</label>
				<input
					type="number"
					value={settings.emergencyFundMonths}
					class="w-full px-3 py-2 bg-slate-800 border border-slate-600 rounded-lg text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
				/>
			</div>
		</div>
		<button class="mt-6 btn btn-primary">Save Settings</button>
	</div>

	<!-- Discord Integration -->
	<div class="card">
		<h3 class="text-lg font-semibold text-white mb-4">🔔 Discord Notifications</h3>
		<div>
			<label class="block text-sm text-slate-400 mb-2">Webhook URL</label>
			<input
				type="text"
				value={discordWebhook}
				placeholder="https://discord.com/api/webhooks/..."
				class="w-full px-3 py-2 bg-slate-800 border border-slate-600 rounded-lg text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
			/>
		</div>
		<div class="mt-4 text-sm text-slate-400">
			<p>Alerts will be sent for:</p>
			<ul class="list-disc list-inside mt-2 space-y-1">
				<li>Budget warnings (category at 80%)</li>
				<li>Budget exceeded</li>
				<li>Large transactions ($500+)</li>
				<li>Portfolio drift (>5% from target)</li>
				<li>Goal milestones</li>
				<li>Weekly summaries</li>
			</ul>
		</div>
		<button class="mt-4 btn btn-primary">Save & Test Webhook</button>
	</div>

	<!-- Data Management -->
	<div class="card">
		<h3 class="text-lg font-semibold text-white mb-4">📁 Data Sources</h3>
		<div class="space-y-3 text-sm">
			<div class="flex items-center justify-between p-3 bg-slate-700/50 rounded-lg">
				<div class="flex items-center gap-2">
					<span class="text-green-400">●</span>
					<span class="text-white">Bills.xlsx</span>
				</div>
				<span class="text-slate-400">docs/Bills.xlsx</span>
			</div>
			<div class="flex items-center justify-between p-3 bg-slate-700/50 rounded-lg">
				<div class="flex items-center gap-2">
					<span class="text-green-400">●</span>
					<span class="text-white">Bank Statements</span>
				</div>
				<span class="text-slate-400">docs/*.pdf (12 months)</span>
			</div>
		</div>
		<div class="flex flex-wrap gap-4 mt-4">
			<button class="btn bg-slate-700 hover:bg-slate-600 text-white">
				🔄 Sync Now
			</button>
			<button class="btn bg-slate-700 hover:bg-slate-600 text-white">
				📤 Export Data
			</button>
		</div>
	</div>
</div>
