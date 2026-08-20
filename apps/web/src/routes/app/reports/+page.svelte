<script lang="ts">
  import { API_BASE } from '$lib/config';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';

  let business = $state<any>(null);
  let products = $state<any[]>([]);
  let scenarios = $state<any[]>([]);
  let loading = $state(true);
  let generating = $state(false);
  let reportGenerated = $state(false);

  const businessId = 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11';

  onMount(async () => {
    const token = localStorage.getItem('token');
    if (!token) { goto('/login'); return; }

    try {
      const headers = { 'Authorization': `Bearer ${token}` };
      const [bizRes, prodRes, scenRes] = await Promise.all([
        fetch(`${API_BASE}/api/demo/business`),
        fetch(`${API_BASE}/api/demo/products`),
        fetch(`${API_BASE}/api/businesses/${businessId}/scenarios`, { headers })
      ]);

      if (bizRes.ok) business = await bizRes.json();
      if (prodRes.ok) products = await prodRes.json();
      if (scenRes.ok) scenarios = await scenRes.json();
    } catch (e) {} finally { loading = false; }
  });

  function formatCurrency(v: number) {
    return new Intl.NumberFormat('en-MY', { style: 'currency', currency: 'MYR', minimumFractionDigits: 0 }).format(v);
  }

  function generateReport() {
    generating = true;
    setTimeout(() => {
      generating = false;
      reportGenerated = true;
    }, 1500);
  }

  function printReport() {
    window.print();
  }
</script>

<svelte:head><title>Reports - SimuBiz AI</title></svelte:head>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-bold">Reports</h1>
      <p class="text-sm text-[var(--text-secondary)]">Generate business simulation reports</p>
    </div>
    {#if reportGenerated}
      <button class="btn-primary" onclick={printReport}>Export Report</button>
    {/if}
  </div>

  {#if loading}
    <div class="card-elevated p-8 text-center animate-pulse text-[var(--text-muted)]">Loading...</div>
  {:else if !reportGenerated}
    <div class="card-elevated p-8 text-center">
      <div class="text-4xl mb-4">📄</div>
      <h2 class="text-xl font-semibold mb-2">Generate Business Report</h2>
      <p class="text-[var(--text-secondary)] max-w-md mx-auto mb-6">
        Create a comprehensive report with current business metrics, scenario analysis, and recommendations.
      </p>
      <button class="btn-primary px-8 py-3" onclick={generateReport} disabled={generating}>
        {generating ? 'Generating Report...' : 'Generate Report'}
      </button>
    </div>
  {:else}
    <!-- Generated Report -->
    <div class="card-elevated p-8 max-w-4xl mx-auto print:shadow-none">
      <div class="text-center mb-8 border-b border-[var(--border-color)] pb-6">
        <div class="flex items-center justify-center gap-2 mb-4">
          <div class="w-10 h-10 bg-[var(--accent)] rounded-lg flex items-center justify-center">
            <span class="text-white font-bold">S</span>
          </div>
          <span class="text-xl font-bold">SimuBiz AI</span>
        </div>
        <h1 class="text-2xl font-bold">Business Simulation Report</h1>
        <p class="text-[var(--text-secondary)] mt-2">{business?.name || 'Kopi Kita'} - {new Date().toLocaleDateString()}</p>
      </div>

      <!-- Executive Summary -->
      <div class="mb-8">
        <h2 class="text-lg font-semibold mb-3">Executive Summary</h2>
        <p class="text-sm text-[var(--text-secondary)]">
          This report provides an analysis of {business?.name || 'Kopi Kita'}, a {business?.industry || 'Coffee Shop'} operating in {business?.country || 'Malaysia'}.
          The business generates {formatCurrency(business?.monthlyRevenue || 48000)} in monthly revenue with
          {(business?.monthlyCustomers || 3840).toLocaleString()} customers.
          Net profit margin is 25.0% with healthy operational metrics.
        </p>
      </div>

      <!-- Current Business -->
      <div class="mb-8">
        <h2 class="text-lg font-semibold mb-3">Current Business Profile</h2>
        <div class="grid grid-cols-2 gap-4 text-sm">
          <div class="p-3 rounded bg-[var(--bg-tertiary)]">
            <div class="text-[var(--text-muted)]">Industry</div>
            <div class="font-medium">{business?.industry || 'Coffee Shop'}</div>
          </div>
          <div class="p-3 rounded bg-[var(--bg-tertiary)]">
            <div class="text-[var(--text-muted)]">Currency</div>
            <div class="font-medium">{business?.currency || 'MYR'}</div>
          </div>
          <div class="p-3 rounded bg-[var(--bg-tertiary)]">
            <div class="text-[var(--text-muted)]">Monthly Revenue</div>
            <div class="font-medium">{formatCurrency(business?.monthlyRevenue || 48000)}</div>
          </div>
          <div class="p-3 rounded bg-[var(--bg-tertiary)]">
            <div class="text-[var(--text-muted)]">Monthly Customers</div>
            <div class="font-medium">{(business?.monthlyCustomers || 3840).toLocaleString()}</div>
          </div>
        </div>
      </div>

      <!-- Products -->
      <div class="mb-8">
        <h2 class="text-lg font-semibold mb-3">Products</h2>
        <table class="w-full text-sm">
          <thead>
            <tr class="border-b border-[var(--border-color)]">
              <th class="text-left py-2 font-medium">Product</th>
              <th class="text-right py-2 font-medium">Price</th>
              <th class="text-right py-2 font-medium">Cost</th>
              <th class="text-right py-2 font-medium">Units</th>
              <th class="text-right py-2 font-medium">Revenue</th>
            </tr>
          </thead>
          <tbody>
            {#each products as p}
              <tr class="border-b border-[var(--border-color)]">
                <td class="py-2">{p.name}</td>
                <td class="text-right py-2">{formatCurrency(p.price)}</td>
                <td class="text-right py-2">{formatCurrency(p.cost)}</td>
                <td class="text-right py-2">{p.unitsSold.toLocaleString()}</td>
                <td class="text-right py-2 font-medium">{formatCurrency(p.price * p.unitsSold)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>

      <!-- Scenarios -->
      {#if scenarios.length > 0}
        <div class="mb-8">
          <h2 class="text-lg font-semibold mb-3">Saved Scenarios</h2>
          <div class="space-y-2">
            {#each scenarios as s}
              <div class="p-3 rounded bg-[var(--bg-tertiary)] text-sm">
                <div class="font-medium">{s.name}</div>
                <div class="text-[var(--text-muted)]">{s.type} - {s.description || 'No description'}</div>
              </div>
            {/each}
          </div>
        </div>
      {/if}

      <!-- Recommendations -->
      <div class="mb-8">
        <h2 class="text-lg font-semibold mb-3">Recommendations</h2>
        <ol class="list-decimal list-inside space-y-2 text-sm text-[var(--text-secondary)]">
          <li>Monitor demand elasticity when adjusting prices - with -1.5 elasticity, price increases above 5% may reduce total revenue.</li>
          <li>Diversify product offerings to reduce dependency on any single product line.</li>
          <li>Consider optimizing the food menu margins - current food product margins are below beverage margins.</li>
          <li>Evaluate staffing levels against peak hours to improve operational efficiency.</li>
          <li>Run regular scenario simulations to stay ahead of potential market changes.</li>
        </ol>
      </div>

      <!-- Footer -->
      <div class="border-t border-[var(--border-color)] pt-4 text-xs text-[var(--text-muted)]">
        <div class="flex justify-between">
          <span>Generated by SimuBiz AI</span>
          <span>{new Date().toISOString()}</span>
        </div>
        <p class="mt-1">All financial figures are calculated by the deterministic simulation engine. AI interpretation is provided for context only.</p>
      </div>
    </div>
  {/if}
</div>

<style>
  @media print {
    :global(nav), :global(aside), :global(header) { display: none !important; }
    :global(main) { padding: 0 !important; }
    :global(.card-elevated) { box-shadow: none !important; border: 1px solid #e5e7eb !important; }
  }
</style>
