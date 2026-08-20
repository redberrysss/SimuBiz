<script lang="ts">
  import { API_BASE } from '$lib/config';
  import { onMount } from 'svelte';
  import Chart from '$lib/components/Chart.svelte';

  let scenarios = $state<any[]>([]);
  let selectedIds = $state<string[]>([]);
  let comparison = $state<any>(null);
  let loading = $state(true);
  let comparing = $state(false);
  let chartOption = $state<any>(null);

  const businessId = 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11';

  onMount(async () => {
    const token = localStorage.getItem('token');
    try {
      const res = await fetch(`${API_BASE}/api/businesses/${businessId}/scenarios`, {
        headers: { 'Authorization': `Bearer ${token}` }
      });
      if (res.ok) scenarios = await res.json();
    } catch (e) {} finally { loading = false; }
  });

  function toggleSelection(id: string) {
    if (selectedIds.includes(id)) {
      selectedIds = selectedIds.filter(i => i !== id);
    } else if (selectedIds.length < 4) {
      selectedIds = [...selectedIds, id];
    }
  }

  async function runComparison() {
    if (selectedIds.length < 2) return;
    comparing = true;

    try {
      const token = localStorage.getItem('token');
      const res = await fetch(`${API_BASE}/api/businesses/${businessId}/compare`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
        body: JSON.stringify({ scenarioIds: selectedIds })
      });
      if (res.ok) {
        comparison = await res.json();
        buildComparisonChart(comparison);
      }
    } catch (e) {} finally { comparing = false; }
  }

  function buildComparisonChart(data: any) {
    const names = data.map((d: any) => d.name);
    const revenues = data.map((d: any) => d.result?.projected?.revenue || 0);
    const profits = data.map((d: any) => d.result?.projected?.netProfit || 0);
    const margins = data.map((d: any) => d.result?.projected?.netMargin || 0);

    chartOption = {
      tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
      legend: { data: ['Revenue', 'Profit'] },
      grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
      xAxis: { type: 'category', data: names },
      yAxis: { type: 'value', axisLabel: { formatter: 'RM{value}' } },
      series: [
        { name: 'Revenue', type: 'bar', data: revenues, itemStyle: { color: '#3b82f6' } },
        { name: 'Profit', type: 'bar', data: profits, itemStyle: { color: '#16a34a' } }
      ]
    };
  }

  function formatCurrency(v: number) {
    return new Intl.NumberFormat('en-MY', { style: 'currency', currency: 'MYR', minimumFractionDigits: 0 }).format(v);
  }
</script>

<svelte:head><title>Scenario Comparison - SimuBiz AI</title></svelte:head>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-bold">Scenario Comparison</h1>
      <p class="text-[var(--text-secondary)] text-sm">Compare multiple scenarios side by side</p>
    </div>
    <button class="btn-primary" onclick={runComparison} disabled={selectedIds.length < 2 || comparing}>
      {comparing ? 'Comparing...' : `Compare ${selectedIds.length} Scenarios`}
    </button>
  </div>

  {#if loading}
    <div class="card-elevated p-8 text-center animate-pulse text-[var(--text-muted)]">Loading scenarios...</div>
  {:else}
    <div class="card-elevated p-6">
      <h2 class="font-semibold mb-4">Select Scenarios to Compare (2-4)</h2>
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
        {#each scenarios as scenario}
          <button
            class="p-4 rounded-lg border text-left transition-colors {selectedIds.includes(scenario.id) ? 'border-[var(--accent)] bg-[var(--accent)]/5' : 'border-[var(--border-color)] hover:border-[var(--accent)]'}"
            onclick={() => toggleSelection(scenario.id)}
          >
            <div class="flex items-center justify-between mb-2">
              <span class="font-medium text-sm">{scenario.name}</span>
              {#if selectedIds.includes(scenario.id)}
                <span class="w-5 h-5 bg-[var(--accent)] rounded-full flex items-center justify-center text-white text-xs">✓</span>
              {/if}
            </div>
            <div class="text-xs text-[var(--text-muted)]">{scenario.type}</div>
          </button>
        {/each}
      </div>
    </div>

    {#if comparison}
      {#if chartOption}
        <div class="card-elevated p-6">
          <h3 class="font-semibold mb-4">Visual Comparison</h3>
          <Chart option={chartOption} height="350px" />
        </div>
      {/if}

      <div class="card-elevated overflow-x-auto">
        <table class="w-full text-sm">
          <thead>
            <tr class="border-b border-[var(--border-color)]">
              <th class="text-left py-3 px-4 font-medium text-[var(--text-secondary)]">Metric</th>
              {#each comparison as comp}
                <th class="text-right py-3 px-4 font-medium text-[var(--text-secondary)]">{comp.name}</th>
              {/each}
            </tr>
          </thead>
          <tbody>
            <tr class="border-b border-[var(--border-color)]">
              <td class="py-3 px-4 text-[var(--text-secondary)]">Revenue</td>
              {#each comparison as comp}
                <td class="text-right py-3 px-4 font-medium">{formatCurrency(comp.result?.projected?.revenue || 0)}</td>
              {/each}
            </tr>
            <tr class="border-b border-[var(--border-color)]">
              <td class="py-3 px-4 text-[var(--text-secondary)]">COGS</td>
              {#each comparison as comp}
                <td class="text-right py-3 px-4">{formatCurrency(comp.result?.projected?.cogs || 0)}</td>
              {/each}
            </tr>
            <tr class="border-b border-[var(--border-color)]">
              <td class="py-3 px-4 text-[var(--text-secondary)]">Net Profit</td>
              {#each comparison as comp}
                <td class="text-right py-3 px-4 font-medium {(comp.result?.projected?.netProfit || 0) > 0 ? 'text-green-600' : 'text-red-600'}">{formatCurrency(comp.result?.projected?.netProfit || 0)}</td>
              {/each}
            </tr>
            <tr class="border-b border-[var(--border-color)]">
              <td class="py-3 px-4 text-[var(--text-secondary)]">Net Margin</td>
              {#each comparison as comp}
                <td class="text-right py-3 px-4">{(comp.result?.projected?.netMargin || 0).toFixed(1)}%</td>
              {/each}
            </tr>
            <tr class="border-b border-[var(--border-color)]">
              <td class="py-3 px-4 text-[var(--text-secondary)]">Customers</td>
              {#each comparison as comp}
                <td class="text-right py-3 px-4">{(comp.result?.projected?.customers || 0).toLocaleString()}</td>
              {/each}
            </tr>
            <tr>
              <td class="py-3 px-4 text-[var(--text-secondary)]">Risks</td>
              {#each comparison as comp}
                <td class="text-right py-3 px-4">
                  <span class="{(comp.result?.riskAnalysis?.length || 0) > 0 ? 'text-yellow-600' : 'text-green-600'}">
                    {comp.result?.riskAnalysis?.length || 0} risks
                  </span>
                </td>
              {/each}
            </tr>
          </tbody>
        </table>
      </div>
    {/if}
  {/if}
</div>
