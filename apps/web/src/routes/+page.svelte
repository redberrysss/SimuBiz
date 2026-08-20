<script lang="ts">
  import { goto } from '$app/navigation';
  import Chart from '$lib/components/Chart.svelte';
  import { onMount } from 'svelte';

  let demoInput = $state('');
  let demoAnimating = $state(false);
  let demoStep = $state(-1);
  let showResults = $state(false);

  const demoSteps = [
    { label: 'ANALYZING BUSINESS MODEL', items: ['Revenue: RM48,000', 'Expenses: RM24,000', 'Products: 6', 'Customers: 3,840'] },
    { label: 'Running scenario', items: ['Price +10%', 'Demand elasticity: -1.5x'] },
    { label: 'Calculating projected impact', items: ['Revenue projection', 'Profit projection', 'Risk analysis'] }
  ];

  const demoResults = [
    { metric: 'Revenue', current: 'RM48,000', projected: 'RM44,880', change: '-6.5%', direction: 'negative' },
    { metric: 'Profit', current: 'RM12,000', projected: 'RM9,480', change: '-21.0%', direction: 'negative' },
    { metric: 'Margin', current: '25.0%', projected: '21.1%', change: '-3.9pp', direction: 'negative' },
    { metric: 'Customers', current: '3,840', projected: '3,264', change: '-15.0%', direction: 'negative' }
  ];

  let chartOption = $state<any>(null);

  function startDemo() {
    demoAnimating = true;
    demoStep = 0;
    showResults = false;
    const interval = setInterval(() => {
      demoStep++;
      if (demoStep >= demoSteps.length) {
        clearInterval(interval);
        setTimeout(() => {
          showResults = true;
          chartOption = {
            tooltip: { trigger: 'axis' },
            legend: { data: ['Current', 'Projected'] },
            grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
            xAxis: { type: 'category', data: ['Revenue', 'COGS', 'Gross Profit', 'Op. Expenses', 'Net Profit'] },
            yAxis: { type: 'value' },
            series: [
              { name: 'Current', type: 'bar', data: [48000, 21600, 26400, 14400, 12000], itemStyle: { color: '#94a3b8' } },
              { name: 'Projected', type: 'bar', data: [44880, 20520, 24360, 14880, 9480], itemStyle: { color: '#16a34a' } }
            ]
          };
        }, 500);
      }
    }, 1000);
  }

  onMount(() => {
    if (typeof window !== 'undefined') {
      import('echarts').then((echarts) => {
        (window as any).echarts = echarts;
      });
    }
  });
</script>

<svelte:head>
  <title>SimuBiz AI - Know What Happens Before You Make the Decision</title>
  <meta name="description" content="AI-powered business simulation platform for SMEs. Simulate pricing, hiring, expansion, costs and market changes before they happen." />
</svelte:head>

<div class="min-h-screen">
  <!-- Navigation -->
  <nav class="fixed top-0 left-0 right-0 z-50 bg-[var(--bg-primary)]/80 backdrop-blur-md border-b border-[var(--border-color)]">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between">
      <div class="flex items-center gap-2">
        <div class="w-8 h-8 bg-[var(--accent)] rounded-lg flex items-center justify-center">
          <span class="text-white font-bold text-sm">S</span>
        </div>
        <span class="text-lg font-semibold">SimuBiz AI</span>
      </div>
      <div class="flex items-center gap-4">
        <a href="/demo" class="btn-ghost text-sm">Try Demo</a>
        <a href="/login" class="btn-ghost text-sm">Login</a>
        <a href="/register" class="btn-primary text-sm">Get Started</a>
      </div>
    </div>
  </nav>

  <!-- Hero Section -->
  <section class="pt-32 pb-20 px-4 sm:px-6 lg:px-8">
    <div class="max-w-4xl mx-auto text-center">
      <div class="inline-flex items-center gap-2 bg-[var(--bg-tertiary)] border border-[var(--border-color)] rounded-full px-4 py-1.5 mb-8">
        <span class="w-2 h-2 bg-[var(--accent)] rounded-full animate-pulse"></span>
        <span class="text-sm text-[var(--text-secondary)]">Business Simulation Engine</span>
      </div>

      <h1 class="text-4xl sm:text-5xl lg:text-6xl font-bold tracking-tight mb-6">
        Know what happens<br />before you make the decision.
      </h1>

      <p class="text-lg sm:text-xl text-[var(--text-secondary)] max-w-2xl mx-auto mb-10">
        Simulate pricing, hiring, expansion, costs and market changes before they happen.
        Powered by deterministic financial modeling, not AI guesswork.
      </p>

      <div class="flex flex-col sm:flex-row items-center justify-center gap-4 mb-16">
        <a href="/register" class="btn-primary text-base px-8 py-3">Start Simulating</a>
        <a href="/demo" class="btn-secondary text-base px-8 py-3">Try Demo</a>
      </div>

      <!-- Interactive Demo -->
      <div class="max-w-3xl mx-auto">
        <div class="card-elevated p-6 sm:p-8">
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-8">
            <div class="text-center p-4 rounded-lg bg-[var(--bg-tertiary)]">
              <div class="text-xs uppercase tracking-wider text-[var(--text-muted)] mb-2">Current Business</div>
              <div class="text-lg font-semibold">Revenue: RM48,000</div>
              <div class="text-sm text-[var(--text-secondary)]">Profit: RM12,000</div>
            </div>
            <div class="flex items-center justify-center">
              <div class="text-center">
                <div class="text-sm text-[var(--text-muted)] mb-2">What if...</div>
                <div class="font-mono text-[var(--accent)] font-medium">"Increase price by 10%"</div>
              </div>
            </div>
            <div class="text-center p-4 rounded-lg bg-[var(--bg-tertiary)]">
              <div class="text-xs uppercase tracking-wider text-[var(--text-muted)] mb-2">Projected Result</div>
              <div class="text-lg font-semibold text-yellow-600">Revenue: RM44,880</div>
              <div class="text-sm text-yellow-600">Profit: RM9,480</div>
            </div>
          </div>

          {#if !demoAnimating}
            <button class="w-full btn-secondary py-3" onclick={startDemo}>
              Run Simulation Demo
            </button>
          {:else}
            <div class="space-y-3">
              {#each demoSteps as step, i}
                {#if i <= demoStep}
                  <div class="flex items-center gap-3 p-3 rounded-lg bg-[var(--bg-tertiary)]">
                    {#if i < demoStep}
                      <span class="text-green-500">✓</span>
                    {:else}
                      <span class="text-[var(--accent)] animate-pulse">◉</span>
                    {/if}
                    <div class="flex-1">
                      <span class="text-sm font-medium">{step.label}</span>
                      {#if i < demoStep}
                        <div class="text-xs text-[var(--text-muted)] mt-1">
                          {step.items.join(' • ')}
                        </div>
                      {/if}
                    </div>
                  </div>
                {/if}
              {/each}
            </div>

            {#if showResults}
              <div class="mt-6 space-y-4">
                <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
                  {#each demoResults as r}
                    <div class="p-3 rounded-lg bg-[var(--bg-tertiary)]">
                      <div class="text-xs text-[var(--text-muted)]">{r.metric}</div>
                      <div class="text-sm font-medium">{r.current} → {r.projected}</div>
                      <div class="badge-{r.direction === 'positive' ? 'positive' : 'negative'} text-xs mt-1">
                        {r.change}
                      </div>
                    </div>
                  {/each}
                </div>
                <div class="p-4 rounded-lg bg-[var(--bg-tertiary)]">
                  <div class="text-xs text-[var(--text-muted)] mb-2 font-medium">KEY INSIGHT</div>
                  <div class="text-sm">
                    With a demand elasticity of -1.5, a 10% price increase causes a 15% demand drop.
                    The volume loss outweighs the price gain, resulting in lower revenue.
                    This is why simulation matters before making pricing decisions.
                  </div>
                </div>
                <div class="text-center">
                  <a href="/register" class="btn-primary px-8 py-2">Try With Your Business</a>
                </div>
              </div>
            {/if}
          {/if}
        </div>
      </div>
    </div>
  </section>

  <!-- Architecture Section -->
  <section class="py-20 px-4 sm:px-6 lg:px-8 bg-[var(--bg-secondary)]">
    <div class="max-w-6xl mx-auto">
      <div class="text-center mb-16">
        <h2 class="text-3xl font-bold mb-4">Deterministic Simulation, Not AI Guesswork</h2>
        <p class="text-[var(--text-secondary)] max-w-2xl mx-auto">
          Your financial projections are calculated by our simulation engine.
          AI explains the results. It never invents them.
        </p>
      </div>

      <!-- Architecture diagram -->
      <div class="card-elevated p-6 sm:p-8 mb-12">
        <h3 class="font-semibold mb-6 text-center">How It Works</h3>
        <div class="flex flex-col sm:flex-row items-center justify-center gap-4 sm:gap-2">
          <div class="text-center px-4 py-3 rounded-lg bg-[var(--bg-tertiary)] min-w-[120px]">
            <div class="text-xs text-[var(--text-muted)] mb-1">INPUT</div>
            <div class="text-sm font-medium">Business Data</div>
          </div>
          <div class="text-[var(--text-muted)] text-lg hidden sm:block">→</div>
          <div class="text-[var(--text-muted)] text-lg sm:hidden">↓</div>
          <div class="text-center px-4 py-3 rounded-lg bg-[var(--bg-tertiary)] min-w-[120px]">
            <div class="text-xs text-[var(--text-muted)] mb-1">MODEL</div>
            <div class="text-sm font-medium">Financial Engine</div>
          </div>
          <div class="text-[var(--text-muted)] text-lg hidden sm:block">→</div>
          <div class="text-[var(--text-muted)] text-lg sm:hidden">↓</div>
          <div class="text-center px-4 py-3 rounded-lg bg-[var(--bg-tertiary)] min-w-[120px]">
            <div class="text-xs text-[var(--text-muted)] mb-1">SCENARIO</div>
            <div class="text-sm font-medium">Parameters</div>
          </div>
          <div class="text-[var(--text-muted)] text-lg hidden sm:block">→</div>
          <div class="text-[var(--text-muted)] text-lg sm:hidden">↓</div>
          <div class="text-center px-4 py-3 rounded-lg bg-[var(--accent)]/10 border border-[var(--accent)]/20 min-w-[120px]">
            <div class="text-xs text-[var(--accent)] mb-1">CALCULATE</div>
            <div class="text-sm font-medium">Simulation</div>
          </div>
          <div class="text-[var(--text-muted)] text-lg hidden sm:block">→</div>
          <div class="text-[var(--text-muted)] text-lg sm:hidden">↓</div>
          <div class="text-center px-4 py-3 rounded-lg bg-[var(--bg-tertiary)] min-w-[120px]">
            <div class="text-xs text-[var(--text-muted)] mb-1">OUTPUT</div>
            <div class="text-sm font-medium">Results</div>
          </div>
          <div class="text-[var(--text-muted)] text-lg hidden sm:block">→</div>
          <div class="text-[var(--text-muted)] text-lg sm:hidden">↓</div>
          <div class="text-center px-4 py-3 rounded-lg bg-purple-500/10 border border-purple-500/20 min-w-[120px]">
            <div class="text-xs text-purple-500 mb-1">EXPLAIN</div>
            <div class="text-sm font-medium">AI Analyst</div>
          </div>
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div class="card p-6">
          <div class="w-10 h-10 bg-[var(--accent)]/10 rounded-lg flex items-center justify-center mb-4">
            <span class="text-[var(--accent)] text-xl">📊</span>
          </div>
          <h3 class="font-semibold mb-2">Financial Engine</h3>
          <p class="text-sm text-[var(--text-secondary)]">
            Revenue, COGS, margins, break-even, cash flow. All calculated from your real business data with deterministic formulas.
          </p>
        </div>

        <div class="card p-6">
          <div class="w-10 h-10 bg-blue-500/10 rounded-lg flex items-center justify-center mb-4">
            <span class="text-blue-500 text-xl">🎯</span>
          </div>
          <h3 class="font-semibold mb-2">Scenario Modeling</h3>
          <p class="text-sm text-[var(--text-secondary)]">
            Price changes, hiring, expansion, cost increases. See the projected impact before you commit to any decision.
          </p>
        </div>

        <div class="card p-6">
          <div class="w-10 h-10 bg-purple-500/10 rounded-lg flex items-center justify-center mb-4">
            <span class="text-purple-500 text-xl">🤖</span>
          </div>
          <h3 class="font-semibold mb-2">AI Business Advisor</h3>
          <p class="text-sm text-[var(--text-secondary)]">
            Ask why. Get insights. Understand risks. The AI explains calculated results, never guesses your numbers.
          </p>
        </div>
      </div>
    </div>
  </section>

  <!-- Tech Stack -->
  <section class="py-20 px-4 sm:px-6 lg:px-8">
    <div class="max-w-6xl mx-auto">
      <h2 class="text-3xl font-bold text-center mb-4">Built With Modern Technology</h2>
      <p class="text-center text-[var(--text-secondary)] max-w-2xl mx-auto mb-12">
        A production-grade SaaS stack designed for reliability and performance.
      </p>
      <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
        {#each [
          { name: 'SvelteKit', desc: 'Frontend' },
          { name: 'Go', desc: 'Backend API' },
          { name: 'PostgreSQL', desc: 'Database' },
          { name: 'ECharts', desc: 'Visualization' }
        ] as tech}
          <div class="card p-4 text-center">
            <div class="font-semibold">{tech.name}</div>
            <div class="text-xs text-[var(--text-muted)]">{tech.desc}</div>
          </div>
        {/each}
      </div>
    </div>
  </section>

  <!-- CTA -->
  <section class="py-20 px-4 sm:px-6 lg:px-8 bg-[var(--bg-secondary)]">
    <div class="max-w-2xl mx-auto text-center">
      <h2 class="text-3xl font-bold mb-4">Start Making Smarter Decisions</h2>
      <p class="text-[var(--text-secondary)] mb-8">
        Try it with our demo business or create your own. See the impact of your decisions before you make them.
      </p>
      <div class="flex flex-col sm:flex-row items-center justify-center gap-4">
        <a href="/demo" class="btn-secondary text-base px-8 py-3">Try Demo</a>
        <a href="/register" class="btn-primary text-base px-8 py-3">Start Free</a>
      </div>
    </div>
  </section>

  <!-- Footer -->
  <footer class="py-8 px-4 sm:px-6 lg:px-8 border-t border-[var(--border-color)]">
    <div class="max-w-6xl mx-auto flex flex-col sm:flex-row items-center justify-between gap-4">
      <div class="flex items-center gap-2">
        <div class="w-6 h-6 bg-[var(--accent)] rounded-md flex items-center justify-center">
          <span class="text-white font-bold text-xs">S</span>
        </div>
        <span class="text-sm font-medium">SimuBiz AI</span>
      </div>
      <p class="text-sm text-[var(--text-muted)]">
        Built with SvelteKit, Go, PostgreSQL, and deterministic financial modeling.
      </p>
    </div>
  </footer>
</div>
