<script setup lang="ts">
import { computed, type Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useQuery } from '@tanstack/vue-query'
import { api, errorText, fmt, type List, type Node } from '@linknest/api'
import { Empty, LoadState, StatusDot } from '@linknest/ui'
import { Activity, CheckCircle2, Server, Users } from 'lucide-vue-next'
import CliHint from '../components/CliHint.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import { backends, protocols } from '../lib/labels'

const route = useRoute()
const router = useRouter()
const q = useQuery({ queryKey: ['nodes'], queryFn: () => api.get<List<Node>>('/api/v1/nodes'), refetchInterval: 15_000 })
const all = computed(() => q.data.value?.items ?? [])
const count = (s?: string) => all.value.filter((n) => !s || n.state === s).length
const state = computed(() => (typeof route.query.state === 'string' ? route.query.state : ''))
const tabs = computed(() => [
  { value: '', label: '全部', n: count() },
  { value: 'online', label: '在线', n: count('online') },
  { value: 'offline', label: '离线', n: count('offline') },
  { value: 'pending', label: '待接入', n: count('pending') },
])
const rows = computed(() => all.value.filter((n) => !state.value || n.state === state.value))

const totalOnlineUsers = computed(() => all.value.reduce((sum, n) => sum + (n.state === 'pending' ? 0 : n.online_users), 0))
const totalTodayBytes = computed(() => all.value.reduce((sum, n) => sum + (n.state === 'pending' ? 0 : n.today_bytes), 0))

const statTone = { ok: 'text-ok', bad: 'text-bad', muted: 'text-muted' } as const
const statDot = { ok: 'bg-mint', bad: 'bg-coral', muted: '' } as const

type StatCard = { label: string; value: string; sub: string; tone: keyof typeof statTone; icon: Component }
const stats = computed((): StatCard[] => {
  const total = count()
  const online = count('online')
  const offline = count('offline')
  const pending = count('pending')
  return [
    { label: '节点总数', value: fmt.num(total), sub: `${fmt.num(pending)} 个待接入`, tone: 'muted', icon: Server },
    { label: '在线状态', value: `${fmt.num(online)} / ${fmt.num(total)}`, sub: offline ? `${fmt.num(offline)} 个离线` : '全部在线', tone: offline ? 'bad' : 'ok', icon: CheckCircle2 },
    { label: '在线用户', value: fmt.num(totalOnlineUsers.value), sub: `覆盖 ${fmt.num(online)} 个在线节点`, tone: 'muted', icon: Users },
    { label: '今日流量', value: fmt.bytes(totalTodayBytes.value), sub: '全部节点累计', tone: 'muted', icon: Activity },
  ]
})

function stateLabel(n: Node) {
  if (n.state === 'offline' && n.last_heartbeat_at) return `离线 ${fmt.ago(n.last_heartbeat_at).replace('前', '')}`
  return undefined
}
function heartbeat(n: Node) {
  if (n.state === 'pending') return n.backend === 'native' ? '等待 linknest-node 启动' : '等待首次心跳'
  if (n.state === 'offline') return fmt.dateTime(n.last_heartbeat_at)
  return fmt.ago(n.last_heartbeat_at)
}
</script>

<template>
  <div class="flex min-w-0 flex-col gap-8 lg:gap-12">
    <PageHeader
      title="节点"
      :lead="q.data.value ? `${count()} 个节点：${count('online')} 个在线，${count('offline')} 个离线，${count('pending')} 个待接入` : undefined"
    />

    <ul v-if="q.data.value" class="grid grid-cols-1 gap-8 sm:grid-cols-2 xl:grid-cols-4" aria-label="节点统计">
      <li
        v-for="s in stats"
        :key="s.label"
        class="nm-stat-card flex min-w-0 flex-col justify-between gap-6 rounded-[24px] bg-surface p-6 sm:p-8"
      >
        <div class="flex items-start justify-between gap-4">
          <span class="text-xs font-medium tracking-[0.08em] text-muted">{{ s.label }}</span>
          <span class="nm-icon-well flex size-11 shrink-0 items-center justify-center rounded-[16px] bg-surface text-muted">
            <component :is="s.icon" class="size-5" aria-hidden="true" />
          </span>
        </div>
        <div class="flex flex-col gap-2">
          <span class="text-2xl leading-tight font-semibold tracking-tight text-ink tabular xl:text-xl">{{ s.value }}</span>
          <span :class="['inline-flex items-center gap-2 text-xs font-medium', statTone[s.tone]]">
            <span v-if="statDot[s.tone]" :class="['size-2 shrink-0 rounded-full', statDot[s.tone]]" aria-hidden="true" />
            <span>{{ s.sub }}</span>
          </span>
        </div>
      </li>
    </ul>

    <div class="flex min-w-0 flex-col gap-6">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div
          role="tablist"
          aria-label="按状态筛选"
          class="nm-seg-track grid w-full grid-cols-2 gap-2 rounded-[24px] bg-surface p-2 sm:inline-grid sm:w-auto sm:grid-cols-4"
        >
          <button
            v-for="t in tabs"
            :key="t.value"
            role="tab"
            type="button"
            :aria-selected="state === t.value"
            class="nm-seg-tab inline-flex min-h-11 items-center justify-center gap-2 rounded-[16px] px-4 py-2 text-sm font-medium whitespace-nowrap"
            @click="router.replace({ query: t.value ? { state: t.value } : {} })"
          >
            <span>{{ t.label }}</span>
            <span :class="['text-xs tabular', state === t.value ? 'text-blurple' : 'text-muted']">{{ t.n }}</span>
          </button>
        </div>
      </div>

      <LoadState :loading="q.isPending.value" :error="q.error.value" :message="q.error.value ? errorText(q.error.value) : undefined" @retry="q.refetch()">
        <Table :min-width="980" label="节点列表">
          <thead>
            <tr>
              <th>节点</th>
              <th>状态</th>
              <th>协议</th>
              <th>所属套餐</th>
              <th class="!text-right">在线用户</th>
              <th class="!text-right">今日流量</th>
              <th>节点后端</th>
              <th class="!text-right">最近心跳</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="n in rows" :key="n.id">
              <td>
                <RouterLink
                  :to="{ name: 'node', params: { id: n.code } }"
                  class="inline-flex min-h-11 flex-col justify-center no-underline group"
                >
                  <span class="font-medium text-ink transition-colors duration-200 group-hover:text-blurple">{{ n.name }}</span>
                  <span class="font-mono text-xs text-muted">{{ n.code }}<template v-if="n.region"> · {{ n.region }}</template></span>
                </RouterLink>
              </td>
              <td class="whitespace-nowrap"><StatusDot :state="n.state" :label="stateLabel(n)" /></td>
              <td class="whitespace-nowrap">{{ protocols[n.protocol] ?? n.protocol }}</td>
              <td>{{ n.plans.length ? n.plans.map((p) => p.name).join('、') : '—' }}</td>
              <td class="text-right tabular whitespace-nowrap">{{ n.state === 'pending' ? '—' : fmt.num(n.online_users) }}</td>
              <td class="text-right tabular whitespace-nowrap">{{ n.state === 'pending' ? '—' : fmt.bytes(n.today_bytes) }}</td>
              <td class="whitespace-nowrap">{{ backends[n.backend] ?? n.backend }}</td>
              <td class="text-right text-muted tabular whitespace-nowrap">{{ heartbeat(n) }}</td>
            </tr>
            <tr v-if="rows.length === 0">
              <td colspan="8"><Empty title="没有符合条件的节点" /></td>
            </tr>
          </tbody>
        </Table>
      </LoadState>
    </div>

    <CliHint title="要上节点或改挂载？" command="linknest node provision --host tokyo-03 --template jp-premium --plan premium --dry-run">
      对 Agent 说「把刚上线的东京机器加到高级套餐」，或者在终端运行：
    </CliHint>
  </div>
</template>

<style scoped>
.nm-stat-card {
  box-shadow: var(--shadow-extruded);
}

.nm-icon-well,
.nm-seg-track {
  box-shadow: var(--shadow-inset);
}

.nm-seg-tab {
  background-color: transparent;
  border: none;
  color: var(--color-muted);
  transition: box-shadow 200ms ease-out, color 200ms ease-out, background-color 200ms ease-out;
}

.nm-seg-tab:hover:not([aria-selected="true"]) {
  color: var(--color-ink);
}

.nm-seg-tab[aria-selected="true"] {
  background-color: var(--color-surface);
  color: var(--color-blurple);
  box-shadow: var(--shadow-hover);
}

.nm-seg-tab:active {
  box-shadow: var(--shadow-pressed);
}

.nm-seg-tab:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}
</style>
