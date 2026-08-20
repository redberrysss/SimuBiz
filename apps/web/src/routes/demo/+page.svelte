<script lang="ts">
  import { API_BASE } from '$lib/config';
  import { goto } from '$app/navigation';
  import { onMount } from 'svelte';

  let business = $state<any>(null);
  let products = $state<any[]>([]);
  let expenses = $state<any[]>([]);
  let employees = $state<any[]>([]);
  let loading = $state(true);

  const businessId = 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11';

  onMount(async () => {
    try {
      const res = await fetch(`${API_BASE}/api/demo/business`);
      if (res.ok) {
        business = await res.json();
      }
    } catch (e) {
      console.error('Failed to load demo');
    } finally {
      loading = false;
    }
  });

  function formatCurrency(amount: number): string {
    return new Intl.NumberFormat('en-MY', {
      style: 'currency', currency: 'MYR', minimumFractionDigits: 0
    }).format(amount);
  }
</script>

<svelte:head>
  <title>Demo - Kopi Kita | SimuBiz AI</title>
</svelte:head>

<div class="min-h-screen">
  <nav class="h-16 border-b border-[var(--border-color)] flex items-center justify-between px-4 lg:px-6">
    <a href="/" class="flex items-center gap-2">
      <div class="w-8 h-8 bg-[var(--accent)] rounded-lg flex items-center justify-center">
        <span class="text-white font-bold text-sm">S</span>
      </div>
      <span class="text-lg font-semibold">SimuBiz AI</span>
    </a>
    <div class="flex items-center gap-4">
      <span class="text-sm text-[var(--text-muted)]">Demo Mode</span>
      <button class="btn-primary text-sm" onclick={() => goto('/register')}>Sign Up Free</button>
    </div>
  </nav>

  <main class="max-w-6xl mx-auto px-4 py-8">
    <div class="mb-8">
      <div class="inline-flex items-center gap-2 bg-[var(--bg-tertiary)] rounded-full px-3 py-1 mb-4">
        <span class="w-2 h-2 bg-green-500 rounded-full"></span>
        <span class="text-xs">Demo Business</span>
      </div>
      <h1 class="text-3xl font-bold">Kopi Kita</h1>
      <p class="text-[var(--text-secondary)]">Coffee Shop • Malaysia • MYR</p>
    </div>

    {#if loading}
      <div class="card-elevated p-8 text-center">
        <div class="animate-pulse text-[var(--text-muted)]">Loading demo data...</div>
      </div>
    {:else if business}
      <!-- Key Metrics -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
        <div class="card-elevated p-4">
          <div class="text-sm text-[var(--text-muted)] mb-1">Monthly Revenue</div>
          <div class="text-2xl font-bold">{formatCurrency(business.monthlyRevenue || 48000)}</div>
        </div>
        <div class="card-elevated p-4">
          <div class="text-sm text-[var(--text-muted)] mb-1">Avg Order Value</div>
          <div class="text-2xl font-bold">{formatCurrency(business.avgOrderValue || 12.5)}</div>
        </div>
        <div class="card-elevated p-4">
          <div class="text-sm text-[var(--text-muted)] mb-1">Monthly Customers</div>
          <div class="text-2xl font-bold">{(business.monthlyCustomers || 3840).toLocaleString()}</div>
        </div>
        <div class="card-elevated p-4">
          <div class="text-sm text-[var(--text-muted)] mb-1">Net Profit</div>
          <div class="text-2xl font-bold text-green-600">RM12,000</div>
        </div>
      </div>

      <!-- What If Section -->
      <div class="card-elevated p-6 mb-8">
        <h2 class="text-xl font-semibold mb-4">Try "What If?" Scenarios</h2>
        <p class="text-[var(--text-secondary)] mb-6">
          See how different decisions would impact this coffee shop's finances.
        </p>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
          <a href="/app/simulator?type=PRICE_CHANGE" class="p-4 rounded-lg border border-[var(--border-color)] hover:border-[var(--accent)] transition-colors">
            <div class="font-medium">Increase Prices 10%</div>
            <div class="text-sm text-[var(--text-muted)] mt-1">What happens to demand?</div>
          </a>
          <a href="/app/simulator?type=SALES_CHANGE" class="p-4 rounded-lg border border-[var(--border-color)] hover:border-[var(--accent)] transition-colors">
            <div class="font-medium">Sales Drop 20%</div>
            <div class="text-sm text-[var(--text-muted)] mt-1">Can we survive a downturn?</div>
          </a>
          <a href="/app/simulator?type=EMPLOYEE_CHANGE" class="p-4 rounded-lg border border-[var(--border-color)] hover:border-[var(--accent)] transition-colors">
            <div class="font-medium">Hire 2 Baristas</div>
            <div class="text-sm text-[var(--text-muted)] mt-1">Cost impact of expansion</div>
          </a>
          <a href="/app/simulator?type=RENT_CHANGE" class="p-4 rounded-lg border border-[var(--border-color)] hover:border-[var(--accent)] transition-colors">
            <div class="font-medium">Rent +RM2,000</div>
            <div class="text-sm text-[var(--text-muted)] mt-1">Impact of rent increase</div>
          </a>
          <a href="/app/simulator?type=SUPPLIER_COST_CHANGE" class="p-4 rounded-lg border border-[var(--border-color)] hover:border-[var(--accent)] transition-colors">
            <div class="font-medium">Supplier Costs +15%</div>
            <div class="text-sm text-[var(--text-muted)] mt-1">Coffee bean price hike</div>
          </a>
          <a href="/app/simulator" class="p-4 rounded-lg border border-[var(--border-color)] border-dashed hover:border-[var(--accent)] transition-colors">
            <div class="font-medium text-[var(--accent)]">Custom Scenario</div>
            <div class="text-sm text-[var(--text-muted)] mt-1">Create your own</div>
          </a>
        </div>
      </div>

      <!-- Products Preview -->
      <div class="card-elevated p-6 mb-8">
        <h2 class="text-lg font-semibold mb-4">Products</h2>
        <div class="grid grid-cols-2 lg:grid-cols-3 gap-3">
          <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
            <div class="font-medium">Kopi O</div>
            <div class="text-sm text-[var(--text-secondary)]">RM5.50 • 1,800/month</div>
          </div>
          <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
            <div class="font-medium">Teh Tarik</div>
            <div class="text-sm text-[var(--text-secondary)]">RM6.00 • 1,500/month</div>
          </div>
          <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
            <div class="font-medium">Iced Latte</div>
            <div class="text-sm text-[var(--text-secondary)]">RM12.00 • 800/month</div>
          </div>
          <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
            <div class="font-medium">Nasi Lemak</div>
            <div class="text-sm text-[var(--text-secondary)]">RM8.00 • 600/month</div>
          </div>
          <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
            <div class="font-medium">Roti Bakar</div>
            <div class="text-sm text-[var(--text-secondary)]">RM4.50 • 1,200/month</div>
          </div>
          <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
            <div class="font-medium">Mee Goreng</div>
            <div class="text-sm text-[var(--text-secondary)]">RM9.00 • 400/month</div>
          </div>
        </div>
      </div>

      <!-- CTA -->
      <div class="text-center py-8">
        <h2 class="text-2xl font-bold mb-4">Ready to simulate your own business?</h2>
        <p class="text-[var(--text-secondary)] mb-6">Create a free account and start making smarter decisions.</p>
        <button class="btn-primary text-base px-8 py-3" onclick={() => goto('/register')}>
          Get Started Free
        </button>
      </div>
    {/if}
  </main>
</div>
