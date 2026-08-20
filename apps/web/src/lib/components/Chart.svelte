<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import * as echarts from 'echarts';

  let { option, height = '400px' } = $props();

  let chartContainer: HTMLDivElement;
  let chart: echarts.ECharts | null = null;

  onMount(() => {
    if (chartContainer) {
      chart = echarts.init(chartContainer, undefined, { renderer: 'canvas' });
      if (option) {
        chart.setOption(option);
      }
    }
  });

  onDestroy(() => {
    chart?.dispose();
  });

  $effect(() => {
    if (chart && option) {
      chart.setOption(option, true);
    }
  });

  if (typeof window !== 'undefined') {
    window.addEventListener('resize', () => chart?.resize());
  }
</script>

<div bind:this={chartContainer} style="width: 100%; height: {height};"></div>
