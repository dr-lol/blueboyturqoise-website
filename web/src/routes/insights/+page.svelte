<script lang="ts">
	import { onMount } from 'svelte';

	type ScoreComponent = {
		name: string;
		score: number;
		weight: number;
		detail: string;
	};

	type HealthScore = {
		score: number;
		grade: string;
		components: ScoreComponent[];
	};

	type GoalAssessment = {
		name: string;
		status: string;
		percentComplete: number;
		monthsToGoal: number;
		estCompletion: string;
		advice: string;
	};

	type BudgetWarning = {
		category: string;
		severity: string;
		spent: number;
		budget: number;
		overBy: number;
		percentage: number;
		note?: string;
	};

	type SpendingTrend = {
		direction: string;
		changePercent: number;
		comparison: string;
	};

	type Recommendation = {
		priority: number;
		title: string;
		detail: string;
		impact: string;
		category: string;
	};

	type Opportunity = {
		title: string;
		description: string;
		timeline: string;
		action: string;
	};

	type InsightsData = {
		healthScore: HealthScore;
		goalAssessments: GoalAssessment[];
		budgetWarnings: BudgetWarning[];
		spendingTrend: SpendingTrend;
		recommendations: Recommendation[];
		opportunities: Opportunity[];
	};

	let data = $state<InsightsData | null>(null);
	let loading = $state(true);
	let error = $state('');

	const API_BASE = 'http://localhost:8080';

	async function fetchInsights() {
		const res = await fetch(`${API_BASE}/api/insights`);
		if (!res.ok) throw new Error('Failed to fetch insights');
		return res.json();
	}

	onMount(async () => {
		try {
			data = await fetchInsights();
		} catch (e) {
			error = e instanceof Error ? e.message : 'Unknown error';
		} finally {
			loading = false;
		}
	});

	function formatMoney(amount: number): string {
		return `$${amount.toLocaleString(undefined, { minimumFractionDigits: 0, maximumFractionDigits: 0 })}`;
	}

	function getGradeColor(grade: string): string {
		if (grade.startsWith('A')) return 'text-green-400';
		if (grade.startsWith('B')) return 'text-blue-400';
		if (grade.startsWith('C')) return 'text-amber-400';
		return 'text-red-400';
	}

	function getStatusBadge(status: string): { bg: string; text: string; label: string } {
		switch (status) {
			case 'complete':
				return { bg: 'bg-green-500/20', text: 'text-green-400', label: 'Complete' };
			case 'on-track':
				return { bg: 'bg-blue-500/20', text: 'text-blue-400', label: 'On Track' };
			case 'needs-attention':
				return { bg: 'bg-amber-500/20', text: 'text-amber-400', label: 'Needs Attention' };
			default:
				return { bg: 'bg-slate-500/20', text: 'text-slate-400', label: 'Not Started' };
		}
	}

	function getImpactBadge(impact: string): { bg: string; text: string } {
		switch (impact) {
			case 'high':
				return { bg: 'bg-green-500/20', text: 'text-green-400' };
			case 'medium':
				return { bg: 'bg-blue-500/20', text: 'text-blue-400' };
			default:
				return { bg: 'bg-slate-500/20', text: 'text-slate-400' };
		}
	}

	function getCategoryIcon(category: string): string {
		switch (category) {
			case 'tax': return '📋';
			case 'budget': return '💰';
			case 'savings': return '🏦';
			case 'debt': return '💳';
			default: return '📌';
		}
	}

	function getTrendIcon(direction: string): string {
		switch (direction) {
			case 'up': return '📈';
			case 'down': return '📉';
			default: return '➡️';
		}
	}

	function getTrendColor(direction: string): string {
		switch (direction) {
			case 'up': return 'text-red-400'; // Up spending is bad
			case 'down': return 'text-green-400'; // Down spending is good
			default: return 'text-slate-400';
		}
	}
</script>

<div class="space-y-6">
	<div>
		<h2 class="text-2xl font-bold text-white">Financial Insights</h2>
		<p class="text-slate-400">Personalized analysis and recommendations</p>
	</div>

	{#if loading}
		<div class="card text-center py-12">
			<div class="text-slate-400">Analyzing your finances...</div>
		</div>
	{:else if error}
		<div class="card border-red-500 border">
			<div class="text-red-400">Error: {error}</div>
			<p class="text-slate-500 text-sm mt-2">Make sure the API server is running on port 8080</p>
		</div>
	{:else if data}
		<!-- Health Score Hero -->
		<div class="card bg-gradient-to-br from-slate-800 to-slate-900 border-slate-600">
			<div class="flex flex-col md:flex-row items-center gap-6">
				<!-- Score Display -->
				<div class="text-center">
					<div class="text-6xl font-bold text-white mb-1">
						{data.healthScore.score.toFixed(1)}
					</div>
					<div class="text-slate-400 text-sm">out of 10</div>
					<div class="mt-2 inline-block px-4 py-1 rounded-full {getGradeColor(data.healthScore.grade)} bg-slate-700/50 font-bold text-xl">
						{data.healthScore.grade}
					</div>
				</div>

				<!-- Component Bars -->
				<div class="flex-1 w-full space-y-3">
					{#each data.healthScore.components as component}
						<div>
							<div class="flex justify-between text-sm mb-1">
								<span class="text-white">{component.name}</span>
								<span class="text-slate-400">{component.detail}</span>
							</div>
							<div class="h-2 bg-slate-700 rounded-full overflow-hidden">
								<div
									class="h-full rounded-full transition-all duration-500 {component.score >= 8 ? 'bg-green-500' : component.score >= 6 ? 'bg-blue-500' : component.score >= 4 ? 'bg-amber-500' : 'bg-red-500'}"
									style="width: {component.score * 10}%"
								></div>
							</div>
						</div>
					{/each}
				</div>
			</div>
		</div>

		<!-- Spending Trend -->
		<div class="card">
			<div class="flex items-center gap-3">
				<span class="text-3xl">{getTrendIcon(data.spendingTrend.direction)}</span>
				<div>
					<div class="flex items-center gap-2">
						<span class="text-white font-semibold">Spending Trend</span>
						{#if data.spendingTrend.changePercent !== 0}
							<span class="{getTrendColor(data.spendingTrend.direction)} text-sm font-medium">
								{data.spendingTrend.direction === 'up' ? '+' : ''}{data.spendingTrend.changePercent.toFixed(0)}%
							</span>
						{/if}
					</div>
					<div class="text-slate-400 text-sm">{data.spendingTrend.comparison}</div>
				</div>
			</div>
		</div>

		<!-- Two Column Layout -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
			<!-- Goal Assessments -->
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Goal Assessment</h3>
				<div class="space-y-4">
					{#each data.goalAssessments as goal}
						{@const badge = getStatusBadge(goal.status)}
						<div class="p-3 bg-slate-800/50 rounded-lg border border-slate-700/50">
							<div class="flex items-start justify-between mb-2">
								<div class="flex-1">
									<div class="text-white font-medium">{goal.name}</div>
									<div class="text-xs text-slate-500">
										{goal.percentComplete.toFixed(0)}% complete
										{#if goal.estCompletion}
											<span class="text-slate-600">|</span> Est. {goal.estCompletion}
										{/if}
									</div>
								</div>
								<span class="px-2 py-0.5 rounded text-xs font-medium {badge.bg} {badge.text}">
									{badge.label}
								</span>
							</div>
							<div class="h-1.5 bg-slate-700 rounded-full overflow-hidden mb-2">
								<div
									class="h-full rounded-full {goal.status === 'complete' ? 'bg-green-500' : goal.status === 'on-track' ? 'bg-blue-500' : goal.status === 'needs-attention' ? 'bg-amber-500' : 'bg-slate-600'}"
									style="width: {Math.min(goal.percentComplete, 100)}%"
								></div>
							</div>
							<div class="text-xs text-slate-400">{goal.advice}</div>
						</div>
					{/each}
					{#if data.goalAssessments.length === 0}
						<div class="text-slate-500 text-sm">No goals configured</div>
					{/if}
				</div>
			</div>

			<!-- Budget Warnings -->
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Budget Alerts</h3>
				{#if data.budgetWarnings.length === 0}
					<div class="p-4 bg-green-500/10 border border-green-500/30 rounded-lg">
						<div class="flex items-center gap-2 text-green-400">
							<span>All categories within budget</span>
						</div>
					</div>
				{:else}
					<div class="space-y-3">
						{#each data.budgetWarnings as warning}
							<div class="p-3 rounded-lg border {warning.severity === 'critical' ? 'bg-red-500/10 border-red-500/30' : 'bg-amber-500/10 border-amber-500/30'}">
								<div class="flex items-start justify-between">
									<div>
										<div class="font-medium {warning.severity === 'critical' ? 'text-red-400' : 'text-amber-400'}">
											{warning.category}
										</div>
										<div class="text-xs text-slate-400 mt-1">
											{formatMoney(warning.spent)} / {formatMoney(warning.budget)}
										</div>
									</div>
									<div class="text-right">
										<div class="{warning.severity === 'critical' ? 'text-red-400' : 'text-amber-400'} font-bold">
											+{formatMoney(warning.overBy)}
										</div>
										<div class="text-xs text-slate-500">
											{warning.percentage.toFixed(0)}% of budget
										</div>
									</div>
								</div>
								{#if warning.note}
									<div class="text-xs text-slate-500 mt-2 italic border-t border-slate-700/50 pt-2">
										{warning.note}
									</div>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</div>

		<!-- Recommendations -->
		{#if data.recommendations.length > 0}
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Recommendations</h3>
				<div class="space-y-4">
					{#each data.recommendations as rec, i}
						{@const impactBadge = getImpactBadge(rec.impact)}
						<div class="flex gap-4 p-4 bg-slate-800/50 rounded-lg border border-slate-700/50">
							<div class="flex-shrink-0 w-8 h-8 rounded-full bg-indigo-500/20 text-indigo-400 flex items-center justify-center font-bold">
								{i + 1}
							</div>
							<div class="flex-1">
								<div class="flex items-center gap-2 mb-1">
									<span class="text-lg">{getCategoryIcon(rec.category)}</span>
									<span class="text-white font-medium">{rec.title}</span>
									<span class="px-2 py-0.5 rounded text-xs font-medium {impactBadge.bg} {impactBadge.text} capitalize">
										{rec.impact} impact
									</span>
								</div>
								<div class="text-sm text-slate-400">{rec.detail}</div>
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Opportunities -->
		{#if data.opportunities.length > 0}
			<div class="card">
				<h3 class="text-lg font-semibold text-white mb-4">Upcoming Opportunities</h3>
				<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
					{#each data.opportunities as opp}
						<div class="p-4 bg-gradient-to-br from-indigo-500/10 to-purple-500/10 rounded-lg border border-indigo-500/30">
							<div class="flex items-center gap-2 mb-2">
								<span class="text-xl">🗓️</span>
								<span class="text-white font-medium">{opp.title}</span>
							</div>
							<div class="text-sm text-slate-400 mb-2">{opp.description}</div>
							<div class="flex items-center gap-2 text-xs">
								<span class="px-2 py-0.5 bg-indigo-500/20 text-indigo-400 rounded">
									{opp.timeline}
								</span>
							</div>
							<div class="mt-3 text-sm text-slate-300 border-t border-slate-700 pt-3">
								{opp.action}
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Data Source -->
		<div class="card bg-slate-800/50">
			<div class="flex items-center gap-2 text-sm">
				<span class="text-green-400">*</span>
				<span class="text-slate-400">Analysis based on your transaction history and configured goals</span>
			</div>
		</div>
	{/if}
</div>
