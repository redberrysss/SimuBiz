<script lang="ts">
  import { API_BASE } from '$lib/config';
  let message = $state('');
  let messages = $state<any[]>([
    { role: 'assistant', content: 'Hello! I\'m your AI Business Advisor. I can help you understand your simulation results, identify risks, and suggest improvements. What would you like to know?' }
  ]);
  let loading = $state(false);
  let businessId = 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11';

  async function sendMessage() {
    if (!message.trim() || loading) return;

    const userMsg = { role: 'user', content: message };
    messages = [...messages, userMsg];
    const sentMessage = message;
    message = '';
    loading = true;

    try {
      const token = localStorage.getItem('token');
      const res = await fetch(`${API_BASE}/api/ai/chat`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
        body: JSON.stringify({
          businessId,
          userMessage: sentMessage,
          chatHistory: messages.slice(0, -1).map((m: any) => ({ role: m.role, content: m.content }))
        })
      });

      if (res.ok) {
        const data = await res.json();
        messages = [...messages, { role: 'assistant', content: data.message, actions: data.suggestedActions }];
      } else {
        messages = [...messages, { role: 'assistant', content: 'I apologize, but I encountered an error processing your request. Please try again.' }];
      }
    } catch (e) {
      messages = [...messages, { role: 'assistant', content: 'Connection error. Please check if the API is running.' }];
    } finally {
      loading = false;
    }
  }
</script>

<svelte:head><title>AI Advisor - SimuBiz AI</title></svelte:head>

<div class="h-[calc(100vh-8rem)] flex flex-col">
  <div class="mb-4">
    <h1 class="text-2xl font-bold">AI Business Advisor</h1>
    <p class="text-[var(--text-secondary)] text-sm">Ask about your business finances and simulation results</p>
  </div>

  <div class="flex-1 card-elevated flex flex-col overflow-hidden">
    <div class="flex-1 overflow-y-auto p-4 space-y-4">
      {#each messages as msg}
        <div class="flex {msg.role === 'user' ? 'justify-end' : 'justify-start'}">
          <div class="max-w-[80%] p-3 rounded-lg {msg.role === 'user' ? 'bg-[var(--accent)] text-white' : 'bg-[var(--bg-tertiary)]'}">
            <div class="text-sm whitespace-pre-wrap">{msg.content}</div>
            {#if msg.actions?.length > 0}
              <div class="mt-2 flex flex-wrap gap-1">
                {#each msg.actions as action}
                  <span class="text-xs px-2 py-0.5 rounded bg-[var(--bg-secondary)] text-[var(--text-muted)]">{action}</span>
                {/each}
              </div>
            {/if}
          </div>
        </div>
      {/each}
      {#if loading}
        <div class="flex justify-start">
          <div class="bg-[var(--bg-tertiary)] p-3 rounded-lg">
            <div class="text-sm animate-pulse">Thinking...</div>
          </div>
        </div>
      {/if}
    </div>

    <div class="p-4 border-t border-[var(--border-color)]">
      <form class="flex gap-2" onsubmit={(e) => { e.preventDefault(); sendMessage(); }}>
        <input bind:value={message} class="input flex-1" placeholder="Ask about your business..." disabled={loading} />
        <button type="submit" class="btn-primary" disabled={loading || !message.trim()}>Send</button>
      </form>
    </div>
  </div>

  <div class="mt-4 flex flex-wrap gap-2">
    {#each ['Why is my profit falling?', 'How can I improve my margin?', 'Which scenario is safest?', 'What is my biggest risk?', 'Explain this simulation', 'Should I hire more staff?'] as q}
      <button class="px-3 py-1.5 text-sm rounded-lg border border-[var(--border-color)] hover:border-[var(--accent)]" onclick={() => { message = q; sendMessage(); }}>{q}</button>
    {/each}
  </div>
</div>
