<script lang="ts">
  import { API_BASE } from '$lib/config';
  import { goto } from '$app/navigation';
  import { browser } from '$app/environment';

  let email = $state('');
  let password = $state('');
  let loading = $state(false);
  let error = $state('');

  async function handleLogin() {
    loading = true;
    error = '';

    try {
      const res = await fetch(`${API_BASE}/api/auth/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password })
      });

      const data = await res.json();

      if (!res.ok) {
        error = data.error || 'Login failed';
        return;
      }

      if (browser) {
        localStorage.setItem('token', data.token);
        localStorage.setItem('user', JSON.stringify(data.user));
      }

      goto('/app');
    } catch (e) {
      error = 'Connection failed. Please try again.';
    } finally {
      loading = false;
    }
  }
</script>

<svelte:head>
  <title>Login - SimuBiz AI</title>
</svelte:head>

<div class="min-h-screen flex items-center justify-center px-4">
  <div class="w-full max-w-md">
    <div class="text-center mb-8">
      <a href="/" class="inline-flex items-center gap-2 mb-6">
        <div class="w-10 h-10 bg-[var(--accent)] rounded-lg flex items-center justify-center">
          <span class="text-white font-bold">S</span>
        </div>
        <span class="text-xl font-semibold">SimuBiz AI</span>
      </a>
      <h1 class="text-2xl font-bold">Welcome back</h1>
      <p class="text-[var(--text-secondary)] mt-2">Sign in to your account</p>
    </div>

    <form class="card-elevated p-6 space-y-4" onsubmit={(e) => { e.preventDefault(); handleLogin(); }}>
      {#if error}
        <div class="bg-red-500/10 border border-red-500/20 text-red-600 dark:text-red-400 text-sm p-3 rounded-lg">
          {error}
        </div>
      {/if}

      <div>
        <label for="email" class="block text-sm font-medium mb-1">Email</label>
        <input
          id="email"
          type="email"
          bind:value={email}
          class="input"
          placeholder="you@example.com"
          required
        />
      </div>

      <div>
        <label for="password" class="block text-sm font-medium mb-1">Password</label>
        <input
          id="password"
          type="password"
          bind:value={password}
          class="input"
          placeholder="••••••••"
          required
        />
      </div>

      <button type="submit" class="w-full btn-primary py-2.5" disabled={loading}>
        {loading ? 'Signing in...' : 'Sign In'}
      </button>

      <p class="text-center text-sm text-[var(--text-secondary)]">
        Don't have an account?
        <a href="/register" class="text-[var(--accent)] hover:underline">Sign up</a>
      </p>
    </form>
  </div>
</div>
