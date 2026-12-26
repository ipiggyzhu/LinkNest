<script setup lang="ts">
// 落地访问统计榜单：节点视图（按用户求和，可按用户筛选）或用户视图（可按节点筛选）。
import { computed, ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { api, errorText, fmt, type DestinationRanking, type List, type Node } from '@linknest/api'
import { Alert, Badge, LoadState, Section } from '@linknest/ui'
import { ChevronDown, Search } from 'lucide-vue-next'
import Table from './Table.vue'

const props = defineProps<{ view: 'node' | 'user'; target: string | number }>()

const periods = [
  { value: '1h', label: '1 小时' },
  { value: '24h', label: '24 小时' },
  { value: '72h', label: '3 天' },
  { value: '7d', label: '7 天' },
]
const since = ref('24h')
const filter = ref('') // 节点视图：用户 ID 或邮箱；用户视图：节点代号
const applied = ref('')
const nodes = useQuery({
  queryKey: ['nodes'],
  queryFn: () => api.get<List<Node>>('/api/v1/nodes'),
  enabled: computed(() => props.view === 'user'),
})
const q = useQuery({
  queryKey: ['destinations', () => props.view, () => props.target, since, applied],
  queryFn: () =>
    props.view === 'node'
      ? api.get<DestinationRanking>('/api/v1/nodes/{id}/destinations', { params: { id: props.target }, query: { since: since.value, user: applied.value } })
      : api.get<DestinationRanking>('/api/v1/users/{id}/destinations', { params: { id: props.target }, query: { since: since.value, node: applied.value } }),
  refetchInterval: 60_000,
})
const r = computed(() => q.data.value)
const kinds: Record<string, { label: string; tone: 'accent' | 'ok' | 'warn'; bar: string }> = {
  domain: { label: '域名', tone: 'accent', bar: 'bg-blurple' },
  ip: { label: 'IP', tone: 'ok', bar: 'bg-mint' },
  other: { label: '合并', tone: 'warn', bar: 'bg-muted/45' },
}
const share = (b: number) => (r.value && r.value.total.bytes > 0 ? ((b / r.value.total.bytes) * 100).toFixed(1) + '%' : '—')
const shareWidth = (b: number) => (r.value && r.value.total.bytes > 0 ? `${Math.max(4, Math.min(100, (b / r.value.total.bytes) * 100))}%` : '0%')
const meta = computed(() => (r.value ? `${fmt.bytes(r.value.total.bytes)}，${fmt.num(r.value.total.destinations)} 个目标，保留 ${r.value.retention_days} 天` : undefined))
</script>

<template>
  <Section title="访问目标" :meta="meta">
    <template #action>
      <div class="flex w-full flex-col gap-4 sm:w-auto sm:flex-row sm:flex-wrap sm:items-center">
        <form v-if="view === 'node'" class="flex w-full flex-wrap items-center gap-4 sm:w-auto" @submit.prevent="applied = filter.trim()">
          <div class="relative min-w-0 flex-1 sm:flex-initial">
            <Search class="pointer-events-none absolute top-1/2 left-4 size-4 -translate-y-1/2 text-muted" aria-hidden="true" />
            <input
              v-model="filter"
              class="nm-field min-h-11 w-full rounded-[16px] bg-surface py-3 pr-4 pl-10 text-sm text-ink placeholder:text-muted sm:w-60"
              placeholder="按用户筛选（ID 或邮箱）"
              aria-label="按用户筛选"
            />
          </div>
          <button type="submit" class="nm-btn min-h-11 shrink-0 rounded-[16px] bg-surface px-4 text-sm font-medium text-blurple">
            筛选
          </button>
          <button
            v-if="applied"
            type="button"
            class="nm-btn min-h-11 shrink-0 rounded-[16px] bg-surface px-4 text-sm font-medium text-muted hover:text-ink"
            @click="filter = ''; applied = ''"
          >
            清除
          </button>
        </form>

        <div v-else class="relative w-full sm:w-auto">
          <select
            v-model="applied"
            class="nm-field min-h-11 w-full appearance-none rounded-[16px] bg-surface py-3 pr-10 pl-4 text-sm text-ink sm:w-48"
            aria-label="按节点筛选"
          >
            <option value="">全部节点</option>
            <option v-for="n in nodes.data.value?.items ?? []" :key="n.id" :value="n.code">{{ n.name }}</option>
          </select>
          <ChevronDown class="pointer-events-none absolute top-1/2 right-4 size-4 -translate-y-1/2 text-muted" aria-hidden="true" />
        </div>

        <div class="relative w-full sm:w-auto">
          <select
            v-model="since"
            class="nm-field min-h-11 w-full appearance-none rounded-[16px] bg-surface py-3 pr-10 pl-4 text-sm text-ink sm:w-40"
            aria-label="时间段"
          >
            <option v-for="p in periods" :key="p.value" :value="p.value">最近 {{ p.label }}</option>
          </select>
          <ChevronDown class="pointer-events-none absolute top-1/2 right-4 size-4 -translate-y-1/2 text-muted" aria-hidden="true" />
        </div>
      </div>
    </template>

    <LoadState :loading="q.isPending.value" :error="q.error.value" :message="q.error.value ? errorText(q.error.value) : undefined" @retry="q.refetch()">
      <template v-if="r">
        <div class="flex min-w-0 flex-col gap-6">
          <Alert v-if="!r.enabled" tone="warn">
            落地访问统计没有开启（服务端配置 monitoring.destinations.enabled），linknest-node 不采集新数据。开启后用户侧会看到统计范围与保留期限的说明。
          </Alert>

          <Table v-if="r.items.length" :min-width="680" label="访问目标">
            <thead>
              <tr>
                <th>目标</th>
                <th class="!text-right">流量</th>
                <th class="!text-right">占比</th>
                <th class="!text-right">上行 / 下行</th>
                <th class="!text-right">连接</th>
                <th class="!text-right">{{ view === 'node' ? '用户' : '节点' }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="d in r.items" :key="d.kind + d.dest">
                <td>
                  <div class="flex flex-wrap items-center gap-2">
                    <Badge :tone="kinds[d.kind]?.tone">{{ kinds[d.kind]?.label ?? d.kind }}</Badge>
                    <span class="font-mono text-sm text-ink break-all">{{ d.dest }}</span>
                    <span v-if="d.merged" class="text-xs text-muted whitespace-nowrap">（{{ fmt.num(d.merged) }} 个目标）</span>
                  </div>
                </td>
                <td class="text-right font-medium text-ink tabular whitespace-nowrap">{{ fmt.bytes(d.bytes) }}</td>
                <td class="text-right tabular whitespace-nowrap">
                  <div class="inline-flex items-center justify-end gap-2">
                    <span class="nm-meter-track hidden h-2 w-16 overflow-hidden rounded-full bg-surface sm:inline-flex" aria-hidden="true">
                      <span
                        :class="['h-full rounded-full transition-[width] duration-200 ease-out', kinds[d.kind]?.bar ?? 'bg-muted/45']"
                        :style="{ width: shareWidth(d.bytes) }"
                      />
                    </span>
                    <span class="text-muted">{{ share(d.bytes) }}</span>
                  </div>
                </td>
                <td class="text-right text-muted tabular whitespace-nowrap">{{ fmt.bytes(d.up) }} / {{ fmt.bytes(d.down) }}</td>
                <td class="text-right tabular whitespace-nowrap">{{ fmt.num(d.conns) }}</td>
                <td class="text-right tabular whitespace-nowrap">{{ fmt.num(view === 'node' ? d.users ?? 0 : d.nodes ?? 0) }}</td>
              </tr>
            </tbody>
          </Table>

          <div v-else class="nm-well rounded-[24px] bg-surface px-6 py-8 text-center text-sm text-muted">
            这段时间没有访问记录。
          </div>

          <p class="text-xs leading-relaxed text-muted">
            域名记主域名（例如 www.google.com 记为 google.com），不含路径；读不到域名时记 IP。每节点每 5 分钟最多 5000 个「用户 × 目标」，超出的合并为「其他」。
          </p>
        </div>
      </template>
    </LoadState>
  </Section>
</template>

<style scoped>
.nm-field {
  border: none;
  box-shadow: var(--shadow-inset);
  transition: box-shadow 200ms ease-out;
}

.nm-field:focus {
  outline: none;
  box-shadow: inset 8px 8px 16px rgb(109 93 252 / 0.3), inset -8px -8px 16px #ffffff;
}

.nm-field:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.nm-btn {
  border: none;
  box-shadow: var(--shadow-extruded);
  transition: box-shadow 200ms ease-out, color 200ms ease-out;
}

.nm-btn:hover:not(:disabled) {
  box-shadow: var(--shadow-hover);
}

.nm-btn:active:not(:disabled) {
  box-shadow: var(--shadow-pressed);
}

.nm-btn:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.nm-well {
  box-shadow: var(--shadow-inset);
}

.nm-meter-track {
  box-shadow: var(--shadow-pressed);
}
</style>
