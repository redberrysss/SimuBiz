<script lang="ts">
  let { value = 0, max = 100, size = 'lg', showLabel = true } = $props();

  let circumference = $derived(2 * Math.PI * 45);
  let offset = $derived(circumference - (value / max) * circumference);

  let color = $derived(
    value >= 80 ? '#16a34a' :
    value >= 60 ? '#eab308' :
    value >= 40 ? '#f97316' : '#ef4444'
  );

  let label = $derived(
    value >= 80 ? 'Excellent' :
    value >= 60 ? 'Good' :
    value >= 40 ? 'Fair' : 'Poor'
  );
</script>

<div class="flex items-center gap-4">
  <svg class="{size === 'lg' ? 'w-24 h-24' : 'w-16 h-16'}" viewBox="0 0 100 100">
    <circle cx="50" cy="50" r="45" fill="none" stroke="var(--border-color)" stroke-width="8" />
    <circle
      cx="50" cy="50" r="45"
      fill="none"
      stroke={color}
      stroke-width="8"
      stroke-linecap="round"
      stroke-dasharray={circumference}
      stroke-dashoffset={offset}
      transform="rotate(-90 50 50)"
      class="transition-all duration-1000"
    />
  </svg>
  {#if showLabel}
    <div>
      <div class="text-2xl font-bold" style="color: {color}">{value}</div>
      <div class="text-sm text-[var(--text-muted)]">{label}</div>
    </div>
  {/if}
</div>
