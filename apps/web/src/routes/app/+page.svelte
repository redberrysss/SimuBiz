<script lang="ts">
  import { API_BASE } from '$lib/config';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import Chart from '$lib/components/Chart.svelte';
  import ScoreGauge from '$lib/components/ScoreGauge.svelte';

  let business = $state<any>(null);
  let healthScore = $state<any>(null);
  let loading = $state(true);
  let revenueChartOption = $state<any>(null);

  const businessId = 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11';

  onMount(async () => {
    const token = localStorage.getItem('token');
    if (!token) { goto('/login'); return; }

    try {
      const headers = { 'Authorization': `Bearer ${token}` };
      const [bizRes, healthRes] = await Promise.all([
        fetch(`${API_BASE}/api/demo/business`),
        fetch(`${API_BASE}/api/businesses/${businessId}/health`, { headers })
      ]);

      if (bizRes.ok) business = await bizRes.json();
      if (healthRes.ok) healthScore = await healthRes.json();

      revenueChartOption = {
        tooltip: { trigger: 'axis' },
        grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
        xAxis: { type: 'category', data: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun'] },
        yAxis: { type: 'value', axisLabel: { formatter: 'RM{value}' } },
        series: [{
          name: 'Revenue',
          type: 'line',
          smooth: true,
          data: [42000, 44000, 46000, 45000, 47000, 48000],
          areaStyle: { opacity: 0.1 },
          itemStyle: { color: '#16a34a' }
        }]
      };
    } catch (e) {
      console.error('Failed to load');
    } finally {
      loading = false;
    }
  });

  function formatCurrency(v: number) {
    return new Intl.NumberFormat('en-MY', { style: 'currency', currency: 'MYR', minimumFractionDigits: 0 }).format(v);
  }
</script>

<svelte:head><title>Dashboard - SimuBiz AI</title></svelte:head>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-bold">Dashboard</h1>
      <p class="text-[var(--text-secondary)] text-sm">{business?.name || 'Your business'} overview</p>
    </div>
    <a href="/app/simulator" class="btn-primary">New Simulation</a>
  </div>

  {#if loading}
    <div class="card-elevated p-8 text-center animate-pulse text-[var(--text-muted)]">Loading...</div>
  {:else}
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="card-elevated p-4">
        <div class="text-sm text-[var(--text-muted)] mb-1">Monthly Revenue</div>
        <div class="text-2xl font-bold">{formatCurrency(business?.monthlyRevenue || 48000)}</div>
        <div class="badge-positive mt-1"><span>↑</span> +5.2%</div>
      </div>
      <div class="card-elevated p-4">
        <div class="text-sm text-[var(--text-muted)] mb-1">Net Profit</div>
        <div class="text-2xl font-bold">{formatCurrency(12000)}</div>
        <div class="badge-positive mt-1"><span>↑</span> +3.8%</div>
      </div>
      <div class="card-elevated p-4">
        <div class="text-sm text-[var(--text-muted)] mb-1">Net Margin</div>
        <div class="text-2xl font-bold">25.0%</div>
        <div class="badge-neutral mt-1"><span>→</span> +0.2pp</div>
      </div>
      <div class="card-elevated p-4">
        <div class="text-sm text-[var(--text-muted)] mb-1">Monthly Customers</div>
        <div class="text-2xl font-bold">{(business?.monthlyCustomers || 3840).toLocaleString()}</div>
        <div class="badge-positive mt-1"><span>↑</span> +2.1%</div>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div class="lg:col-span-2 card-elevated p-6">
        <h2 class="text-lg font-semibold mb-4">Revenue Trend</h2>
        {#if revenueChartOption}
          <Chart option={revenueChartOption} height="300px" />
        {/if}
      </div>

      <div class="card-elevated p-6">
        <h2 class="text-lg font-semibold mb-4">Business Health</h2>
        {#if healthScore}
          <div class="flex flex-col items-center">
            <ScoreGauge value={healthScore.overall} size="lg" />
            <div class="w-full mt-6 space-y-3">
              <div class="flex justify-between text-sm">
                <span class="text-[var(--text-secondary)]">Financial Health</span>
                <span class="font-medium">{healthScore.financialHealth.score}/100</span>
              </div>
              <div class="flex justify-between text-sm">
                <span class="text-[var(--text-secondary)]">Profitability</span>
                <span class="font-medium">{healthScore.profitability.score}/100</span>
              </div>
              <div class="flex justify-between text-sm">
                <span class="text-[var(--text-secondary)]">Operations</span>
                <span class="font-medium">{healthScore.operationalEfficiency.score}/100</span>
              </div>
              <div class="flex justify-between text-sm">
                <span class="text-[var(--text-secondary)]">Risk</span>
                <span class="font-medium">{healthScore.risk.score}/100</span>
              </div>
            </div>
          </div>
        {:else}
          <div class="text-center py-8 text-[var(--text-muted)]">Loading health score...</div>
        {/if}
      </div>
    </div>

    <div class="card-elevated p-6">
      <h2 class="text-lg font-semibold mb-4">Quick Simulation</h2>
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
        <a href="/app/simulator?type=PRICE_CHANGE" class="p-4 rounded-lg border border-[var(--border-color)] hover:border-[var(--accent)] transition-colors text-left">
          <div class="text-sm font-medium">Increase Prices</div>
          <div class="text-xs text-[var(--text-muted)] mt-1">See impact on revenue and demand</div>
        </a>
        <a href="/app/simulator?type=SALES_CHANGE" class="p-4 rounded-lg border border-[var(--border-color)] hover:border-[var(--accent)] transition-colors text-left">
          <div class="text-sm font-medium">Sales Change</div>
          <div class="text-xs text-[var(--text-muted)] mt-1">Simulate volume changes</div>
        </a>
        <a href="/app/simulator?type=EMPLOYEE_CHANGE" class="p-4 rounded-lg border border-[var(--border-color)] hover:border-[var(--accent)] transition-colors text-left">
          <div class="text-sm font-medium">Hire Employee</div>
          <div class="text-xs text-[var(--text-muted)] mt-1">Cost impact of new hires</div>
        </a>
        <a href="/app/simulator" class="p-4 rounded-lg border border-[var(--border-color)] border-dashed hover:border-[var(--accent)] transition-colors text-left">
          <div class="text-sm font-medium text-[var(--accent)]">Custom Scenario</div>
          <div class="text-xs text-[var(--text-muted)] mt-1">Create your own simulation</div>
        </a>
      </div>
    </div>
  {/if}
</div>
