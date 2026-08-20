<script lang="ts">
  import { API_BASE } from '$lib/config';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';

  let business = $state<any>(null);
  let loading = $state(true);

  onMount(async () => {
    const token = localStorage.getItem('token');
    if (!token) {
      goto('/login');
      return;
    }

    try {
      const res = await fetch(`${API_BASE}/api/demo/business`);
      if (res.ok) business = await res.json();
    } catch (e) {
      console.error('Failed to load');
    } finally {
      loading = false;
    }
  });

  const plans = [
    { name: 'FREE', price: '0', features: ['1 business', '10 simulations/month', 'Basic reports'] },
    { name: 'PRO', price: '49', features: ['Unlimited businesses', 'Unlimited simulations', 'AI Advisor', 'Forecasting', 'Scenario comparison'] },
    { name: 'BUSINESS', price: '149', features: ['Everything in Pro', 'Team collaboration', 'Monte Carlo', 'Advanced reports', 'Priority support'] }
  ];
</script>

<svelte:head>
  <title>Settings - SimuBiz AI</title>
</svelte:head>

<div class="space-y-6 max-w-4xl">
  <h1 class="text-2xl font-bold">Settings</h1>

  <!-- Profile -->
  <div class="card-elevated p-6">
    <h2 class="text-lg font-semibold mb-4">Profile</h2>
    <div class="space-y-4">
      <div>
        <label class="block text-sm font-medium mb-1">Name</label>
        <input class="input" value="Demo User" />
      </div>
      <div>
        <label class="block text-sm font-medium mb-1">Email</label>
        <input class="input" value="demo@simubiz.ai" />
      </div>
      <button class="btn-primary">Save Changes</button>
    </div>
  </div>

  <!-- Subscription -->
  <div class="card-elevated p-6">
    <h2 class="text-lg font-semibold mb-4">Subscription</h2>
    <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
      {#each plans as plan}
        <div class="p-4 rounded-lg border border-[var(--border-color)] {plan.name === 'FREE' ? 'border-[var(--accent)]' : ''}">
          <div class="font-semibold">{plan.name}</div>
          <div class="text-2xl font-bold mt-1">${plan.price}<span class="text-sm font-normal text-[var(--text-muted)]">/mo</span></div>
          <ul class="mt-3 space-y-1">
            {#each plan.features as feature}
              <li class="text-sm text-[var(--text-secondary)] flex items-center gap-2">
                <span class="text-[var(--accent)]">✓</span> {feature}
              </li>
            {/each}
          </ul>
          {#if plan.name === 'FREE'}
            <div class="mt-3 text-sm text-[var(--accent)] font-medium">Current Plan</div>
          {:else}
            <button class="w-full mt-3 btn-secondary text-sm">Upgrade</button>
          {/if}
        </div>
      {/each}
    </div>
  </div>

  <!-- About -->
  <div class="card-elevated p-6">
    <h2 class="text-lg font-semibold mb-4">About SimuBiz AI</h2>
    <div class="space-y-2 text-sm text-[var(--text-secondary)]">
      <p>Version: 0.1.0</p>
      <p>Built with SvelteKit, Go, PostgreSQL</p>
      <p>Simulation engine: Deterministic financial modeling</p>
      <p>AI: OpenAI GPT-4o (server-side only)</p>
    </div>
  </div>
</div>
