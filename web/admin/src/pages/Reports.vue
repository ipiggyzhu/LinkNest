<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { usePageQuery } from '@linknest/ui'
import { api, errorText, fmt, type NodeCostReport, type RevenueReport, type TrafficReport } from '@linknest/api'
import { Card, Empty, LoadState, Section, StatusDot } from '@linknest/ui'
import BarChart from '../components/BarChart.vue'
import CliHint from '../components/CliHint.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'

const route = useRoute()
const router = useRouter()
const tabs = [
  { value: 'revenue', label: '收入' },
  { value: 'traffic', label: '流量' },
  { value: 'nodes', label: '节点成本' },
]
const tab = computed(() => (typeof route.query.tab === 'string' ? route.query.tab : 'revenue'))
const days = computed(() => Number(route.query.days ?? 30))
const set = (patch: Record<string, string>) => router.replace({ query: { ...route.query, ...patch } })

const revenue = usePageQuery({
  queryKey: ['report', 'revenue', days],
  queryFn: () => api.get<RevenueReport>('/api/v1/reports/revenue', { query: { days: days.value } }),
  enabled: computed(() => tab.value === 'revenue'),
})
const traffic = usePageQuery({
  queryKey: ['report', 'traffic', days],
  queryFn: () => api.get<TrafficReport>('/api/v1/reports/traffic', { query: { days: days.value } }),
  enabled: computed(() => tab.value === 'traffic'),
})
const nodes = usePageQuery({
  queryKey: ['report', 'nodes', days],
  queryFn: () => api.get<NodeCostReport>('/api/v1/reports/nodes', { query: { days: days.value } }),
  enabled: computed(() => tab.value === 'nodes'),
})
const current = computed(() => ({ revenue, traffic, nodes })[tab.value as 'revenue' | 'traffic' | 'nodes'] ?? revenue)
</script>

<template>
  <div class="flex min-w-0 flex-col gap-8 sm:gap-10">
    <PageHeader title="报表" lead="收入按支付时间统计，退款按退款时间统计；节点成本按月成本折算到所选天数。" />

    <div class="flex flex-col gap-4 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
      <div role="tablist" aria-label="报表" class="neu-tablist">
        <button
          v-for="t in tabs"
          :key="t.value"
          role="tab"
          type="button"
          :aria-selected="tab === t.value"
          class="neu-tab"
          @click="set({ tab: t.value })"
        >
          {{ t.label }}
        </button>
      </div>
      <label class="flex items-center gap-3 text-sm font-medium text-muted">
        <span class="whitespace-nowrap">时间范围</span>
        <span class="neu-select-wrap">
          <select :value="String(days)" class="neu-select" @change="set({ days: ($event.target as HTMLSelectElement).value })">
            <option value="7">最近 7 天</option>
            <option value="30">最近 30 天</option>
            <option value="90">最近 90 天</option>
            <option value="365">最近一年</option>
          </select>
          <svg class="neu-select-icon" viewBox="0 0 20 20" fill="none" aria-hidden="true">
            <path d="M6 8l4 4 4-4" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
        </span>
      </label>
    </div>

    <LoadState :loading="current.isPending.value" :error="current.error.value" :message="current.error.value ? errorText(current.error.value) : undefined" @retry="current.refetch()">
      <div v-if="tab === 'revenue' && revenue.data.value" class="flex min-w-0 flex-col gap-8 sm:gap-10">
        <dl class="grid grid-cols-1 gap-8 sm:grid-cols-2">
          <Card class="flex flex-col gap-3 p-6 sm:p-8">
            <dt class="text-xs font-medium tracking-[0.08em] text-muted">收入</dt>
            <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.money(revenue.data.value.revenue) }}</dd>
          </Card>
          <Card class="flex flex-col gap-3 p-6 sm:p-8">
            <dt class="flex items-center gap-2 text-xs font-medium tracking-[0.08em] text-muted">
              <span class="neu-dot bg-coral" aria-hidden="true" />
              退款
            </dt>
            <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.money(revenue.data.value.refunds) }}</dd>
          </Card>
          <Card class="flex flex-col gap-3 p-6 sm:p-8">
            <dt class="flex items-center gap-2 text-xs font-medium tracking-[0.08em] text-muted">
              <span class="neu-dot bg-mint" aria-hidden="true" />
              净收入
            </dt>
            <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.money(revenue.data.value.net) }}</dd>
          </Card>
          <Card class="flex flex-col gap-3 p-6 sm:p-8">
            <dt class="text-xs font-medium tracking-[0.08em] text-muted">订单</dt>
            <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.num(revenue.data.value.orders) }}</dd>
          </Card>
        </dl>

        <Section title="每日收入" meta="实付金额，不含余额抵扣">
          <Card class="overflow-x-auto p-6 sm:p-8">
            <BarChart label="每日收入" :points="revenue.data.value.series.map((d) => ({ day: d.day, value: d.revenue }))" :format="fmt.money" />
          </Card>
        </Section>

        <div class="grid grid-cols-1 items-start gap-8 xl:grid-cols-[minmax(0,1fr)_minmax(0,1.6fr)]">
          <Section class="min-w-0" title="按套餐">
            <Table :min-width="340" label="按套餐汇总">
              <thead><tr><th>套餐</th><th class="!text-right">订单</th><th class="!text-right">收入</th></tr></thead>
              <tbody>
                <tr v-for="p in revenue.data.value.by_plan" :key="p.plan">
                  <td>{{ p.plan }}</td>
                  <td class="whitespace-nowrap text-right tabular">{{ p.orders }}</td>
                  <td class="whitespace-nowrap text-right font-medium tabular">{{ fmt.money(p.revenue) }}</td>
                </tr>
                <tr v-if="revenue.data.value.by_plan.length === 0"><td colspan="3"><Empty title="这段时间没有订单" /></td></tr>
              </tbody>
            </Table>
          </Section>

          <Section class="min-w-0" title="每日明细">
            <Table :min-width="520" label="每日收入明细">
              <thead><tr><th>日期</th><th class="!text-right">订单</th><th class="!text-right">收入</th><th class="!text-right">退款</th><th class="!text-right">余额抵扣</th></tr></thead>
              <tbody>
                <tr v-for="d in revenue.data.value.series.filter((x) => x.orders || x.refunds).reverse()" :key="d.day">
                  <td class="whitespace-nowrap tabular">{{ d.day }}</td>
                  <td class="whitespace-nowrap text-right tabular">{{ d.orders }}</td>
                  <td class="whitespace-nowrap text-right font-medium tabular">{{ fmt.money(d.revenue) }}</td>
                  <td class="whitespace-nowrap text-right tabular">{{ fmt.money(d.refunds) }}</td>
                  <td class="whitespace-nowrap text-right tabular">{{ fmt.money(d.balance_used) }}</td>
                </tr>
                <tr v-if="!revenue.data.value.series.some((x) => x.orders || x.refunds)"><td colspan="5"><Empty title="这段时间没有订单" /></td></tr>
              </tbody>
            </Table>
          </Section>
        </div>
      </div>

      <div v-if="tab === 'traffic' && traffic.data.value" class="flex min-w-0 flex-col gap-8 sm:gap-10">
        <Section title="每日流量" :meta="`共 ${fmt.bytes(traffic.data.value.total_bytes)}`">
          <Card class="overflow-x-auto p-6 sm:p-8">
            <BarChart label="每日流量" :points="traffic.data.value.series.map((d) => ({ day: d.day, value: d.bytes }))" :format="fmt.bytes" />
          </Card>
        </Section>

        <div class="grid grid-cols-1 items-start gap-8 xl:grid-cols-2">
          <Section class="min-w-0" title="用量最多的用户">
            <Table :min-width="340" label="用量最多的用户">
              <thead><tr><th>用户</th><th class="!text-right">流量</th></tr></thead>
              <tbody>
                <tr v-for="u in traffic.data.value.top_users" :key="u.user_id">
                  <td class="break-all"><RouterLink :to="{ name: 'users', query: { id: String(u.user_id) } }">{{ fmt.maskEmail(u.email) }}</RouterLink></td>
                  <td class="whitespace-nowrap text-right font-medium tabular">{{ fmt.bytes(u.bytes) }}</td>
                </tr>
                <tr v-if="traffic.data.value.top_users.length === 0"><td colspan="2"><Empty title="没有用量" /></td></tr>
              </tbody>
            </Table>
          </Section>

          <Section class="min-w-0" title="每日明细">
            <Table :min-width="360" label="每日流量明细">
              <thead><tr><th>日期</th><th class="!text-right">上行</th><th class="!text-right">下行</th></tr></thead>
              <tbody>
                <tr v-for="d in [...traffic.data.value.series].reverse()" :key="d.day">
                  <td class="whitespace-nowrap tabular">{{ d.day }}</td>
                  <td class="whitespace-nowrap text-right tabular">{{ fmt.bytes(d.up) }}</td>
                  <td class="whitespace-nowrap text-right tabular">{{ fmt.bytes(d.down) }}</td>
                </tr>
              </tbody>
            </Table>
          </Section>
        </div>
      </div>

      <div v-if="tab === 'nodes' && nodes.data.value" class="flex min-w-0 flex-col gap-8 sm:gap-10">
        <dl class="grid grid-cols-1 gap-8 sm:grid-cols-[repeat(auto-fit,minmax(230px,1fr))]">
          <Card class="flex flex-col gap-3 p-6 sm:p-8">
            <dt class="text-xs font-medium tracking-[0.08em] text-muted">成本</dt>
            <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.money(nodes.data.value.total_cost) }}</dd>
          </Card>
          <Card class="flex flex-col gap-3 p-6 sm:p-8">
            <dt class="text-xs font-medium tracking-[0.08em] text-muted">流量</dt>
            <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.bytes(nodes.data.value.total_bytes) }}</dd>
          </Card>
          <Card class="flex flex-col gap-3 p-6 sm:p-8">
            <dt class="text-xs font-medium tracking-[0.08em] text-muted">每 GB 成本</dt>
            <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ nodes.data.value.total_bytes >= 1 << 30 ? fmt.money(Math.round(nodes.data.value.total_cost / (nodes.data.value.total_bytes / (1 << 30)))) : '—' }}</dd>
          </Card>
        </dl>

        <Table :min-width="720" label="节点成本">
          <thead>
            <tr>
              <th>节点</th>
              <th>状态</th>
              <th class="!text-right">月成本</th>
              <th class="!text-right">期间成本</th>
              <th class="!text-right">流量</th>
              <th class="!text-right">每 GB</th>
              <th class="!text-right">用户</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="n in [...nodes.data.value.items].sort((a, b) => (b.cost_per_gb ?? -1) - (a.cost_per_gb ?? -1))" :key="n.id">
              <td>
                <RouterLink :to="{ name: 'node', params: { id: n.code } }" class="font-medium">{{ n.name }}</RouterLink>
                <p class="mt-0.5 text-xs text-muted">{{ n.region }}</p>
              </td>
              <td class="whitespace-nowrap"><StatusDot :state="n.state" /></td>
              <td class="whitespace-nowrap text-right tabular">{{ n.monthly_cost ? fmt.money(n.monthly_cost) : '未设置' }}</td>
              <td class="whitespace-nowrap text-right font-medium tabular">{{ fmt.money(n.cost) }}</td>
              <td class="whitespace-nowrap text-right tabular">{{ fmt.bytes(n.bytes) }}</td>
              <td class="whitespace-nowrap text-right tabular">{{ n.cost_per_gb === null ? '—' : fmt.money(n.cost_per_gb) }}</td>
              <td class="whitespace-nowrap text-right tabular">{{ fmt.num(n.users) }}</td>
            </tr>
            <tr v-if="nodes.data.value.items.length === 0"><td colspan="7"><Empty title="还没有节点" /></td></tr>
          </tbody>
        </Table>

        <CliHint title="设置节点成本" command="linknest node update tokyo-01 --monthly-cost 35">在节点详情页修改，或在终端运行：</CliHint>
      </div>
    </LoadState>
  </div>
</template>

<style scoped>
.neu-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  flex-shrink: 0;
  border-radius: 999px;
}

.neu-tablist {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  width: fit-content;
  max-width: 100%;
  padding: 8px;
  border-radius: 24px;
  background: var(--color-surface);
  box-shadow: var(--shadow-inset);
}

.neu-tab {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 8px 16px;
  border: none;
  border-radius: 16px;
  background: transparent;
  color: var(--color-muted);
  font-size: var(--text-sm);
  font-weight: 500;
  line-height: 1.4;
  cursor: pointer;
  transition: box-shadow 200ms ease-out, color 200ms ease-out, background-color 200ms ease-out;
}

.neu-tab:hover {
  background: var(--color-surface);
  color: var(--color-ink);
  box-shadow: var(--shadow-hover);
}

.neu-tab:active {
  background: var(--color-surface);
  box-shadow: var(--shadow-pressed);
}

.neu-tab[aria-selected="true"] {
  background: var(--color-surface);
  color: var(--color-blurple);
  font-weight: 600;
  box-shadow: var(--shadow-extruded);
}

.neu-tab[aria-selected="true"]:hover {
  box-shadow: var(--shadow-hover);
}

.neu-tab[aria-selected="true"]:active {
  box-shadow: var(--shadow-pressed);
}

.neu-tab:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-select-wrap {
  position: relative;
  display: inline-flex;
  align-items: center;
  max-width: 100%;
}

.neu-select {
  appearance: none;
  min-height: 44px;
  padding: 8px 40px 8px 16px;
  border: none;
  border-radius: 16px;
  background: var(--color-surface);
  color: var(--color-ink);
  font-size: var(--text-sm);
  font-weight: 500;
  line-height: 1.5;
  box-shadow: var(--shadow-inset);
  cursor: pointer;
  transition: box-shadow 200ms ease-out;
}

.neu-select:focus {
  outline: none;
  box-shadow: inset 8px 8px 16px rgb(109 93 252 / 0.3), inset -8px -8px 16px #ffffff;
}

.neu-select:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-select-icon {
  position: absolute;
  right: 14px;
  width: 16px;
  height: 16px;
  color: var(--color-muted);
  pointer-events: none;
}

@media (prefers-reduced-motion: reduce) {
  .neu-tab,
  .neu-select {
    transition: none;
  }
}
</style>
