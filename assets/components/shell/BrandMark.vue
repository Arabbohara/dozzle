<template>
  <!-- The mark is drawn from its parts rather than imported from logo.svg so the
       antennae can move: they twitch on hover, and droop with the eyes crossed out
       while the event stream is down. logo.svg is the same shape in one piece. -->
  <!-- VegeCoop System Portal brand. Dimmed while the event stream is down. -->
  <span v-if="!embedded" class="brand-mark inline-flex min-w-0 items-center gap-2" :class="{ offline: disconnected }">
    <svg viewBox="0 0 512 512" class="shrink-0" :class="small ? 'size-7' : 'size-8'" aria-hidden="true">
      <defs>
        <linearGradient id="vc-brand-bg" x1="40" y1="24" x2="472" y2="488" gradientUnits="userSpaceOnUse">
          <stop offset="0" stop-color="#7CE8A4" />
          <stop offset="0.5" stop-color="#5CDD8B" />
          <stop offset="1" stop-color="#34C274" />
        </linearGradient>
      </defs>
      <rect x="16" y="16" width="480" height="480" rx="128" fill="url(#vc-brand-bg)" />
      <path d="M112 400 L150 362" fill="none" stroke="#fff" stroke-width="28" stroke-linecap="round" />
      <path d="M140 372 C120 250 230 120 400 112 C392 282 262 392 140 372 Z" fill="#fff" />
      <path
        d="M160 352 L219.5 292.5 L198.3 235.9 L286.7 288.9 L269 243 L338 174"
        fill="none"
        stroke="#34C274"
        stroke-width="20"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
    <span class="truncate font-semibold tracking-tight" :class="small ? 'text-lg' : 'text-xl'">VegeCoop</span>
  </span>
</template>

<script lang="ts" setup>
// Inside VegeCoop System Portal the portal shows the logo and account
const embedded = window.self !== window.top;
const { small = false } = defineProps<{ small?: boolean }>();
const { disconnected } = storeToRefs(useContainerStore());
</script>

<style scoped>
.brand-mark {
  transition: opacity 300ms, filter 300ms;
}
.offline {
  opacity: 0.6;
  filter: grayscale(1);
}
</style>
