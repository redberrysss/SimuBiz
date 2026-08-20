<script lang="ts">
  import { onMount } from 'svelte';
  import { browser } from '$app/environment';
  import { goto } from '$app/navigation';

  let products = $state<any[]>([]);
  let expenses = $state<any[]>([]);
  let employees = $state<any[]>([]);
  let loading = $state(true);

  let showAddProduct = $state(false);
  let showAddExpense = $state(false);
  let showAddEmployee = $state(false);

  let newProduct = $state({ name: '', price: 0, cost: 0, unitsSold: 0, category: '' });
  let newExpense = $state({ name: '', category: '', amount: 0, type: 'FIXED' });
  let newEmployee = $state({ role: '', salary: 0, count: 1 });

  const businessId = 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11';

  onMount(async () => {
    const token = localStorage.getItem('token');
    if (!token) {
      goto('/login');
      return;
    }

    try {
      const headers = { 'Authorization': `Bearer ${token}` };
      const [prodRes, expRes, empRes] = await Promise.all([
        fetch(`http://localhost:8080/api/businesses/${businessId}/products`, { headers }),
        fetch(`http://localhost:8080/api/businesses/${businessId}/expenses`, { headers }),
        fetch(`http://localhost:8080/api/businesses/${businessId}/employees`, { headers })
      ]);

      if (prodRes.ok) products = await prodRes.json();
      if (expRes.ok) expenses = await expRes.json();
      if (empRes.ok) employees = await empRes.json();
    } catch (e) {
      console.error('Failed to load data');
    } finally {
      loading = false;
    }
  });

  async function addProduct() {
    const token = localStorage.getItem('token');
    const res = await fetch(`http://localhost:8080/api/businesses/${businessId}/products`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
      body: JSON.stringify(newProduct)
    });
    if (res.ok) {
      const p = await res.json();
      products = [...products, p];
      showAddProduct = false;
      newProduct = { name: '', price: 0, cost: 0, unitsSold: 0, category: '' };
    }
  }

  async function addExpense() {
    const token = localStorage.getItem('token');
    const res = await fetch(`http://localhost:8080/api/businesses/${businessId}/expenses`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
      body: JSON.stringify(newExpense)
    });
    if (res.ok) {
      const e = await res.json();
      expenses = [...expenses, e];
      showAddExpense = false;
      newExpense = { name: '', category: '', amount: 0, type: 'FIXED' };
    }
  }

  async function addEmployee() {
    const token = localStorage.getItem('token');
    const res = await fetch(`http://localhost:8080/api/businesses/${businessId}/employees`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
      body: JSON.stringify(newEmployee)
    });
    if (res.ok) {
      const e = await res.json();
      employees = [...employees, e];
      showAddEmployee = false;
      newEmployee = { role: '', salary: 0, count: 1 };
    }
  }

  function formatCurrency(amount: number): string {
    return new Intl.NumberFormat('en-MY', {
      style: 'currency', currency: 'MYR', minimumFractionDigits: 0
    }).format(amount);
  }

  const totalRevenue = $derived(products.reduce((sum, p) => sum + (p.price * p.unitsSold), 0));
  const totalCOGS = $derived(products.reduce((sum, p) => sum + (p.cost * p.unitsSold), 0));
  const totalExpenses = $derived(expenses.reduce((sum, e) => sum + e.amount, 0));
  const employeeCosts = $derived(employees.reduce((sum, e) => sum + (e.salary * e.count), 0));
  const netProfit = $derived(totalRevenue - totalCOGS - totalExpenses - employeeCosts);
</script>

<svelte:head>
  <title>Financials - SimuBiz AI</title>
</svelte:head>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <h1 class="text-2xl font-bold">Financials</h1>
  </div>

  {#if loading}
    <div class="card-elevated p-8 text-center">
      <div class="animate-pulse text-[var(--text-muted)]">Loading...</div>
    </div>
  {:else}
    <!-- Summary -->
    <div class="grid grid-cols-2 lg:grid-cols-5 gap-4">
      <div class="card-elevated p-4">
        <div class="text-sm text-[var(--text-muted)] mb-1">Revenue</div>
        <div class="text-xl font-bold">{formatCurrency(totalRevenue)}</div>
      </div>
      <div class="card-elevated p-4">
        <div class="text-sm text-[var(--text-muted)] mb-1">COGS</div>
        <div class="text-xl font-bold">{formatCurrency(totalCOGS)}</div>
      </div>
      <div class="card-elevated p-4">
        <div class="text-sm text-[var(--text-muted)] mb-1">Expenses</div>
        <div class="text-xl font-bold">{formatCurrency(totalExpenses)}</div>
      </div>
      <div class="card-elevated p-4">
        <div class="text-sm text-[var(--text-muted)] mb-1">Employee Costs</div>
        <div class="text-xl font-bold">{formatCurrency(employeeCosts)}</div>
      </div>
      <div class="card-elevated p-4">
        <div class="text-sm text-[var(--text-muted)] mb-1">Net Profit</div>
        <div class="text-xl font-bold {netProfit >= 0 ? 'text-green-600' : 'text-red-600'}">{formatCurrency(netProfit)}</div>
      </div>
    </div>

    <!-- Products -->
    <div class="card-elevated p-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-semibold">Products</h2>
        <button class="btn-secondary text-sm" onclick={() => showAddProduct = !showAddProduct}>
          {showAddProduct ? 'Cancel' : '+ Add Product'}
        </button>
      </div>

      {#if showAddProduct}
        <form class="grid grid-cols-2 lg:grid-cols-5 gap-3 mb-4 p-4 rounded-lg bg-[var(--bg-tertiary)]" onsubmit={(e) => { e.preventDefault(); addProduct(); }}>
          <input bind:value={newProduct.name} class="input" placeholder="Product name" required />
          <input bind:value={newProduct.price} type="number" class="input" placeholder="Price" step="0.01" required />
          <input bind:value={newProduct.cost} type="number" class="input" placeholder="Cost" step="0.01" required />
          <input bind:value={newProduct.unitsSold} type="number" class="input" placeholder="Units/month" required />
          <button type="submit" class="btn-primary">Add</button>
        </form>
      {/if}

      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead>
            <tr class="border-b border-[var(--border-color)]">
              <th class="text-left py-2 font-medium text-[var(--text-secondary)]">Product</th>
              <th class="text-right py-2 font-medium text-[var(--text-secondary)]">Price</th>
              <th class="text-right py-2 font-medium text-[var(--text-secondary)]">Cost</th>
              <th class="text-right py-2 font-medium text-[var(--text-secondary)]">Units</th>
              <th class="text-right py-2 font-medium text-[var(--text-secondary)]">Revenue</th>
              <th class="text-right py-2 font-medium text-[var(--text-secondary)]">Margin</th>
            </tr>
          </thead>
          <tbody>
            {#each products as product}
              <tr class="border-b border-[var(--border-color)]">
                <td class="py-3">
                  <div class="font-medium">{product.name}</div>
                  <div class="text-xs text-[var(--text-muted)]">{product.category}</div>
                </td>
                <td class="text-right py-3">{formatCurrency(product.price)}</td>
                <td class="text-right py-3">{formatCurrency(product.cost)}</td>
                <td class="text-right py-3">{product.unitsSold.toLocaleString()}</td>
                <td class="text-right py-3 font-medium">{formatCurrency(product.price * product.unitsSold)}</td>
                <td class="text-right py-3">
                  <span class="{(product.price - product.cost) / product.price > 0.5 ? 'text-green-600' : 'text-yellow-600'}">
                    {(((product.price - product.cost) / product.price) * 100).toFixed(0)}%
                  </span>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>

    <!-- Expenses & Employees -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <div class="card-elevated p-6">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-semibold">Expenses</h2>
          <button class="btn-secondary text-sm" onclick={() => showAddExpense = !showAddExpense}>
            {showAddExpense ? 'Cancel' : '+ Add'}
          </button>
        </div>

        {#if showAddExpense}
          <form class="space-y-3 mb-4 p-4 rounded-lg bg-[var(--bg-tertiary)]" onsubmit={(e) => { e.preventDefault(); addExpense(); }}>
            <input bind:value={newExpense.name} class="input" placeholder="Expense name" required />
            <div class="grid grid-cols-2 gap-3">
              <input bind:value={newExpense.amount} type="number" class="input" placeholder="Amount" step="0.01" required />
              <select bind:value={newExpense.type} class="input">
                <option value="FIXED">Fixed</option>
                <option value="VARIABLE">Variable</option>
              </select>
            </div>
            <button type="submit" class="w-full btn-primary">Add Expense</button>
          </form>
        {/if}

        <div class="space-y-2">
          {#each expenses as expense}
            <div class="flex items-center justify-between p-3 rounded-lg bg-[var(--bg-tertiary)]">
              <div>
                <div class="font-medium text-sm">{expense.name}</div>
                <div class="text-xs text-[var(--text-muted)]">{expense.category} • {expense.type}</div>
              </div>
              <span class="font-medium">{formatCurrency(expense.amount)}</span>
            </div>
          {/each}
        </div>
      </div>

      <div class="card-elevated p-6">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-semibold">Employees</h2>
          <button class="btn-secondary text-sm" onclick={() => showAddEmployee = !showAddEmployee}>
            {showAddEmployee ? 'Cancel' : '+ Add'}
          </button>
        </div>

        {#if showAddEmployee}
          <form class="space-y-3 mb-4 p-4 rounded-lg bg-[var(--bg-tertiary)]" onsubmit={(e) => { e.preventDefault(); addEmployee(); }}>
            <input bind:value={newEmployee.role} class="input" placeholder="Role" required />
            <div class="grid grid-cols-2 gap-3">
              <input bind:value={newEmployee.salary} type="number" class="input" placeholder="Monthly salary" required />
              <input bind:value={newEmployee.count} type="number" class="input" placeholder="Count" min="1" required />
            </div>
            <button type="submit" class="w-full btn-primary">Add Employee</button>
          </form>
        {/if}

        <div class="space-y-2">
          {#each employees as emp}
            <div class="flex items-center justify-between p-3 rounded-lg bg-[var(--bg-tertiary)]">
              <div>
                <div class="font-medium text-sm">{emp.role}</div>
                <div class="text-xs text-[var(--text-muted)]">{emp.count} staff</div>
              </div>
              <div class="text-right">
                <div class="font-medium">{formatCurrency(emp.salary * emp.count)}</div>
                <div class="text-xs text-[var(--text-muted)]">{formatCurrency(emp.salary)}/each</div>
              </div>
            </div>
          {/each}
        </div>
      </div>
    </div>
  {/if}
</div>
