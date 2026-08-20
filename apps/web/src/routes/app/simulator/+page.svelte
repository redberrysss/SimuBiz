<script lang="ts">
  import { API_BASE } from '$lib/config';
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import Chart from '$lib/components/Chart.svelte';

  let scenarioType = $state('PRICE_CHANGE');
  let scenarioName = $state('');
  let loading = $state(false);
  let result = $state<any>(null);
  let step = $state('input');
  let sensitivityData = $state<any>(null);
  let monteCarloResult = $state<any>(null);

  let priceChangePercent = $state(10);
  let demandElasticity = $state(-1.5);
  let salesChangePercent = $state(-20);
  let employeeCount = $state(2);
  let employeeSalary = $state(2800);
  let rentChange = $state(2000);
  let supplierCostPercent = $state(15);

  let comparisonChartOption = $state<any>(null);
  let profitChartOption = $state<any>(null);
  let sensitivityChartOption = $state<any>(null);
  let monteCarloChartOption = $state<any>(null);

  const businessId = 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11';

  const scenarioTypes = [
    { value: 'PRICE_CHANGE', label: 'Price Change' },
    { value: 'SALES_CHANGE', label: 'Sales Change' },
    { value: 'EMPLOYEE_CHANGE', label: 'Hire Employee' },
    { value: 'RENT_CHANGE', label: 'Rent Change' },
    { value: 'SUPPLIER_COST_CHANGE', label: 'Supplier Costs' }
  ];

  const quickActions = [
    { label: 'Increase prices 10%', type: 'PRICE_CHANGE', params: { priceChangePercent: 10 } },
    { label: 'Decrease prices 5%', type: 'PRICE_CHANGE', params: { priceChangePercent: -5 } },
    { label: 'Sales drop 20%', type: 'SALES_CHANGE', params: { salesChangePercent: -20 } },
    { label: 'Hire 2 staff', type: 'EMPLOYEE_CHANGE', params: { employeeCount: 2, employeeSalary: 2800 } },
    { label: 'Rent +RM2,000', type: 'RENT_CHANGE', params: { rentChange: 2000 } },
    { label: 'Supplier costs +15%', type: 'SUPPLIER_COST_CHANGE', params: { supplierCostPercent: 15 } }
  ];

  onMount(() => {
    const type = $page.url.searchParams.get('type');
    if (type) scenarioType = type;
  });

  function getParameters(): any {
    switch (scenarioType) {
      case 'PRICE_CHANGE': return { priceChangePercent, demandElasticity };
      case 'SALES_CHANGE': return { salesChangePercent };
      case 'EMPLOYEE_CHANGE': return { employeeChange: employeeCount, salaryChange: employeeSalary };
      case 'RENT_CHANGE': return { rentChange };
      case 'SUPPLIER_COST_CHANGE': return { supplierCostPercent };
      default: return {};
    }
  }

  async function runSimulation() {
    loading = true;
    step = 'simulating';

    try {
      const token = localStorage.getItem('token');
      const headers = { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` };

      const createRes = await fetch(`${API_BASE}/api/businesses/${businessId}/scenarios`, {
        method: 'POST', headers,
        body: JSON.stringify({ name: scenarioName || `${scenarioType} Scenario`, type: scenarioType, parameters: getParameters() })
      });

      if (!createRes.ok) throw new Error('Failed to create scenario');
      const scenario = await createRes.json();

      const simRes = await fetch(`${API_BASE}/api/businesses/${businessId}/scenarios/${scenario.id}/simulate`, {
        method: 'POST', headers: { 'Authorization': `Bearer ${token}` }
      });

      if (!simRes.ok) throw new Error('Failed to run simulation');
      result = await simRes.json();

      buildComparisonChart(result);
      buildProfitChart(result);

      // Fetch sensitivity data
      const sensRes = await fetch(`${API_BASE}/api/businesses/${businessId}/sensitivity`, {
        headers: { 'Authorization': `Bearer ${token}` }
      });
      if (sensRes.ok) {
        sensitivityData = await sensRes.json();
        buildSensitivityChart(sensitivityData);
      }

      // Run Monte Carlo
      const mcRes = await fetch(`${API_BASE}/api/businesses/${businessId}/montecarlo`, {
        method: 'POST', headers, body: JSON.stringify({})
      });
      if (mcRes.ok) {
        monteCarloResult = await mcRes.json();
        buildMonteCarloChart(monteCarloResult);
      }

      await new Promise(r => setTimeout(r, 1500));
      step = 'results';
    } catch (e) {
      console.error('Simulation failed:', e);
      step = 'input';
    } finally {
      loading = false;
    }
  }

  function buildComparisonChart(r: any) {
    comparisonChartOption = {
      tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
      legend: { data: ['Current', 'Projected'] },
      grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
      xAxis: { type: 'category', data: ['Revenue', 'COGS', 'Gross Profit', 'Op. Expenses', 'Net Profit'] },
      yAxis: { type: 'value', axisLabel: { formatter: 'RM{value}' } },
      series: [
        { name: 'Current', type: 'bar', data: [r.current.revenue, r.current.cogs, r.current.grossProfit, r.current.operatingExpenses, r.current.netProfit], itemStyle: { color: '#94a3b8' } },
        { name: 'Projected', type: 'bar', data: [r.projected.revenue, r.projected.cogs, r.projected.grossProfit, r.projected.operatingExpenses, r.projected.netProfit], itemStyle: { color: '#16a34a' } }
      ]
    };
  }

  function buildProfitChart(r: any) {
    const months = ['Current', 'Month 1', 'Month 2', 'Month 3', 'Month 4', 'Month 5', 'Month 6'];
    const currentProfit = r.current.netProfit;
    const projectedProfit = r.projected.netProfit;
    const currentData = months.map(() => currentProfit);
    const projectedData = months.map((_, i) => i === 0 ? currentProfit : projectedProfit);

    profitChartOption = {
      tooltip: { trigger: 'axis' },
      legend: { data: ['Current Path', 'Projected Path'] },
      grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
      xAxis: { type: 'category', data: months },
      yAxis: { type: 'value', axisLabel: { formatter: 'RM{value}' } },
      series: [
        { name: 'Current Path', type: 'line', data: currentData, lineStyle: { type: 'dashed' }, itemStyle: { color: '#94a3b8' } },
        { name: 'Projected Path', type: 'line', data: projectedData, smooth: true, areaStyle: { opacity: 0.1 }, itemStyle: { color: '#16a34a' } }
      ]
    };
  }

  function buildSensitivityChart(data: any) {
    if (!data || data.length === 0) return;
    const priceData = data.find((d: any) => d.parameterName.includes('Price'));
    if (!priceData) return;

    sensitivityChartOption = {
      tooltip: { trigger: 'axis' },
      legend: { data: ['Revenue', 'Profit'] },
      grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
      xAxis: { type: 'category', data: priceData.points.map((p: any) => `${p.parameterChange > 0 ? '+' : ''}${p.parameterChange}%`) },
      yAxis: { type: 'value', axisLabel: { formatter: 'RM{value}' } },
      series: [
        { name: 'Revenue', type: 'bar', data: priceData.points.map((p: any) => p.revenue), itemStyle: { color: '#3b82f6' } },
        { name: 'Profit', type: 'bar', data: priceData.points.map((p: any) => p.profit), itemStyle: { color: '#16a34a' } }
      ]
    };
  }

  function buildMonteCarloChart(mc: any) {
    if (!mc || !mc.profitDistribution) return;
    const bins = 20;
    const min = mc.profitDistribution[0];
    const max = mc.profitDistribution[mc.profitDistribution.length - 1];
    const binSize = (max - min) / bins;
    const histogram: number[] = new Array(bins).fill(0);
    const labels: string[] = [];

    for (let i = 0; i < bins; i++) {
      const low = min + i * binSize;
      const high = low + binSize;
      labels.push(`${Math.round(low)}`);
      for (const v of mc.profitDistribution) {
        if (v >= low && v < high) histogram[i]++;
      }
    }

    monteCarloChartOption = {
      tooltip: { trigger: 'axis' },
      grid: { left: '3%', right: '4%', bottom: '10%', containLabel: true },
      xAxis: { type: 'category', data: labels, axisLabel: { rotate: 45, fontSize: 10 } },
      yAxis: { type: 'value', name: 'Frequency' },
      series: [{
        type: 'bar',
        data: histogram,
        itemStyle: {
          color: (params: any) => {
            const idx = params.dataIndex;
            const profitAtBin = min + idx * binSize;
            return profitAtBin >= 0 ? '#16a34a' : '#ef4444';
          }
        }
      }]
    };
  }

  function formatCurrency(v: number) {
    return new Intl.NumberFormat('en-MY', { style: 'currency', currency: 'MYR', minimumFractionDigits: 0 }).format(v);
  }

  function applyQuickAction(action: any) {
    scenarioType = action.type;
    if (action.params.priceChangePercent !== undefined) priceChangePercent = action.params.priceChangePercent;
    if (action.params.salesChangePercent !== undefined) salesChangePercent = action.params.salesChangePercent;
    if (action.params.employeeCount !== undefined) employeeCount = action.params.employeeCount;
    if (action.params.employeeSalary !== undefined) employeeSalary = action.params.employeeSalary;
    if (action.params.rentChange !== undefined) rentChange = action.params.rentChange;
    if (action.params.supplierCostPercent !== undefined) supplierCostPercent = action.params.supplierCostPercent;
  }
</script>

<svelte:head><title>Simulator - SimuBiz AI</title></svelte:head>

<div class="space-y-6">
  <div>
    <h1 class="text-2xl font-bold">What would happen if...</h1>
    <p class="text-[var(--text-secondary)] text-sm mt-1">Configure your scenario and run the simulation</p>
  </div>

  {#if step === 'input'}
    <div class="card-elevated p-4">
      <div class="text-sm font-medium mb-3">Quick Actions</div>
      <div class="flex flex-wrap gap-2">
        {#each quickActions as action}
          <button class="px-3 py-1.5 text-sm rounded-lg border border-[var(--border-color)] hover:border-[var(--accent)] hover:bg-[var(--accent)]/5 transition-colors" onclick={() => applyQuickAction(action)}>
            {action.label}
          </button>
        {/each}
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div class="lg:col-span-2 card-elevated p-6">
        <h2 class="text-lg font-semibold mb-4">Scenario Configuration</h2>
        <div class="space-y-4">
          <div>
            <label for="scenario-name" class="block text-sm font-medium mb-1">Scenario Name</label>
            <input id="scenario-name" type="text" bind:value={scenarioName} class="input" placeholder="e.g., Price increase for Q3" />
          </div>
          <div>
            <label for="scenario-type" class="block text-sm font-medium mb-1">Scenario Type</label>
            <select id="scenario-type" bind:value={scenarioType} class="input">
              {#each scenarioTypes as type}
                <option value={type.value}>{type.label}</option>
              {/each}
            </select>
          </div>

          {#if scenarioType === 'PRICE_CHANGE'}
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label for="price-change" class="block text-sm font-medium mb-1">Price Change (%)</label>
                <input id="price-change" type="number" bind:value={priceChangePercent} class="input" step="0.5" />
              </div>
              <div>
                <label for="elasticity" class="block text-sm font-medium mb-1">Demand Elasticity</label>
                <input id="elasticity" type="number" bind:value={demandElasticity} class="input" step="0.1" />
                <p class="text-xs text-[var(--text-muted)] mt-1">How much demand changes with price</p>
              </div>
            </div>
          {:else if scenarioType === 'SALES_CHANGE'}
            <div>
              <label for="sales-change" class="block text-sm font-medium mb-1">Sales Change (%)</label>
              <input id="sales-change" type="number" bind:value={salesChangePercent} class="input" step="1" />
            </div>
          {:else if scenarioType === 'EMPLOYEE_CHANGE'}
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label for="emp-count" class="block text-sm font-medium mb-1">Number of Employees</label>
                <input id="emp-count" type="number" bind:value={employeeCount} class="input" min="1" />
              </div>
              <div>
                <label for="emp-salary" class="block text-sm font-medium mb-1">Monthly Salary (MYR)</label>
                <input id="emp-salary" type="number" bind:value={employeeSalary} class="input" step="100" />
              </div>
            </div>
          {:else if scenarioType === 'RENT_CHANGE'}
            <div>
              <label for="rent-change" class="block text-sm font-medium mb-1">Rent Change (MYR)</label>
              <input id="rent-change" type="number" bind:value={rentChange} class="input" step="100" />
              <p class="text-xs text-[var(--text-muted)] mt-1">Use negative for rent decrease</p>
            </div>
          {:else if scenarioType === 'SUPPLIER_COST_CHANGE'}
            <div>
              <label for="supplier-cost" class="block text-sm font-medium mb-1">Supplier Cost Change (%)</label>
              <input id="supplier-cost" type="number" bind:value={supplierCostPercent} class="input" step="1" />
            </div>
          {/if}
        </div>

        <div class="mt-6">
          <button class="w-full btn-primary py-3 text-base font-semibold" onclick={runSimulation}>
            Run Simulation
          </button>
        </div>
      </div>

      <div class="card-elevated p-6">
        <h2 class="text-lg font-semibold mb-4">Assumptions</h2>
        <div class="space-y-3 text-sm">
          <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
            <div class="font-medium">Demand Elasticity</div>
            <div class="text-[var(--text-secondary)]">Default: -1.5</div>
            <div class="text-xs text-[var(--text-muted)] mt-1">A 10% price increase typically reduces demand by 15%</div>
          </div>
          <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
            <div class="font-medium">Cost Behavior</div>
            <div class="text-[var(--text-secondary)]">Fixed costs remain constant</div>
            <div class="text-xs text-[var(--text-muted)] mt-1">Variable costs scale with sales volume</div>
          </div>
          <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
            <div class="font-medium">Calculation Method</div>
            <div class="text-[var(--text-secondary)]">Deterministic</div>
            <div class="text-xs text-[var(--text-muted)] mt-1">All numbers are calculated, not predicted by AI</div>
          </div>
        </div>
      </div>
    </div>

  {:else if step === 'simulating'}
    <div class="max-w-2xl mx-auto">
      <div class="card-elevated p-8">
        <h2 class="text-xl font-semibold text-center mb-8">Running Simulation</h2>
        <div class="space-y-4">
          {#each ['ANALYZING BUSINESS MODEL', 'Loading revenue data', 'Loading expense data', 'Loading products', 'Loading customers', 'Running scenario', 'Calculating projected impact'] as simStep, i}
            <div class="flex items-center gap-3">
              {#if i < 6}
                <span class="text-green-500">✓</span>
                <span class="text-sm">{simStep}</span>
              {:else}
                <span class="text-[var(--accent)] animate-pulse">◉</span>
                <span class="text-sm font-medium">{simStep}</span>
              {/if}
            </div>
          {/each}
        </div>
      </div>
    </div>

  {:else if step === 'results' && result}
    <div class="space-y-6">
      <div class="flex items-center justify-between">
        <h2 class="text-xl font-bold">Simulation Results</h2>
        <button class="btn-secondary" onclick={() => { step = 'input'; result = null; }}>New Simulation</button>
      </div>

      <!-- Current vs Projected -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div class="card-elevated p-6">
          <h3 class="text-sm uppercase tracking-wider text-[var(--text-muted)] mb-4">Current</h3>
          <div class="space-y-3">
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Revenue</span><span class="text-xl font-bold">{formatCurrency(result.current.revenue)}</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">COGS</span><span class="text-xl font-bold">{formatCurrency(result.current.cogs)}</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Gross Profit</span><span class="text-xl font-bold">{formatCurrency(result.current.grossProfit)}</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Op. Expenses</span><span class="text-xl font-bold">{formatCurrency(result.current.operatingExpenses)}</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Net Profit</span><span class="text-xl font-bold">{formatCurrency(result.current.netProfit)}</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Margin</span><span class="text-xl font-bold">{result.current.netMargin.toFixed(1)}%</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Customers</span><span class="text-xl font-bold">{result.current.customers.toLocaleString()}</span></div>
          </div>
        </div>

        <div class="card-elevated p-6 border-[var(--accent)]">
          <h3 class="text-sm uppercase tracking-wider text-[var(--accent)] mb-4">Projected</h3>
          <div class="space-y-3">
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Revenue</span><span class="text-xl font-bold">{formatCurrency(result.projected.revenue)}</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">COGS</span><span class="text-xl font-bold">{formatCurrency(result.projected.cogs)}</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Gross Profit</span><span class="text-xl font-bold">{formatCurrency(result.projected.grossProfit)}</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Op. Expenses</span><span class="text-xl font-bold">{formatCurrency(result.projected.operatingExpenses)}</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Net Profit</span><span class="text-xl font-bold">{formatCurrency(result.projected.netProfit)}</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Margin</span><span class="text-xl font-bold">{result.projected.netMargin.toFixed(1)}%</span></div>
            <div class="flex justify-between items-baseline"><span class="text-[var(--text-secondary)]">Customers</span><span class="text-xl font-bold">{result.projected.customers.toLocaleString()}</span></div>
          </div>
        </div>
      </div>

      <!-- Changes Summary -->
      <div class="card-elevated p-6">
        <h3 class="font-semibold mb-4">Impact Summary</h3>
        <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
          {#each result.changes.filter((c: any) => ['Revenue', 'Net Profit', 'Net Margin', 'Customers'].includes(c.metric)) as change}
            <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
              <div class="text-xs text-[var(--text-muted)] mb-1">{change.metric}</div>
              <div class="flex items-baseline gap-2">
                <span class="text-lg font-bold">{change.metric === 'Customers' ? change.projected.toLocaleString() : formatCurrency(change.projected)}</span>
                <span class="badge-{change.direction === 'positive' ? 'positive' : change.direction === 'negative' ? 'negative' : 'neutral'} text-xs">
                  {change.direction === 'positive' ? '↑' : change.direction === 'negative' ? '↓' : '→'}
                  {change.change > 0 ? '+' : ''}{change.change}%
                </span>
              </div>
            </div>
          {/each}
        </div>
      </div>

      <!-- Charts -->
      {#if comparisonChartOption}
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <div class="card-elevated p-6">
            <h3 class="font-semibold mb-4">Current vs Projected</h3>
            <Chart option={comparisonChartOption} height="300px" />
          </div>
          {#if profitChartOption}
            <div class="card-elevated p-6">
              <h3 class="font-semibold mb-4">6-Month Profit Projection</h3>
              <Chart option={profitChartOption} height="300px" />
            </div>
          {/if}
        </div>
      {/if}

      <!-- Sensitivity Analysis -->
      {#if sensitivityChartOption}
        <div class="card-elevated p-6">
          <h3 class="font-semibold mb-4">Sensitivity Analysis - Price Impact</h3>
          <Chart option={sensitivityChartOption} height="300px" />
        </div>
      {/if}

      <!-- Monte Carlo -->
      {#if monteCarloResult && monteCarloChartOption}
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <div class="card-elevated p-6">
            <h3 class="font-semibold mb-4">Monte Carlo Simulation ({monteCarloResult.iterations} iterations)</h3>
            <Chart option={monteCarloChartOption} height="300px" />
          </div>
          <div class="card-elevated p-6">
            <h3 class="font-semibold mb-4">Probability Analysis</h3>
            <div class="space-y-4">
              <div class="p-4 rounded-lg bg-[var(--bg-tertiary)]">
                <div class="text-sm text-[var(--text-muted)]">Probability of Positive Profit</div>
                <div class="text-2xl font-bold text-green-600">{monteCarloResult.probPositiveProfit.toFixed(1)}%</div>
              </div>
              <div class="p-4 rounded-lg bg-[var(--bg-tertiary)]">
                <div class="text-sm text-[var(--text-muted)]">Probability of Negative Cash Flow</div>
                <div class="text-2xl font-bold text-red-600">{monteCarloResult.probNegativeCashFlow.toFixed(1)}%</div>
              </div>
              <div class="p-4 rounded-lg bg-[var(--bg-tertiary)]">
                <div class="text-sm text-[var(--text-muted)]">Expected Monthly Profit</div>
                <div class="text-2xl font-bold">{formatCurrency(monteCarloResult.meanProfit)}</div>
              </div>
              <div class="p-4 rounded-lg bg-[var(--bg-tertiary)]">
                <div class="text-sm text-[var(--text-muted)]">Profit Range (P10-P90)</div>
                <div class="text-lg font-bold">{formatCurrency(monteCarloResult.profitPercentiles?.p10 || 0)} - {formatCurrency(monteCarloResult.profitPercentiles?.p90 || 0)}</div>
              </div>
            </div>
          </div>
        </div>
      {/if}

      <!-- Assumptions -->
      {#if result.assumptions?.length > 0}
        <div class="card-elevated p-6">
          <h3 class="font-semibold mb-3">Assumptions Used</h3>
          <ul class="space-y-2">
            {#each result.assumptions as assumption}
              <li class="flex items-center gap-2 text-sm text-[var(--text-secondary)]">
                <span class="text-[var(--accent)]">•</span> {assumption}
              </li>
            {/each}
          </ul>
        </div>
      {/if}

      <!-- Risk Analysis -->
      {#if result.riskAnalysis?.length > 0}
        <div class="card-elevated p-6">
          <h3 class="font-semibold mb-3">Risk Analysis</h3>
          <div class="space-y-3">
            {#each result.riskAnalysis as risk}
              <div class="flex items-start gap-3 p-3 rounded-lg {risk.level === 'high' ? 'bg-red-500/5 border border-red-500/20' : 'bg-yellow-500/5 border border-yellow-500/20'}">
                <span class={risk.level === 'high' ? 'text-red-500' : 'text-yellow-500'}>{risk.level === 'high' ? '🔴' : '🟡'}</span>
                <div>
                  <div class="text-sm font-medium">{risk.type}</div>
                  <div class="text-xs text-[var(--text-secondary)]">{risk.message}</div>
                </div>
              </div>
            {/each}
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>
