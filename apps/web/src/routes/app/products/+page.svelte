<script lang="ts">
  import { API_BASE } from '$lib/config';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';

  let products = $state<any[]>([]);
  let loading = $state(true);
  let showAdd = $state(false);
  let newProduct = $state({ name: '', price: 0, cost: 0, unitsSold: 0, category: '' });

  const businessId = 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11';

  onMount(async () => {
    const token = localStorage.getItem('token');
    if (!token) { goto('/login'); return; }
    try {
      const res = await fetch(`${API_BASE}/api/businesses/${businessId}/products`, {
        headers: { 'Authorization': `Bearer ${token}` }
      });
      if (res.ok) products = await res.json();
    } catch (e) {} finally { loading = false; }
  });

  async function addProduct() {
    const token = localStorage.getItem('token');
    const res = await fetch(`${API_BASE}/api/businesses/${businessId}/products`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
      body: JSON.stringify(newProduct)
    });
    if (res.ok) {
      const p = await res.json();
      products = [...products, p];
      showAdd = false;
      newProduct = { name: '', price: 0, cost: 0, unitsSold: 0, category: '' };
    }
  }

  async function deleteProduct(id: string) {
    const token = localStorage.getItem('token');
    await fetch(`${API_BASE}/api/businesses/${businessId}/products/${id}`, {
      method: 'DELETE',
      headers: { 'Authorization': `Bearer ${token}` }
    });
    products = products.filter(p => p.id !== id);
  }

  function formatCurrency(v: number) {
    return new Intl.NumberFormat('en-MY', { style: 'currency', currency: 'MYR', minimumFractionDigits: 0 }).format(v);
  }

  const totalRevenue = $derived(products.reduce((s, p) => s + p.price * p.unitsSold, 0));
  const totalCOGS = $derived(products.reduce((s, p) => s + p.cost * p.unitsSold, 0));
</script>

<svelte:head><title>Products - SimuBiz AI</title></svelte:head>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-bold">Products</h1>
      <p class="text-sm text-[var(--text-secondary)]">{products.length} products • Revenue: {formatCurrency(totalRevenue)}</p>
    </div>
    <button class="btn-primary" onclick={() => showAdd = !showAdd}>{showAdd ? 'Cancel' : '+ Add Product'}</button>
  </div>

  {#if showAdd}
    <form class="card-elevated p-4" onsubmit={(e) => { e.preventDefault(); addProduct(); }}>
      <div class="grid grid-cols-2 lg:grid-cols-5 gap-3">
        <input bind:value={newProduct.name} class="input" placeholder="Name" required />
        <input bind:value={newProduct.price} type="number" class="input" placeholder="Price" step="0.01" required />
        <input bind:value={newProduct.cost} type="number" class="input" placeholder="Cost" step="0.01" required />
        <input bind:value={newProduct.unitsSold} type="number" class="input" placeholder="Units/month" required />
        <button type="submit" class="btn-primary">Add</button>
      </div>
    </form>
  {/if}

  {#if loading}
    <div class="card-elevated p-8 text-center animate-pulse text-[var(--text-muted)]">Loading...</div>
  {:else}
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {#each products as product}
        <div class="card-elevated p-4">
          <div class="flex items-start justify-between mb-3">
            <div>
              <div class="font-semibold">{product.name}</div>
              <div class="text-xs text-[var(--text-muted)]">{product.category}</div>
            </div>
            <button class="text-red-500 text-sm hover:underline" onclick={() => deleteProduct(product.id)}>Delete</button>
          </div>
          <div class="grid grid-cols-2 gap-3 text-sm">
            <div>
              <div class="text-[var(--text-muted)]">Price</div>
              <div class="font-medium">{formatCurrency(product.price)}</div>
            </div>
            <div>
              <div class="text-[var(--text-muted)]">Cost</div>
              <div class="font-medium">{formatCurrency(product.cost)}</div>
            </div>
            <div>
              <div class="text-[var(--text-muted)]">Units/Month</div>
              <div class="font-medium">{product.unitsSold.toLocaleString()}</div>
            </div>
            <div>
              <div class="text-[var(--text-muted)]">Margin</div>
              <div class="font-medium text-green-600">{product.price > 0 ? (((product.price - product.cost) / product.price) * 100).toFixed(0) : 0}%</div>
            </div>
          </div>
          <div class="mt-3 pt-3 border-t border-[var(--border-color)] text-sm">
            <span class="text-[var(--text-muted)]">Revenue: </span>
            <span class="font-medium">{formatCurrency(product.price * product.unitsSold)}</span>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>
