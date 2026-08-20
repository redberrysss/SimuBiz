<script lang="ts">
  import { API_BASE } from '$lib/config';
  import { goto } from '$app/navigation';
  import { browser } from '$app/environment';

  let step = $state(1);
  let loading = $state(false);

  let business = $state({
    name: '',
    industry: '',
    country: 'Malaysia',
    currency: 'MYR'
  });

  let financials = $state({
    monthlyRevenue: 0,
    avgOrderValue: 0,
    monthlyCustomers: 0
  });

  let expenses = $state({
    fixedExpenses: 0,
    variableExpenses: 0
  });

  let employees = $state({
    count: 0,
    averageSalary: 0
  });

  const industries = [
    'Coffee Shop', 'Restaurant', 'Retail', 'E-commerce', 'Service Business',
    'Manufacturing', 'Technology', 'Healthcare', 'Education', 'Other'
  ];

  const countries = [
    'Malaysia', 'Singapore', 'Indonesia', 'Thailand', 'Philippines',
    'Vietnam', 'United States', 'United Kingdom', 'Other'
  ];

  const currencies = [
    'MYR', 'SGD', 'IDR', 'THB', 'PHP', 'VND', 'USD', 'GBP'
  ];

  async function handleFinish() {
    loading = true;

    try {
      const token = localStorage.getItem('token');
      const res = await fetch(`${API_BASE}/api/businesses`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`
        },
        body: JSON.stringify(business)
      });

      if (res.ok) {
        goto('/app');
      }
    } catch (e) {
      console.error('Failed to create business');
    } finally {
      loading = false;
    }
  }
</script>

<svelte:head>
  <title>Business Setup - SimuBiz AI</title>
</svelte:head>

<div class="min-h-screen flex items-center justify-center px-4 py-12">
  <div class="w-full max-w-lg">
    <div class="text-center mb-8">
      <a href="/" class="inline-flex items-center gap-2 mb-6">
        <div class="w-10 h-10 bg-[var(--accent)] rounded-lg flex items-center justify-center">
          <span class="text-white font-bold">S</span>
        </div>
        <span class="text-xl font-semibold">SimuBiz AI</span>
      </a>
      <h1 class="text-2xl font-bold">Set Up Your Business</h1>
      <p class="text-[var(--text-secondary)] mt-2">Step {step} of 4</p>
    </div>

    <!-- Progress -->
    <div class="flex gap-2 mb-8">
      {#each [1, 2, 3, 4] as s}
        <div class="flex-1 h-1 rounded-full {s <= step ? 'bg-[var(--accent)]' : 'bg-[var(--bg-tertiary)]'}"></div>
      {/each}
    </div>

    <div class="card-elevated p-6">
      {#if step === 1}
        <h2 class="text-lg font-semibold mb-4">Business Information</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">Business Name</label>
            <input bind:value={business.name} class="input" placeholder="e.g., Kopi Kita" required />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">Industry</label>
            <select bind:value={business.industry} class="input">
              <option value="">Select industry</option>
              {#each industries as ind}
                <option value={ind}>{ind}</option>
              {/each}
            </select>
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium mb-1">Country</label>
              <select bind:value={business.country} class="input">
                {#each countries as c}
                  <option value={c}>{c}</option>
                {/each}
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium mb-1">Currency</label>
              <select bind:value={business.currency} class="input">
                {#each currencies as c}
                  <option value={c}>{c}</option>
                {/each}
              </select>
            </div>
          </div>
        </div>

      {:else if step === 2}
        <h2 class="text-lg font-semibold mb-4">Revenue Information</h2>
        <p class="text-sm text-[var(--text-secondary)] mb-4">
          More accurate data produces better simulations.
        </p>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">Monthly Revenue</label>
            <input bind:value={financials.monthlyRevenue} type="number" class="input" placeholder="0" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">Average Order Value</label>
            <input bind:value={financials.avgOrderValue} type="number" class="input" placeholder="0" step="0.01" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">Monthly Customers</label>
            <input bind:value={financials.monthlyCustomers} type="number" class="input" placeholder="0" />
          </div>
        </div>

      {:else if step === 3}
        <h2 class="text-lg font-semibold mb-4">Expenses</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">Fixed Monthly Expenses</label>
            <input bind:value={expenses.fixedExpenses} type="number" class="input" placeholder="0" />
            <p class="text-xs text-[var(--text-muted)] mt-1">Rent, utilities, insurance, salaries</p>
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">Variable Monthly Expenses</label>
            <input bind:value={expenses.variableExpenses} type="number" class="input" placeholder="0" />
            <p class="text-xs text-[var(--text-muted)] mt-1">Supplies, marketing, commissions</p>
          </div>
        </div>

      {:else if step === 4}
        <h2 class="text-lg font-semibold mb-4">Team</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">Number of Employees</label>
            <input bind:value={employees.count} type="number" class="input" placeholder="0" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">Average Monthly Salary</label>
            <input bind:value={employees.averageSalary} type="number" class="input" placeholder="0" />
          </div>
        </div>
      {/if}

      <div class="flex gap-3 mt-6">
        {#if step > 1}
          <button class="btn-secondary flex-1" onclick={() => step--}>Back</button>
        {/if}
        {#if step < 4}
          <button class="btn-primary flex-1" onclick={() => step++}>Continue</button>
        {:else}
          <button class="btn-primary flex-1" onclick={handleFinish} disabled={loading}>
            {loading ? 'Creating...' : 'Complete Setup'}
          </button>
        {/if}
      </div>

      {#if step < 4}
        <button class="w-full mt-3 text-sm text-[var(--text-muted)] hover:text-[var(--text-secondary)]" onclick={() => goto('/app')}>
          Skip for now
        </button>
      {/if}
    </div>
  </div>
</div>
