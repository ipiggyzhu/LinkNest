<script setup lang="ts">
import { computed, type Component } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { api, errorText, fmt, type Audit, type List, type Node, type Status } from '@linknest/api'
import { Badge, Button, Card, Empty, LoadState, Section, StatusDot, type Tone } from '@linknest/ui'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import { results } from '../lib/labels'
import { Activity, Banknote, RefreshCw, Server, Users } from 'lucide-vue-next'

const status = useQuery({ queryKey: ['status'], queryFn: () => api.get<Status>('/api/v1/status'), refetchInterval: 15_000 })
const audit = useQuery({ queryKey: ['audit', 'recent'], queryFn: () => api.get<List<Audit>>('/api/v1/audit', { query: { limit: 5 } }), refetchInterval: 30_000 })

const todoKinds: Record<string, { label: string; tone: Tone }> = {
  approval: { label: '待审批', tone: 'warn' },
  node_offline: { label: '节点离线', tone: 'bad' },
  panel_host_exec: { label: '面板主机执行', tone: 'bad' },
  user_over_quota: { label: '超额', tone: 'warn' },
  user_expired: { label: '到期', tone: 'neutral' },
  ticket: { label: '工单', tone: 'warn' },
  referral_frozen: { label: '返佣冻结', tone: 'warn' },
  traffic_anomaly: { label: '流量异常', tone: 'warn' },
  order_needs_attention: { label: '订单', tone: 'bad' },
}

// 离线和待接入的排在前面
const order: Record<string, number> = { offline: 0, pending: 1, online: 2 }
const nodes = computed(() => [...(status.data.value?.nodes.items ?? [])].sort((a, b) => order[a.state] - order[b.state] || a.name.localeCompare(b.name)).slice(0, 8))

function heartbeat(n: Node) {
  if (n.state === 'pending') return n.backend === 'native' ? '等待 linknest-node 启动' : '等待首次心跳'
  return fmt.ago(n.last_heartbeat_at)
}

const subTone = { ok: 'text-ok', bad: 'text-bad', muted: 'text-muted' } as const
const subDot = { ok: 'bg-mint', bad: 'bg-coral', muted: '' } as const
// 顶部指标条
type Kpi = { label: string; value: string; sub: string; tone: keyof typeof subTone; icon: Component; to: { name: string } }
const kpis = computed((): Kpi[] => {
  const s = status.data.value
  if (!s) return []
  return [
    { label: '节点在线', value: `${fmt.num(s.nodes.online)} / ${fmt.num(s.nodes.total)}`, sub: s.nodes.offline ? `${s.nodes.offline} 个离线` : '全部正常', tone: s.nodes.offline ? 'bad' : 'ok', icon: Server, to: { name: 'nodes' } },
    { label: '在线用户', value: fmt.num(s.usage.online_users), sub: `${fmt.num(s.users.over_quota ?? 0)} 名超额停用`, tone: 'muted', icon: Users, to: { name: 'users' } },
    { label: '今日流量', value: fmt.bytes(s.usage.today_bytes), sub: `${fmt.num(s.expiring.days_3)} 名用户 3 天内到期`, tone: 'muted', icon: Activity, to: { name: 'reports' } },
    ...(s.sales ? [{ label: '今日收入', value: fmt.money(s.sales.today_revenue), sub: `${fmt.num(s.sales.today_orders)} 笔订单`, tone: 'muted', icon: Banknote, to: { name: 'orders' } } satisfies Kpi] : []),
  ]
})

const panelTone: Record<string, Tone> = { ok: 'ok', alert: 'bad', unsupported: 'idle', error: 'bad', not_configured: 'idle' }
const panelLabel: Record<string, string> = { ok: '无远程执行', alert: '发现远程执行', unsupported: '无法检查', error: '检查失败', not_configured: '未配置' }

function todoLink(kind: string, ref: string) {
  if (kind === 'approval') return { name: 'approval', params: { id: ref } }
  if (ref.startsWith('node:')) return { name: 'node', params: { id: ref.slice(5) } }
  if (kind === 'referral_frozen') return { name: 'referrals', query: { status: 'frozen' } }
  if (ref.startsWith('t_')) return { name: 'ticket', params: { id: ref.slice(2) } }
  if (ref.startsWith('order:')) return { name: 'orders' }
  if (ref.startsWith('user:')) return { name: 'users', query: { id: ref.slice(5) } }
  return { name: 'audit' }
}
</script>

<template>
  <div class="flex min-w-0 flex-col gap-8 lg:gap-12">
    <PageHeader title="总览" lead="日常操作交给 Agent 和 linknest CLI，这里用来看状态、批变更。">
      <div v-if="status.data.value" class="flex flex-wrap items-center gap-4">
        <span class="nm-pill-inset inline-flex min-h-11 items-center gap-2 rounded-full bg-surface px-4 py-2 text-xs text-muted" aria-live="polite">
          <span :class="['size-2 shrink-0 rounded-full', status.isFetching.value ? 'animate-pulse bg-blurple' : 'bg-mint']" aria-hidden="true" />
          数据更新于 <span class="font-medium text-ink tabular whitespace-nowrap">{{ fmt.time(status.data.value.updated_at) }}</span>
        </span>
        <button
          type="button"
          class="nm-icon-btn inline-flex size-11 shrink-0 items-center justify-center rounded-full bg-surface text-ink"
          aria-label="立即刷新"
          :disabled="status.isFetching.value"
          @click="status.refetch()"
        >
          <RefreshCw :class="['size-4', status.isFetching.value && 'animate-spin text-blurple']" aria-hidden="true" />
        </button>
      </div>
    </PageHeader>

    <LoadState :loading="status.isPending.value" :error="status.error.value" :message="status.error.value ? errorText(status.error.value) : undefined" @retry="status.refetch()">
      <div v-if="status.data.value" class="flex min-w-0 flex-col gap-8 lg:gap-12">
        <ul
          :class="['grid grid-cols-1 gap-8 sm:grid-cols-2', kpis.length >= 4 ? 'xl:grid-cols-4' : 'xl:grid-cols-3']"
          aria-label="关键指标"
        >
          <li v-for="k in kpis" :key="k.label" class="min-w-0">
            <RouterLink
              :to="k.to"
              class="nm-card-interactive group flex h-full min-w-0 flex-col justify-between gap-6 rounded-[24px] bg-surface p-6 text-ink no-underline sm:p-8"
            >
              <div class="flex items-start justify-between gap-4">
                <span class="text-xs font-medium tracking-[0.08em] text-muted">{{ k.label }}</span>
                <span class="nm-icon-well flex size-11 shrink-0 items-center justify-center rounded-[16px] bg-surface text-muted transition-colors duration-200 group-hover:text-blurple">
                  <component :is="k.icon" class="size-5" aria-hidden="true" />
                </span>
              </div>
              <div class="flex flex-col gap-2">
                <span :class="['leading-tight font-semibold tracking-tight text-ink tabular', kpis.length >= 4 ? 'text-2xl xl:text-xl' : 'text-2xl']">{{ k.value }}</span>
                <span :class="['inline-flex items-center gap-2 text-xs font-medium', subTone[k.tone]]">
                  <span v-if="subDot[k.tone]" :class="['size-2 shrink-0 rounded-full', subDot[k.tone]]" aria-hidden="true" />
                  <span>{{ k.sub }}</span>
                </span>
              </div>
            </RouterLink>
          </li>
        </ul>

        <Section title="需要你处理" :meta="`${status.data.value.todo.length} 件`">
          <Card class="p-6 sm:p-8">
            <ul v-if="status.data.value.todo.length > 0" class="flex flex-col gap-4">
              <li
                v-for="(item, i) in status.data.value.todo"
                :key="i"
                class="nm-well flex flex-col gap-4 rounded-[16px] bg-surface p-4 sm:flex-row sm:items-center sm:justify-between sm:p-6"
              >
                <div class="flex min-w-0 flex-1 flex-col gap-2 sm:flex-row sm:items-center sm:gap-4">
                  <div class="flex items-center justify-between gap-2 sm:block sm:shrink-0">
                    <Badge :tone="todoKinds[item.kind]?.tone ?? (item.severity === 'critical' ? 'bad' : 'warn')">
                      {{ todoKinds[item.kind]?.label ?? '告警' }}
                    </Badge>
                    <span class="text-xs text-muted tabular whitespace-nowrap sm:hidden">
                      {{ item.expires_at ? fmt.until(item.expires_at) + '过期' : fmt.dateTime(item.at) }}
                    </span>
                  </div>
                  <div class="flex min-w-0 flex-1 flex-col gap-1">
                    <p class="text-sm font-medium text-ink">{{ item.title }}</p>
                    <p v-if="item.detail" class="text-xs leading-relaxed text-muted">{{ item.detail }}</p>
                  </div>
                </div>
                <div class="flex flex-wrap items-center justify-end gap-4 sm:shrink-0">
                  <span class="hidden text-xs text-muted tabular whitespace-nowrap sm:inline">
                    {{ item.expires_at ? fmt.until(item.expires_at) + '过期' : fmt.dateTime(item.at) }}
                  </span>
                  <RouterLink
                    :to="todoLink(item.kind, item.ref)"
                    class="inline-flex w-full rounded-[16px] no-underline sm:w-auto focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple"
                  >
                    <Button
                      size="sm"
                      :variant="i === 0 && item.kind === 'approval' ? 'primary' : 'secondary'"
                      class="min-h-11 w-full justify-center sm:w-auto"
                      tabindex="-1"
                    >
                      {{ item.kind === 'approval' ? '查看并审批' : '查看' }}
                    </Button>
                  </RouterLink>
                </div>
              </li>
            </ul>
            <Empty v-else title="没有需要处理的事">待审批的变更和告警会出现在这里，同时推送到 Telegram。</Empty>
          </Card>
        </Section>

        <div class="grid grid-cols-1 items-start gap-8 xl:grid-cols-12">
          <Section
            class="min-w-0 xl:col-span-8"
            title="节点状态"
            :meta="`${status.data.value.nodes.total} 个节点，${status.data.value.nodes.online} 个在线`"
          >
            <template #action>
              <RouterLink
                :to="{ name: 'nodes' }"
                class="nm-action-link inline-flex min-h-11 items-center rounded-[16px] bg-surface px-4 text-sm font-medium text-blurple no-underline"
              >
                全部节点
              </RouterLink>
            </template>
            <Table :min-width="580" label="节点状态">
              <thead>
                <tr>
                  <th>节点</th>
                  <th>状态</th>
                  <th class="!text-right">在线用户</th>
                  <th class="!text-right">今日流量</th>
                  <th class="!text-right">最近心跳</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="n in nodes" :key="n.id">
                  <td class="font-medium">
                    <RouterLink
                      :to="{ name: 'node', params: { id: n.code } }"
                      class="inline-flex min-h-11 items-center text-ink no-underline transition-colors duration-200 hover:text-blurple"
                    >
                      {{ n.name }}
                    </RouterLink>
                  </td>
                  <td class="whitespace-nowrap"><StatusDot :state="n.state" /></td>
                  <td class="text-right tabular whitespace-nowrap">{{ n.state === 'pending' ? '—' : fmt.num(n.online_users) }}</td>
                  <td class="text-right tabular whitespace-nowrap">{{ n.state === 'pending' ? '—' : fmt.bytes(n.today_bytes) }}</td>
                  <td class="text-right text-muted tabular whitespace-nowrap">{{ heartbeat(n) }}</td>
                </tr>
                <tr v-if="nodes.length === 0">
                  <td colspan="5">
                    <Empty title="还没有节点">对 Agent 说「把刚上线的东京机器加到高级套餐」，或用 linknest node provision。</Empty>
                  </td>
                </tr>
              </tbody>
            </Table>
          </Section>

          <div class="flex min-w-0 flex-col gap-8 xl:col-span-4">
            <Section v-if="status.data.value.sales" title="今日售卖">
              <template #action>
                <RouterLink
                  :to="{ name: 'reports' }"
                  class="nm-action-link inline-flex min-h-11 items-center rounded-[16px] bg-surface px-4 text-sm font-medium text-blurple no-underline"
                >
                  报表
                </RouterLink>
              </template>
              <Card as="dl" class="flex flex-col gap-4 p-6 sm:p-8">
                <div class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                  <dt class="text-sm text-muted">收入</dt>
                  <dd class="text-base font-semibold text-ink tabular whitespace-nowrap">{{ fmt.money(status.data.value.sales.today_revenue) }}</dd>
                </div>
                <div class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                  <dt class="text-sm text-muted">订单</dt>
                  <dd class="text-base font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(status.data.value.sales.today_orders) }} 笔</dd>
                </div>
                <div class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                  <dt class="text-sm text-muted">待回复工单</dt>
                  <dd class="text-base font-semibold tabular whitespace-nowrap">
                    <RouterLink :to="{ name: 'tickets' }" class="-my-2 inline-flex min-h-11 items-center text-blurple no-underline hover:underline">
                      {{ fmt.num(status.data.value.tickets?.open ?? 0) }} 个
                    </RouterLink>
                  </dd>
                </div>
              </Card>
            </Section>

            <Section title="即将到期">
              <Card as="dl" class="flex flex-col gap-4 p-6 sm:p-8">
                <div class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                  <dt class="text-sm text-muted">今天</dt>
                  <dd class="text-base font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(status.data.value.expiring.today) }} 名用户</dd>
                </div>
                <div class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                  <dt class="text-sm text-muted">3 天内</dt>
                  <dd class="text-base font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(status.data.value.expiring.days_3) }} 名用户</dd>
                </div>
                <div class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                  <dt class="text-sm text-muted">7 天内</dt>
                  <dd class="text-base font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(status.data.value.expiring.days_7) }} 名用户</dd>
                </div>
              </Card>
            </Section>

            <Card as="section" aria-labelledby="host-h" class="flex flex-col gap-4 p-6 sm:p-8">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <h2 id="host-h" class="text-base font-semibold text-ink">面板主机</h2>
                <Badge :tone="panelTone[status.data.value.panel_host.status]">
                  {{ panelLabel[status.data.value.panel_host.status] }}
                </Badge>
              </div>
              <p class="nm-well rounded-[16px] bg-surface px-4 py-3 text-sm leading-relaxed text-muted">
                {{ status.data.value.panel_host.message }}
              </p>
            </Card>
          </div>
        </div>
      </div>
    </LoadState>

    <Section title="最近操作">
      <template #action>
        <RouterLink
          :to="{ name: 'audit' }"
          class="nm-action-link inline-flex min-h-11 items-center rounded-[16px] bg-surface px-4 text-sm font-medium text-blurple no-underline"
        >
          审计日志
        </RouterLink>
      </template>
      <LoadState :loading="audit.isPending.value" :error="audit.error.value" @retry="audit.refetch()">
        <Card class="p-6 sm:p-8">
          <ol v-if="(audit.data.value?.items ?? []).length > 0" class="flex flex-col gap-4">
            <li
              v-for="a in audit.data.value?.items ?? []"
              :key="a.id"
              class="nm-well flex flex-col gap-2 rounded-[16px] bg-surface px-4 py-4 sm:flex-row sm:items-center sm:gap-6"
            >
              <span class="shrink-0 text-xs font-medium text-muted tabular whitespace-nowrap sm:w-32">{{ fmt.dateTime(a.at) }}</span>
              <span class="min-w-0 flex-1 text-sm text-ink break-words">{{ a.actor_claim || a.subject }}：{{ a.detail?.summary ?? a.action }}</span>
              <div class="shrink-0">
                <Badge :tone="results[a.result]?.tone ?? 'neutral'">{{ results[a.result]?.label ?? a.result }}</Badge>
              </div>
            </li>
          </ol>
          <Empty v-else title="还没有操作记录" />
        </Card>
      </LoadState>
    </Section>
  </div>
</template>

<style scoped>
.nm-card-interactive {
  box-shadow: var(--shadow-extruded);
  transition: box-shadow 200ms ease-out, transform 200ms ease-out;
}

.nm-card-interactive:hover {
  box-shadow: var(--shadow-hover);
  transform: translateY(-2px);
}

.nm-card-interactive:active {
  box-shadow: var(--shadow-pressed);
  transform: translateY(0);
}

.nm-card-interactive:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.nm-icon-btn,
.nm-action-link {
  border: none;
  box-shadow: var(--shadow-extruded);
  transition: box-shadow 200ms ease-out, color 200ms ease-out;
}

.nm-icon-btn:hover:not(:disabled),
.nm-action-link:hover {
  box-shadow: var(--shadow-hover);
}

.nm-icon-btn:active:not(:disabled),
.nm-action-link:active {
  box-shadow: var(--shadow-pressed);
}

.nm-icon-btn:focus-visible,
.nm-action-link:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.nm-icon-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.nm-well,
.nm-icon-well,
.nm-pill-inset {
  box-shadow: var(--shadow-inset);
}

@media (prefers-reduced-motion: reduce) {
  .nm-card-interactive:hover {
    transform: none;
  }
}
</style>
