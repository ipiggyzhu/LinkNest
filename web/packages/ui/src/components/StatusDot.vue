<script setup lang="ts">
// 节点状态：通过柔和同色光晕实心点区分在线、离线、待接入与维护中。
withDefaults(defineProps<{ state: 'online' | 'offline' | 'pending' | 'maintenance'; label?: string }>(), {})
const labels = { online: '在线', offline: '离线', pending: '待接入', maintenance: '维护中' }
</script>

<template>
  <span
    :class="[
      'inline-flex items-center gap-2 font-medium whitespace-nowrap',
      state === 'pending' || state === 'maintenance' ? 'text-muted' : 'text-ink',
    ]"
  >
    <span
      aria-hidden="true"
      :class="['size-2 shrink-0 rounded-pill', `p-dot-${state}`]"
    />
    {{ label ?? labels[state] }}
  </span>
</template>

<style scoped>
.p-dot-online {
  background-color: var(--color-mint);
  box-shadow: 0 0 8px 2px color-mix(in srgb, var(--color-mint) 48%, transparent);
}

.p-dot-offline {
  background-color: var(--color-coral);
  box-shadow: 0 0 8px 2px color-mix(in srgb, var(--color-coral) 48%, transparent);
  animation: p-dot-pulse 2s ease-in-out infinite;
}

.p-dot-pending {
  background-color: color-mix(in srgb, var(--color-ink) 55%, var(--color-surface));
  box-shadow: 0 0 8px 2px color-mix(in srgb, var(--color-ink) 26%, transparent);
}

.p-dot-maintenance {
  background-color: var(--color-muted);
  box-shadow: 0 0 8px 2px color-mix(in srgb, var(--color-muted) 32%, transparent);
}

@keyframes p-dot-pulse {
  0%, 100% {
    opacity: 1;
    box-shadow: 0 0 8px 2px color-mix(in srgb, var(--color-coral) 48%, transparent);
  }
  50% {
    opacity: 0.65;
    box-shadow: 0 0 4px 1px color-mix(in srgb, var(--color-coral) 25%, transparent);
  }
}

@media (prefers-reduced-motion: reduce) {
  .p-dot-offline {
    animation: none;
  }
}
</style>
