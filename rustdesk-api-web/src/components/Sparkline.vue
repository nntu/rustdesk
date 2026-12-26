<template>
  <svg
    v-if="points"
    :viewBox="`0 0 ${width} ${height}`"
    class="sparkline"
    preserveAspectRatio="none"
    role="img"
    :aria-label="label"
  >
    <defs>
      <linearGradient :id="gradId" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" :stop-color="color" stop-opacity="0.28" />
        <stop offset="100%" :stop-color="color" stop-opacity="0.02" />
      </linearGradient>
    </defs>
    <polygon :points="areaPoints" :fill="`url(#${gradId})`" />
    <polyline
      fill="none"
      :stroke="color"
      stroke-width="1.75"
      stroke-linecap="round"
      stroke-linejoin="round"
      :points="points"
    />
  </svg>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps({
  values: { type: Array, default: () => [] },
  color: { type: String, default: '#2563eb' },
  label: { type: String, default: '' },
  width: { type: Number, default: 160 },
  height: { type: Number, default: 36 },
});

const gradId = `sp-${Math.random().toString(36).slice(2, 9)}`;

const coords = computed(() => {
  const vals = (props.values || []).map((v) => Number(v) || 0);
  if (vals.length < 2) return [];
  const maxVal = Math.max(...vals, 1);
  const pad = 2;
  const w = props.width;
  const h = props.height - pad * 2;
  return vals.map((v, i) => {
    const x = (i / (vals.length - 1)) * w;
    const y = pad + h - (v / maxVal) * h;
    return [Number(x.toFixed(1)), Number(y.toFixed(1))];
  });
});

const points = computed(() => coords.value.map(([x, y]) => `${x},${y}`).join(' '));
const areaPoints = computed(() => {
  if (!coords.value.length) return '';
  return `0,${props.height} ${points.value} ${props.width},${props.height}`;
});
</script>

<style scoped>
.sparkline {
  width: 100%;
  height: 36px;
  display: block;
}
</style>
