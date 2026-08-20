<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/stores';
  import { browser } from '$app/environment';
  import { onMount } from 'svelte';

  let { children } = $props();
  let sidebarOpen = $state(false);
  let user = $state<any>(null);
  let darkMode = $state(false);

  const navItems = [
    { href: '/app', label: 'Overview', icon: '📊' },
    { href: '/app/simulator', label: 'Simulator', icon: '🎯' },
    { href: '/app/compare', label: 'Compare', icon: '⚖️' },
    { href: '/app/financials', label: 'Financials', icon: '💰' },
    { href: '/app/products', label: 'Products', icon: '📦' },
    { href: '/app/customers', label: 'Customers', icon: '👥' },
    { href: '/app/forecast', label: 'Forecast', icon: '📈' },
    { href: '/app/locations', label: 'Locations', icon: '📍' },
    { href: '/app/reports', label: 'Reports', icon: '📄' },
    { href: '/app/advisor', label: 'AI Advisor', icon: '🤖' },
    { href: '/app/settings', label: 'Settings', icon: '⚙️' }
  ];

  onMount(() => {
    const token = localStorage.getItem('token');
    const userData = localStorage.getItem('user');
    if (!token) {
      goto('/login');
      return;
    }
    user = userData ? JSON.parse(userData) : null;

    if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
      darkMode = true;
      document.documentElement.classList.add('dark');
    }
  });

  function toggleDark() {
    darkMode = !darkMode;
    document.documentElement.classList.toggle('dark');
  }

  function logout() {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    goto('/');
  }
</script>

<div class="min-h-screen flex">
  <!-- Sidebar -->
  <aside class="fixed inset-y-0 left-0 z-40 w-64 bg-[var(--bg-secondary)] border-r border-[var(--border-color)] transform transition-transform duration-200 {sidebarOpen ? 'translate-x-0' : '-translate-x-full'} lg:translate-x-0">
    <div class="h-16 flex items-center gap-2 px-4 border-b border-[var(--border-color)]">
      <div class="w-8 h-8 bg-[var(--accent)] rounded-lg flex items-center justify-center">
        <span class="text-white font-bold text-sm">S</span>
      </div>
      <span class="text-lg font-semibold">SimuBiz AI</span>
    </div>

    <nav class="p-4 space-y-1">
      {#each navItems as item}
        <a
          href={item.href}
          class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-colors {$page.url.pathname === item.href ? 'bg-[var(--accent)]/10 text-[var(--accent)]' : 'text-[var(--text-secondary)] hover:bg-[var(--bg-tertiary)]'}"
          onclick={() => sidebarOpen = false}
        >
          <span>{item.icon}</span>
          <span>{item.label}</span>
        </a>
      {/each}
    </nav>

    <div class="absolute bottom-0 left-0 right-0 p-4 border-t border-[var(--border-color)]">
      <button class="w-full flex items-center gap-3 px-3 py-2 rounded-lg text-sm text-[var(--text-secondary)] hover:bg-[var(--bg-tertiary)]" onclick={logout}>
        <span>🚪</span>
        <span>Logout</span>
      </button>
    </div>
  </aside>

  <!-- Mobile overlay -->
  {#if sidebarOpen}
    <div class="fixed inset-0 bg-black/50 z-30 lg:hidden" onclick={() => sidebarOpen = false}></div>
  {/if}

  <!-- Main content -->
  <div class="flex-1 lg:ml-64">
    <!-- Top bar -->
    <header class="h-16 border-b border-[var(--border-color)] flex items-center justify-between px-4 lg:px-6">
      <button class="lg:hidden p-2 rounded-lg hover:bg-[var(--bg-tertiary)]" onclick={() => sidebarOpen = true}>
        <span class="text-xl">☰</span>
      </button>

      <div class="flex items-center gap-4">
        <div class="hidden sm:block">
          <select class="input text-sm py-1.5">
            <option>Kopi Kita</option>
          </select>
        </div>
      </div>

      <div class="flex items-center gap-4">
        <button class="p-2 rounded-lg hover:bg-[var(--bg-tertiary)]" onclick={toggleDark}>
          {darkMode ? '☀️' : '🌙'}
        </button>
        <div class="w-8 h-8 bg-[var(--bg-tertiary)] rounded-full flex items-center justify-center">
          <span class="text-sm font-medium">{user?.name?.charAt(0) || 'U'}</span>
        </div>
      </div>
    </header>

    <!-- Page content -->
    <main class="p-4 lg:p-6">
      {@render children()}
    </main>
  </div>
</div>
