<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useQuery } from '@tanstack/vue-query'
import { api, errorText, fmt, type ApprovalItem, type List, type Node, type Plan, type PlanEntry, type PlanRevision, type RuleProfile } from '@linknest/api'
import { Badge, Button, Card, Empty, Field, LoadState, Section, StatusDot } from '@linknest/ui'
import ChangeDialog from '../components/ChangeDialog.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import { cents, periodKeys, type ChangeRequest } from '../lib/change'
import { entryKinds, entryTone, periods, priceText, resetMethods } from '../lib/labels'

const route = useRoute()
const router = useRouter()
const list = useQuery({ queryKey: ['plans'], queryFn: () => api.get<List<Plan>>('/api/v1/plans') })
const plans = computed(() => list.data.value?.items ?? [])
const selectedCode = computed(() => (typeof route.query.plan === 'string' ? route.query.plan : plans.value[0]?.code))
const detail = useQuery({
  queryKey: ['plan', selectedCode],
  queryFn: () => api.get<Plan>('/api/v1/plans/{id}', { params: { id: selectedCode.value! } }),
  enabled: computed(() => !!selectedCode.value),
})
// 节点状态和待审批的变更用于右侧详情：哪些节点在线、哪些改动在等批准
const nodes = useQuery({ queryKey: ['nodes'], queryFn: () => api.get<List<Node>>('/api/v1/nodes') })
const pending = useQuery({ queryKey: ['approvals', 'pending'], queryFn: () => api.get<List<ApprovalItem>>('/api/v1/approvals', { query: { status: 'pending' } }) })
const nodeState = (id: number) => nodes.data.value?.items.find((n) => n.id === id)?.state ?? 'pending'
const ruleProfiles = useQuery({ queryKey: ['rule-profiles'], queryFn: () => api.get<List<RuleProfile>>('/api/v1/rule-profiles') })
const ruleName = (code: string | null) => (code ? (ruleProfiles.data.value?.items.find((r) => r.code === code)?.name ?? code) : '内置规则')
// 入口名是「节点名 · 后缀」，节点名已经在上一行，这里只显示后缀；没有后缀的是节点自己的地址
const entryLabel = (node: string, e: PlanEntry) => (e.name.startsWith(node + ' · ') ? e.name.slice(node.length + 3) : e.name === node ? '节点地址' : e.name)
const totalUsers = computed(() => plans.value.reduce((s, p) => s + p.user_count, 0))
const sellableCount = computed(() => plans.value.filter((p) => p.sellable).length)
const rolloutCount = computed(() => plans.value.filter((p) => Boolean(p.rollout_percent)).length)

function price(p: Plan) {
  return priceText(p.prices)
}
function transfer(p: Plan) {
  return p.reset_method === 'never' ? fmt.gb(p.transfer_gb) : `${fmt.gb(p.transfer_gb)} / 月`
}
// 待审批里涉及这个套餐的：按摘要里的套餐名匹配（审批列表不带目标 ID）
const planPending = computed(() => {
  const p = detail.data.value
  if (!p) return []
  return (pending.data.value?.items ?? []).filter((a) => a.status === 'pending' && (a.summary.includes(p.name) || a.summary.includes(p.code)))
})
const history = useQuery({
  queryKey: ['plan', selectedCode, 'revisions'],
  queryFn: () => api.get<{ items: PlanRevision[] }>('/api/v1/plans/{id}/revisions', { params: { id: selectedCode.value! } }),
  enabled: computed(() => !!selectedCode.value),
})

// 手动操作：新建、修改（含价格和灰度调价）、灰度转正、结束灰度、删除。涉及价格的都要审批。
type PriceForm = Record<string, string>
const yuan = (m?: Record<string, number>) => Object.fromEntries(periodKeys.map((k) => [k, m?.[k] !== undefined ? String(m[k] / 100) : '']))
function toCents(f: PriceForm) {
  const out: Record<string, number> = {}
  for (const k of periodKeys) {
    const c = cents(f[k] ?? '')
    if (c !== undefined) out[k] = c
  }
  return out
}
const form = ref({ code: '', name: '', transfer: '', reset: 'purchase_day', devices: '', speed: '', sellable: false, prices: yuan(), rollout: yuan(), percent: '', rules: '' })
const creating = ref(false)
const editOpen = ref(false)
function openForm(p?: Plan) {
  creating.value = !p
  form.value = p
    ? { code: p.code, name: p.name, transfer: String(p.transfer_gb), reset: p.reset_method, devices: String(p.device_limit || ''), speed: String(p.speed_limit_mbps || ''),
        sellable: p.sellable, prices: yuan(p.prices), rollout: yuan(p.rollout_prices), percent: p.rollout_percent ? String(p.rollout_percent) : '', rules: p.rule_profile ?? '' }
    : { code: '', name: '', transfer: '100', reset: 'purchase_day', devices: '', speed: '', sellable: false, prices: yuan(), rollout: yuan(), percent: '', rules: '' }
  editOpen.value = true
}
function formRequest(): ChangeRequest {
  const f = form.value
  const body: Record<string, unknown> = {
    name: f.name.trim(), transfer_gb: Number(f.transfer), reset_method: f.reset, device_limit: Number(f.devices || 0),
    speed_limit_mbps: Number(f.speed || 0), sellable: f.sellable, prices: toCents(f.prices),
  }
  if (creating.value ? f.rules : f.rules !== (detail.data.value?.rule_profile ?? '')) body.rule_profile = f.rules
  const roll = toCents(f.rollout)
  const percent = Number(f.percent || 0)
  if (Object.keys(roll).length && percent > 0) Object.assign(body, { rollout_prices: roll, rollout_percent: percent })
  else if (!creating.value && detail.data.value?.rollout_percent) body.end_rollout = true
  if (creating.value) return { method: 'post', path: '/api/v1/plans', body: { ...body, code: f.code.trim() } }
  return { method: 'patch', path: '/api/v1/plans/{id}', params: { id: f.code }, body }
}
const op = ref<{ title: string; request: () => ChangeRequest }>()
const opOpen = ref(false)
function run(title: string, request: () => ChangeRequest) {
  op.value = { title, request }
  opOpen.value = true
}
const pendingFor = (p: Plan) => (pending.data.value?.items ?? []).filter((a) => a.status === 'pending' && (a.summary.includes(p.name) || a.summary.includes(p.code))).length
const totalPending = computed(() => plans.value.reduce((s, p) => s + pendingFor(p), 0))
</script>

<template>
  <div class="flex min-w-0 flex-col gap-8">
    <PageHeader title="套餐" :lead="list.data.value ? `${plans.length} 个套餐，共 ${fmt.num(totalUsers)} 名用户。涉及价格的修改都需要审批。` : undefined">
      <Button variant="primary" class="min-h-[44px]" @click="openForm()">新建套餐</Button>
    </PageHeader>

    <LoadState :loading="list.isPending.value" :error="list.error.value" :message="list.error.value ? errorText(list.error.value) : undefined" @retry="list.refetch()">
      <div class="flex min-w-0 flex-col gap-8">
        <section aria-label="套餐概览" class="grid grid-cols-1 gap-8 sm:grid-cols-2 xl:grid-cols-4">
          <div class="neu-card flex min-w-0 flex-col gap-2 p-6">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">套餐总数</span>
            <p class="text-2xl font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(plans.length) }}</p>
            <p class="flex items-center gap-2 text-xs text-muted">
              <span :class="['h-2 w-2 shrink-0 rounded-full', sellableCount > 0 ? 'bg-mint' : 'neu-dot-idle']" aria-hidden="true" />
              <span class="tabular whitespace-nowrap">对外售卖 {{ fmt.num(sellableCount) }} 个</span>
            </p>
          </div>
          <div class="neu-card flex min-w-0 flex-col gap-2 p-6">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">订阅用户</span>
            <p class="text-2xl font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(totalUsers) }}</p>
            <p class="text-xs text-muted">跨全部套餐累计</p>
          </div>
          <div class="neu-card flex min-w-0 flex-col gap-2 p-6">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">灰度调价</span>
            <p class="text-2xl font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(rolloutCount) }}</p>
            <p class="flex items-center gap-2 text-xs text-muted">
              <span :class="['h-2 w-2 shrink-0 rounded-full', rolloutCount > 0 ? 'bg-blurple' : 'neu-dot-idle']" aria-hidden="true" />
              <span>{{ rolloutCount > 0 ? '正在分流验证新价格' : '当前无灰度调价' }}</span>
            </p>
          </div>
          <div class="neu-card flex min-w-0 flex-col gap-2 p-6">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">待审批变更</span>
            <p class="text-2xl font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(totalPending) }}</p>
            <p class="flex items-center gap-2 text-xs text-muted">
              <span :class="['h-2 w-2 shrink-0 rounded-full', totalPending > 0 ? 'bg-blurple' : 'neu-dot-idle']" aria-hidden="true" />
              <span>{{ totalPending > 0 ? '涉及价格的改动等待确认' : '暂无待审批项' }}</span>
            </p>
          </div>
        </section>

        <div class="grid grid-cols-1 items-start gap-8 xl:grid-cols-12">
          <section
            aria-label="套餐列表区域"
            :class="['neu-card flex min-w-0 flex-col gap-6 p-6 sm:p-8', detail.data.value ? 'xl:col-span-7' : 'xl:col-span-12']"
          >
            <div class="flex flex-wrap items-center justify-between gap-4">
              <h2 class="text-lg font-medium text-ink">套餐列表</h2>
              <span class="neu-pill-recessed text-xs font-medium text-muted tabular whitespace-nowrap">{{ fmt.num(plans.length) }} 项</span>
            </div>

            <div class="min-w-0">
              <Table :min-width="640" label="套餐列表">
                <thead>
                  <tr>
                    <th>套餐</th>
                    <th>价格</th>
                    <th>流量</th>
                    <th>流量重置</th>
                    <th class="!text-right">节点</th>
                    <th class="!text-right">用户</th>
                    <th>待处理</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="p in plans"
                    :key="p.id"
                    class="cursor-pointer"
                    @click="router.replace({ query: { plan: p.code } })"
                  >
                    <td>
                      <button
                        type="button"
                        :class="['neu-select-trigger', p.code === selectedCode && 'is-selected']"
                        :aria-pressed="p.code === selectedCode"
                        @click.stop="router.replace({ query: { plan: p.code } })"
                      >
                        <span :class="['h-2 w-2 shrink-0 rounded-full', p.code === selectedCode ? 'bg-blurple' : 'neu-dot-idle']" aria-hidden="true" />
                        <span class="flex min-w-0 flex-col items-start gap-0.5 text-left">
                          <span class="flex flex-wrap items-center gap-2 font-medium">
                            <span>{{ p.name }}</span>
                            <span v-if="p.sellable" class="h-1.5 w-1.5 rounded-full bg-mint" title="对外售卖" />
                          </span>
                          <span class="font-mono text-xs text-muted">{{ p.code }}</span>
                        </span>
                      </button>
                    </td>
                    <td class="whitespace-nowrap font-medium text-ink tabular">{{ price(p) }}</td>
                    <td class="whitespace-nowrap tabular">{{ transfer(p) }}</td>
                    <td class="whitespace-nowrap">{{ resetMethods[p.reset_method] }}</td>
                    <td class="whitespace-nowrap text-right tabular">{{ p.node_count }}</td>
                    <td class="whitespace-nowrap text-right tabular">{{ fmt.num(p.user_count) }}</td>
                    <td class="whitespace-nowrap">
                      <span v-if="pendingFor(p)" class="neu-pill-recessed inline-flex items-center gap-1.5 text-xs font-medium text-ink tabular">
                        <span class="h-1.5 w-1.5 rounded-full bg-blurple" aria-hidden="true" />
                        {{ pendingFor(p) }} 项待审批
                      </span>
                      <span v-else class="text-muted">—</span>
                    </td>
                  </tr>
                  <tr v-if="plans.length === 0">
                    <td colspan="7"><Empty title="还没有套餐">用 linknest plan create 创建，或从 Xboard 迁移。</Empty></td>
                  </tr>
                </tbody>
              </Table>
            </div>
          </section>

          <Card
            v-if="detail.data.value"
            as="section"
            aria-labelledby="plan-h"
            class="neu-card flex min-w-0 flex-col gap-8 p-6 sm:p-8 xl:col-span-5"
          >
            <div class="flex flex-col gap-4">
              <div class="flex flex-wrap items-start justify-between gap-3">
                <div class="flex min-w-0 flex-col gap-1">
                  <h2 id="plan-h" class="text-2xl font-semibold text-ink">{{ detail.data.value.name }}</h2>
                  <p class="text-xs text-muted tabular">
                    <span class="font-mono">{{ detail.data.value.code }}</span>
                    · 版本 v{{ detail.data.value.version }}，{{ fmt.monthDay(detail.data.value.updated_at) }}修改
                  </p>
                </div>
                <div class="flex flex-wrap items-center gap-2">
                  <span class="neu-pill-recessed inline-flex items-center gap-1.5 text-xs font-medium text-ink whitespace-nowrap">
                    <span :class="['h-2 w-2 rounded-full', detail.data.value.sellable ? 'bg-mint' : 'neu-dot-idle']" aria-hidden="true" />
                    {{ detail.data.value.sellable ? '在售' : '停售' }}
                  </span>
                  <Badge v-if="detail.isFetching.value" tone="neutral">更新中</Badge>
                </div>
              </div>

              <div class="flex flex-wrap gap-3">
                <Button size="sm" class="min-h-[44px]" @click="openForm(detail.data.value)">修改</Button>
                <template v-if="detail.data.value.rollout_percent">
                  <Button
                    size="sm"
                    class="min-h-[44px]"
                    @click="run('灰度价格转正', () => ({ method: 'patch', path: '/api/v1/plans/{id}', params: { id: detail.data.value!.code }, body: { promote_rollout: true } }))"
                  >
                    灰度转正
                  </Button>
                  <Button
                    size="sm"
                    class="min-h-[44px]"
                    @click="run('结束灰度调价', () => ({ method: 'patch', path: '/api/v1/plans/{id}', params: { id: detail.data.value!.code }, body: { end_rollout: true } }))"
                  >
                    结束灰度
                  </Button>
                </template>
                <Button
                  size="sm"
                  variant="danger"
                  class="min-h-[44px]"
                  @click="run('删除套餐', () => ({ method: 'delete', path: '/api/v1/plans/{id}', params: { id: detail.data.value!.code } }))"
                >
                  删除
                </Button>
              </div>
            </div>

            <Section title="规则">
              <div class="neu-well p-5">
                <dl class="grid grid-cols-[minmax(84px,auto)_1fr] gap-x-6 gap-y-3 text-sm">
                  <dt class="text-muted">每月流量</dt>
                  <dd class="min-w-0 font-medium text-ink tabular whitespace-nowrap">{{ fmt.gb(detail.data.value.transfer_gb) }}</dd>
                  <dt class="text-muted">流量重置</dt>
                  <dd class="min-w-0 text-ink">{{ detail.data.value.reset_method === 'never' ? '不重置' : '每月' + resetMethods[detail.data.value.reset_method] }}</dd>
                  <dt class="text-muted">超额后</dt>
                  <dd class="min-w-0 text-ink">停用到下次重置</dd>
                  <dt class="text-muted">到期后</dt>
                  <dd class="min-w-0 text-ink">停用订阅，保留账号</dd>
                  <dt class="text-muted">设备数上限</dt>
                  <dd class="min-w-0 text-ink tabular whitespace-nowrap">{{ detail.data.value.device_limit ? detail.data.value.device_limit + ' 台' : '不限' }}</dd>
                  <dt class="text-muted">限速</dt>
                  <dd class="min-w-0 text-ink tabular whitespace-nowrap">{{ detail.data.value.speed_limit_mbps ? detail.data.value.speed_limit_mbps + ' Mbps' : '不限' }}</dd>
                  <dt class="text-muted">对外售卖</dt>
                  <dd class="flex min-w-0 items-center gap-2 text-ink">
                    <span :class="['h-2 w-2 shrink-0 rounded-full', detail.data.value.sellable ? 'bg-mint' : 'neu-dot-idle']" aria-hidden="true" />
                    <span>{{ detail.data.value.sellable ? '是' : '否' }}</span>
                  </dd>
                  <dt class="text-muted">价格</dt>
                  <dd class="min-w-0 font-medium text-ink tabular">{{ priceText(detail.data.value.prices) }}</dd>
                  <dt class="text-muted">分流规则</dt>
                  <dd class="min-w-0">
                    <RouterLink v-if="detail.data.value.rule_profile" :to="{ name: 'rules', query: { profile: detail.data.value.rule_profile } }" class="font-medium text-blurple">
                      {{ ruleName(detail.data.value.rule_profile) }}
                    </RouterLink>
                    <span v-else class="text-ink">内置规则</span>
                  </dd>
                  <template v-if="detail.data.value.rollout_percent">
                    <dt class="text-muted">灰度调价</dt>
                    <dd class="flex min-w-0 items-start gap-2 text-ink tabular">
                      <span class="mt-2 h-2 w-2 shrink-0 rounded-full bg-blurple" aria-hidden="true" />
                      <span>约 {{ detail.data.value.rollout_percent }}% 的用户看到 {{ priceText(detail.data.value.rollout_prices) }}</span>
                    </dd>
                  </template>
                </dl>
              </div>
            </Section>

            <Section title="挂载的节点" meta="订阅里每个启用、可用的入口一条">
              <ul v-if="detail.data.value.nodes?.length" class="flex flex-col gap-4">
                <li v-for="n in detail.data.value.nodes" :key="n.id" class="neu-well flex flex-col gap-3 p-4">
                  <div class="flex items-center justify-between gap-3">
                    <RouterLink :to="{ name: 'node', params: { id: n.code } }" class="font-medium text-blurple">{{ n.name }}</RouterLink>
                    <StatusDot :state="nodeState(n.id)" />
                  </div>
                  <p v-if="!n.all_entries && n.entries.length === 0" class="text-xs text-coral">
                    选定的入口都已删除，这个套餐不下发这个节点。到节点页重新选入口或卸载。
                  </p>
                  <ul v-else class="flex flex-col gap-2 text-xs">
                    <li
                      v-for="e in n.entries"
                      :key="e.id || 'implicit'"
                      class="flex flex-wrap items-center gap-x-2 gap-y-1"
                      :title="e.enabled && !e.available ? e.reason : undefined"
                    >
                      <span :class="e.enabled ? 'text-ink' : 'text-muted line-through'">{{ entryLabel(n.name, e) }}</span>
                      <Badge>{{ entryKinds[e.kind] }}</Badge>
                      <Badge v-if="!e.enabled || !e.available" :tone="entryTone(e)">{{ !e.enabled ? '停用' : '不可用' }}</Badge>
                      <span class="ml-auto font-mono text-muted tabular whitespace-nowrap">{{ e.host }}:{{ e.port }}</span>
                    </li>
                    <li v-if="!n.all_entries" class="pt-1 text-muted">只下发选定的入口，节点新加的入口不会自动出现</li>
                  </ul>
                </li>
              </ul>
              <p v-else class="neu-well p-4 text-sm text-muted">没有节点，这个套餐的用户订阅里是空的。</p>
            </Section>

            <Section v-if="planPending.length" title="待审批的变更">
              <ul class="flex flex-col gap-4">
                <li v-for="a in planPending" :key="a.approval_id" class="neu-well flex flex-col gap-1.5 p-4">
                  <div class="flex items-start gap-2.5">
                    <span class="mt-2 h-2 w-2 shrink-0 rounded-full bg-blurple" aria-hidden="true" />
                    <RouterLink :to="{ name: 'approval', params: { id: a.approval_id } }" class="font-medium text-blurple">{{ a.summary }}</RouterLink>
                  </div>
                  <span class="pl-4.5 text-xs text-muted tabular">影响 {{ fmt.num(a.impact?.users) }} 名用户，{{ fmt.until(a.expires_at) }}过期</span>
                </li>
              </ul>
            </Section>

            <Section v-if="history.data.value?.items.length" title="历史版本" meta="每次修改前的设置">
              <ul class="flex flex-col gap-3 text-xs">
                <li v-for="r in history.data.value.items" :key="r.version" class="neu-well flex flex-col gap-1.5 p-4">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <span class="font-medium text-ink tabular">v{{ r.version }}</span>
                    <span class="text-muted tabular whitespace-nowrap">{{ fmt.dateTime(r.replaced_at) }} 被替换</span>
                  </div>
                  <span class="text-muted tabular">
                    {{ r.snapshot.name }}，{{ fmt.gb(r.snapshot.transfer_gb) }}，{{ priceText(r.snapshot.prices) }}<template v-if="r.snapshot.rollout_percent">；灰度 {{ r.snapshot.rollout_percent }}%：{{ priceText(r.snapshot.rollout_prices) }}</template>
                  </span>
                </li>
              </ul>
            </Section>
          </Card>
        </div>
      </div>
    </LoadState>
  </div>

  <ChangeDialog
    v-model:open="editOpen"
    :title="creating ? '新建套餐' : `修改套餐 ${form.name}`"
    :description="creating ? undefined : '改价格或灰度调价需要审批；已付款的订单不受影响。'"
    :request="formRequest"
  >
    <Field v-if="creating" v-model="form.code" label="代号" hint="小写字母、数字和连字符，例如 premium" required />
    <Field v-model="form.name" label="名称" required />
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
      <Field v-model="form.transfer" label="每周期流量（GB）" inputmode="numeric" />
      <label class="flex flex-col gap-2">
        <span class="text-sm font-medium text-ink">流量重置</span>
        <select v-model="form.reset" class="neu-select">
          <option v-for="(v, k) in resetMethods" :key="k" :value="k">{{ v }}</option>
        </select>
      </label>
      <Field v-model="form.devices" label="设备数上限" hint="留空不限" inputmode="numeric" />
      <Field v-model="form.speed" label="限速（Mbps）" hint="留空不限" inputmode="numeric" />
    </div>

    <label class="neu-toggle">
      <input v-model="form.sellable" type="checkbox" class="neu-toggle-input sr-only" />
      <span class="neu-toggle-track" aria-hidden="true">
        <span class="neu-toggle-knob" />
      </span>
      <span class="text-sm font-medium text-ink">在用户侧售卖</span>
    </label>

    <label class="flex flex-col gap-2">
      <span class="text-sm font-medium text-ink">默认分流规则</span>
      <select v-model="form.rules" class="neu-select">
        <option value="">内置规则（国内直连，其余走代理）</option>
        <option v-for="r in ruleProfiles.data.value?.items ?? []" :key="r.code" :value="r.code">{{ r.name }}</option>
      </select>
      <span class="text-xs text-muted">
        用户可以在用户侧换成允许自选的其他规则。<RouterLink :to="{ name: 'rules' }" class="font-medium text-blurple">管理分流规则</RouterLink>
      </span>
    </label>

    <div class="neu-well flex flex-col gap-4 p-4 sm:p-5">
      <fieldset class="flex flex-col gap-4 border-0 p-0">
        <legend class="mb-1 text-sm font-medium text-ink">价格（元，留空表示不卖这个周期）</legend>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <label v-for="k in periodKeys" :key="k" class="flex items-center gap-3 text-sm">
            <span class="w-16 shrink-0 text-xs font-medium text-muted">{{ periods[k] }}</span>
            <input v-model="form.prices[k]" inputmode="decimal" class="neu-input min-w-0 flex-1 tabular" />
          </label>
        </div>
      </fieldset>
    </div>

    <div class="neu-well flex flex-col gap-4 p-4 sm:p-5">
      <fieldset class="flex flex-col gap-4 border-0 p-0">
        <legend class="mb-1 text-sm font-medium text-ink">灰度调价（可选）</legend>
        <p class="text-xs text-muted">一部分用户先看到新价格，其余用户仍是原价；确认没问题后「灰度转正」。清空比例即结束灰度。</p>
        <Field v-model="form.percent" label="灰度比例（%）" inputmode="numeric" />
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <label v-for="k in periodKeys" :key="k" class="flex items-center gap-3 text-sm">
            <span class="w-16 shrink-0 text-xs font-medium text-muted">{{ periods[k] }}</span>
            <input v-model="form.rollout[k]" inputmode="decimal" class="neu-input min-w-0 flex-1 tabular" />
          </label>
        </div>
      </fieldset>
    </div>
  </ChangeDialog>
  <ChangeDialog v-if="op" v-model:open="opOpen" :title="op.title" :request="op.request" confirm-only />
</template>

<style scoped>
.neu-card {
  background-color: var(--color-surface);
  border: none;
  border-radius: var(--radius-card);
  box-shadow: var(--shadow-extruded);
}

.neu-well {
  background-color: var(--color-surface);
  border: none;
  border-radius: var(--radius-input);
  box-shadow: var(--shadow-inset);
}

.neu-pill-recessed {
  background-color: var(--color-surface);
  border: none;
  border-radius: var(--radius-pill);
  box-shadow: var(--shadow-pressed);
  padding: 6px 14px;
}

.neu-dot-idle {
  background-color: var(--color-surface);
  box-shadow: var(--shadow-pressed);
}

.neu-select-trigger {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  min-height: 44px;
  padding: 8px 14px;
  border: none;
  border-radius: var(--radius-button);
  background-color: var(--color-surface);
  color: var(--color-ink);
  transition: box-shadow 200ms ease-out, color 200ms ease-out;
}

.neu-select-trigger:hover {
  color: var(--color-blurple);
  box-shadow: var(--shadow-hover);
}

.neu-select-trigger:active,
.neu-select-trigger.is-selected {
  color: var(--color-blurple);
  box-shadow: var(--shadow-pressed);
}

.neu-select-trigger:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-input,
.neu-select {
  min-height: 44px;
  border: none;
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  color: var(--color-ink);
  font-size: 14px;
  padding: 10px 16px;
  box-shadow: var(--shadow-inset);
  transition: box-shadow 200ms ease-out;
}

.neu-select {
  width: 100%;
  appearance: none;
  padding-right: 40px;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='%233d4451' stroke-width='1.75' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 14px center;
  background-size: 16px 16px;
}

.neu-input:focus,
.neu-select:focus {
  box-shadow: var(--shadow-inset), 0 0 0 2px rgb(109 93 252 / 0.3);
  outline: none;
}

.neu-input:focus-visible,
.neu-select:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-toggle {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  min-height: 44px;
  cursor: pointer;
  user-select: none;
}

.neu-toggle-track {
  position: relative;
  display: inline-flex;
  align-items: center;
  width: 56px;
  height: 32px;
  padding: 4px;
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-inset);
  transition: box-shadow 200ms ease-out;
}

.neu-toggle-knob {
  width: 24px;
  height: 24px;
  border-radius: var(--radius-pill);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-hover);
  transform: translateX(0);
  transition: transform 200ms ease-out, background-color 200ms ease-out, box-shadow 200ms ease-out;
}

.neu-toggle-input:checked + .neu-toggle-track .neu-toggle-knob {
  transform: translateX(24px);
  background-color: var(--color-blurple);
  box-shadow: 4px 4px 8px #b8bcc2, -2px -2px 6px #ffffff;
}

.neu-toggle-input:focus-visible + .neu-toggle-track {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

@media (prefers-reduced-motion: reduce) {
  .neu-select-trigger,
  .neu-input,
  .neu-select,
  .neu-toggle-track,
  .neu-toggle-knob {
    transition: none;
  }
}
</style>
