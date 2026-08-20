<script lang="ts">
  let messages = $state<any[]>([]);
  let input = $state('');

  function askQuestion() {
    if (!input.trim()) return;
    messages = [...messages, { role: 'user', content: input }];
    input = '';
    messages = [...messages, { role: 'assistant', content: 'This feature requires OpenAI API integration. Configure your API key in the backend to enable AI-powered forecasting.' }];
  }
</script>

<svelte:head><title>Forecast - SimuBiz AI</title></svelte:head>

<div class="space-y-6">
  <h1 class="text-2xl font-bold">Forecast</h1>
  <div class="card-elevated p-6">
    <div class="text-center py-12">
      <div class="text-4xl mb-4">📈</div>
      <h2 class="text-xl font-semibold mb-2">Forecasting Coming Soon</h2>
      <p class="text-[var(--text-secondary)] max-w-md mx-auto">
        Historical trend analysis and revenue forecasting will be available once you have sufficient business data.
        Configure your OpenAI API key to enable AI-powered insights.
      </p>
    </div>
  </div>
</div>
