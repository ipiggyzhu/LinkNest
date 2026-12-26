<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useInfiniteQuery, useQuery } from '@tanstack/vue-query'
import { api, errorText, fmt, type List, type Order, type OrderDetail } from '@linknest/api'
import { Alert, Badge, Button, Card, Empty, Field, LoadState, Section } from '@linknest/ui'
import ChangeDialog from '../components/ChangeDialog.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import { cents } from '../lib/change'
import { commissionStates, entries, orderKinds, orderStatuses } from '../lib/labels'

const route = useRoute()
const router = useRouter()
const filters = [
  { value: '', label: '全部' },
  { value: 'paid', label: '已支付' },
  { value: 'pending', label: '待支付' },
  { value: 'refunding', label: '退款审批中' },
  { value: 'refunded', label: '已退款' },
  { value: 'cancelled', label: '已取消' },
]
const filter = computed(() => (typeof route.query.status === 'string' ? route.query.status : ''))
const q = computed(() => (typeof route.query.q === 'string' ? route.query.q : ''))
const search = ref(q.value)
watch(q, (v) => (search.value = v))
const selected = computed(() => (typeof route.query.id === 'string' ? route.query.id : ''))

function setQuery(patch: Record<string, string | undefined>) {
  const next: Record<string, string> = {}
  for (const [k, v] of Object.entries({ ...route.query, ...patch })) if (typeof v === 'string' && v) next[k] = v
  router.replace({ query: next })
}

const list = useInfiniteQuery({
  queryKey: ['orders', filter, q],
  queryFn: ({ pageParam }) => api.get<List<Order>>('/api/v1/orders', { query: { status: filter.value, q: q.value, cursor: pageParam || undefined, limit: 50 } }),
  initialPageParam: 0,
  getNextPageParam: (last) => last.next_cursor ?? undefined,
})
const orders = computed(() => list.data.value?.pages.flatMap((p) => p.items) ?? [])
const detail = useQuery({
  queryKey: ['order', selected],
  queryFn: () => api.get<OrderDetail>('/api/v1/orders/{id}', { params: { id: selected.value } }),
  enabled: computed(() => !!selected.value),
})
const o = computed(() => detail.data.value?.order)
const statusOf = (x: Order) => (x.refund_pending ? 'refunding' : x.status)

// 退款
const refundOpen = ref(false)
const refund = ref({ amount: '', days: '', expireNow: false, keepBalance: false, reason: '' })
function openRefund() {
  refund.value = { amount: '', days: '', expireNow: false, keepBalance: false, reason: '' }
  refundOpen.value = true
}
function refundRequest() {
  const body: Record<string, unknown> = { reason: refund.value.reason.trim() }
  const amount = cents(refund.value.amount)
  if (amount !== undefined) body.amount = amount
  if (refund.value.days.trim()) body.deduct_days = Number(refund.value.days)
  if (refund.value.expireNow) body.expire_now = true
  if (refund.value.keepBalance) body.keep_balance = true
  return { method: 'post' as const, path: '/api/v1/orders/{id}:refund', params: { id: o.value!.trade_no }, body }
}

// 手动确认收款
const paidOpen = ref(false)
const paid = ref({ gateway: '', note: '' })
const paidRequest = () => ({ method: 'post' as const, path: '/api/v1/orders/{id}:mark-paid', params: { id: o.value!.trade_no },
  body: { gateway_trade_no: paid.value.gateway.trim(), note: paid.value.note.trim() } })

const cancelOpen = ref(false)
const cancelRequest = () => ({ method: 'post' as const, path: '/api/v1/orders/{id}:cancel', params: { id: o.value!.trade_no } })
</script>

<template>
  <div class="flex min-w-0 flex-col gap-8">
    <PageHeader title="订单" lead="用户自助下单、支付回调验签后自动开通。退款和手动确认收款是敏感操作，需要审批。" />

    <section aria-label="搜索与筛选" class="neu-card flex min-w-0 flex-col gap-6 p-6 sm:p-8">
      <form role="search" class="flex flex-col items-stretch gap-4 sm:flex-row sm:items-center" @submit.prevent="setQuery({ q: search.trim(), id: undefined })">
        <label class="sr-only" for="order-q">搜索</label>
        <div class="relative min-w-0 flex-1">
          <svg
            aria-hidden="true"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.75"
            stroke-linecap="round"
            stroke-linejoin="round"
            class="pointer-events-none absolute top-1/2 left-4 h-4 w-4 -translate-y-1/2 text-muted"
          >
            <circle cx="11" cy="11" r="7" />
            <path d="m20 20-3.5-3.5" />
          </svg>
          <input
            id="order-q"
            v-model="search"
            type="search"
            placeholder="搜索订单号或邮箱"
            class="neu-input w-full pl-11 pr-4"
          />
        </div>
        <Button type="submit" variant="primary" class="min-h-[44px] shrink-0">搜索</Button>
      </form>

      <div role="tablist" aria-label="按状态筛选" class="neu-seg-track">
        <button
          v-for="f in filters"
          :key="f.value"
          role="tab"
          type="button"
          :aria-selected="filter === f.value"
          class="neu-seg-tab"
          @click="setQuery({ status: f.value, id: undefined })"
        >
          {{ f.label }}
        </button>
      </div>
    </section>

    <div class="grid grid-cols-1 items-start gap-8 xl:grid-cols-12">
      <section
        aria-label="订单列表区域"
        :class="['neu-card flex min-w-0 flex-col gap-6 p-6 sm:p-8', selected ? 'xl:col-span-7' : 'xl:col-span-12']"
      >
        <div class="flex flex-wrap items-center justify-between gap-4">
          <h2 class="text-lg font-medium text-ink">订单列表</h2>
          <span v-if="!list.isPending.value && !list.error.value" class="neu-pill-recessed text-xs font-medium text-muted tabular whitespace-nowrap">
            已加载 {{ fmt.num(orders.length) }} 笔
          </span>
        </div>

        <LoadState :loading="list.isPending.value" :error="list.error.value" :message="list.error.value ? errorText(list.error.value) : undefined" @retry="list.refetch()">
          <div class="flex min-w-0 flex-col gap-6">
            <Table :min-width="680" label="订单列表">
              <thead>
                <tr>
                  <th>订单</th>
                  <th>用户</th>
                  <th>套餐</th>
                  <th class="!text-right">实付</th>
                  <th>状态</th>
                  <th class="!text-right">下单时间</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="x in orders"
                  :key="x.id"
                  class="cursor-pointer"
                  @click="setQuery({ id: x.trade_no })"
                >
                  <td>
                    <button
                      type="button"
                      :class="['neu-select-trigger font-mono text-xs sm:text-sm tabular whitespace-nowrap', x.trade_no === selected && 'is-selected']"
                      :aria-pressed="x.trade_no === selected"
                      @click.stop="setQuery({ id: x.trade_no })"
                    >
                      <span :class="['h-2 w-2 shrink-0 rounded-full', x.trade_no === selected ? 'bg-blurple' : 'neu-dot-idle']" aria-hidden="true" />
                      <span>{{ x.trade_no }}</span>
                    </button>
                  </td>
                  <td class="break-all text-ink">{{ fmt.maskEmail(x.email ?? '') }}</td>
                  <td class="whitespace-nowrap">
                    <span class="text-ink">{{ x.plan_name }}</span>
                    <span class="ml-1.5 text-xs text-muted">{{ x.period_name }}</span>
                  </td>
                  <td class="whitespace-nowrap text-right font-medium text-ink tabular">{{ fmt.money(x.total) }}</td>
                  <td class="whitespace-nowrap">
                    <Badge :tone="orderStatuses[statusOf(x)]?.tone">{{ orderStatuses[statusOf(x)]?.label }}</Badge>
                  </td>
                  <td class="whitespace-nowrap text-right text-muted tabular">{{ fmt.dateTime(x.created_at) }}</td>
                </tr>
                <tr v-if="orders.length === 0">
                  <td colspan="6"><Empty title="没有订单">用户在用户侧下单后出现在这里。</Empty></td>
                </tr>
              </tbody>
            </Table>
            <Button v-if="list.hasNextPage.value" class="min-h-[44px] self-center" :loading="list.isFetchingNextPage.value" @click="list.fetchNextPage()">加载更多</Button>
          </div>
        </LoadState>
      </section>

      <Card
        v-if="selected"
        as="section"
        aria-labelledby="order-h"
        class="neu-card flex min-w-0 flex-col gap-6 p-6 sm:p-8 xl:col-span-5"
      >
        <LoadState :loading="detail.isPending.value" :error="detail.error.value" :message="detail.error.value ? errorText(detail.error.value) : undefined" @retry="detail.refetch()">
          <div v-if="o && detail.data.value" class="flex min-w-0 flex-col gap-6">
            <div class="flex flex-col gap-2">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <h2 id="order-h" class="min-w-0 break-all font-mono text-base font-semibold text-ink tabular">{{ o.trade_no }}</h2>
                <Badge :tone="orderStatuses[statusOf(o)]?.tone">{{ orderStatuses[statusOf(o)]?.label }}</Badge>
              </div>
              <p class="text-xs text-muted tabular">
                <RouterLink :to="{ name: 'users', query: { id: String(o.user_id) } }" class="font-medium text-blurple">{{ detail.data.value.user.email }}</RouterLink>，{{ orderKinds[o.kind] }}，{{ fmt.dateTime(o.created_at) }} 下单
              </p>
            </div>

            <Alert v-if="o.refund_pending" tone="warn">
              退款正在等待审批。<RouterLink v-if="o.refund_approval_id" :to="{ name: 'approval', params: { id: o.refund_approval_id } }" class="font-medium text-blurple">去审批</RouterLink>
            </Alert>

            <div class="neu-well flex flex-col gap-4 p-5">
              <span class="text-xs font-medium tracking-[0.08em] text-muted">费用明细</span>
              <dl class="grid grid-cols-[minmax(76px,auto)_1fr] gap-x-6 gap-y-2.5 text-sm">
                <dt class="text-muted">套餐</dt>
                <dd class="min-w-0 text-ink">{{ o.plan_name }}，{{ o.period_name }}</dd>
                <dt class="text-muted">原价</dt>
                <dd class="min-w-0 text-ink tabular whitespace-nowrap">{{ fmt.money(o.amount) }}</dd>
                <dt class="text-muted">优惠</dt>
                <dd class="min-w-0 text-ink tabular">
                  <span class="whitespace-nowrap">{{ fmt.money(o.discount) }}</span><template v-if="detail.data.value.coupon">（<span class="font-mono text-xs">{{ detail.data.value.coupon.code }}</span>）</template>
                </dd>
                <dt class="text-muted">余额抵扣</dt>
                <dd class="min-w-0 text-ink tabular whitespace-nowrap">{{ fmt.money(o.balance_used) }}</dd>
                <dt class="font-medium text-ink">实付</dt>
                <dd class="min-w-0 text-lg font-semibold text-ink tabular whitespace-nowrap">{{ fmt.money(o.total) }}</dd>
              </dl>
            </div>

            <div class="neu-well flex flex-col gap-4 p-5">
              <span class="text-xs font-medium tracking-[0.08em] text-muted">支付与开通</span>
              <dl class="grid grid-cols-[minmax(76px,auto)_1fr] gap-x-6 gap-y-2.5 text-sm">
                <dt class="text-muted">支付</dt>
                <dd class="min-w-0 break-words text-ink">
                  {{ o.method || '—' }}<template v-if="o.gateway_trade_no">，流水 <span class="break-all font-mono text-xs tabular">{{ o.gateway_trade_no }}</span></template>
                </dd>
                <dt class="text-muted">支付时间</dt>
                <dd class="min-w-0 text-ink tabular whitespace-nowrap">{{ fmt.dateTime(o.paid_at) }}</dd>
                <dt class="text-muted">顺延</dt>
                <dd class="min-w-0 text-ink tabular">
                  {{ o.days }} 天；用户现在 {{ detail.data.value.user.expires_at ? fmt.date(detail.data.value.user.expires_at) + ' 到期' : '长期有效' }}
                </dd>
                <template v-if="o.status === 'refunded'">
                  <dt class="text-coral">退款</dt>
                  <dd class="min-w-0 text-ink tabular">
                    {{ fmt.money(o.refund_amount) }}，扣回 {{ o.refund_days }} 天，{{ fmt.dateTime(o.refunded_at) }}
                  </dd>
                </template>
                <template v-if="detail.data.value.commission">
                  <dt class="text-muted">返佣</dt>
                  <dd class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 text-ink tabular">
                    <span class="whitespace-nowrap">{{ fmt.money(detail.data.value.commission.amount) }}</span>
                    <Badge :tone="commissionStates[detail.data.value.commission.status]?.tone">{{ commissionStates[detail.data.value.commission.status]?.label }}</Badge>
                    <span v-if="detail.data.value.commission.reason" class="text-xs text-muted">{{ detail.data.value.commission.reason }}</span>
                  </dd>
                </template>
                <template v-if="o.note">
                  <dt class="text-muted">备注</dt>
                  <dd class="min-w-0 break-words text-ink">{{ o.note }}</dd>
                </template>
                <dt class="text-muted">来源</dt>
                <dd class="min-w-0 text-ink">{{ { portal: '用户侧', admin: 'Admin', xboard: 'Xboard 迁移' }[o.source] }}</dd>
              </dl>
            </div>

            <div
              v-if="(o.status === 'paid' && !o.refund_pending) || o.status === 'pending' || o.status === 'cancelled'"
              class="flex flex-wrap gap-3"
            >
              <Button v-if="o.status === 'paid' && !o.refund_pending" variant="danger" class="min-h-[44px]" @click="openRefund">退款</Button>
              <Button v-if="o.status === 'pending' || o.status === 'cancelled'" class="min-h-[44px]" @click="paidOpen = true">确认已收款</Button>
              <Button v-if="o.status === 'pending'" class="min-h-[44px]" @click="cancelOpen = true">取消订单</Button>
            </div>

            <Section v-if="detail.data.value.callbacks.length" title="支付回调">
              <ul class="flex flex-col gap-3 text-xs">
                <li v-for="cb in detail.data.value.callbacks" :key="cb.id" class="neu-well flex flex-wrap items-center gap-x-3 gap-y-1.5 p-3.5">
                  <span class="shrink-0 text-muted tabular whitespace-nowrap">{{ fmt.dateTime(cb.received_at) }}</span>
                  <Badge :tone="cb.verified ? 'ok' : 'bad'">{{ cb.verified ? '验签通过' : '验签失败' }}</Badge>
                  <span class="min-w-0 break-words text-ink">{{ cb.result }}</span>
                </li>
              </ul>
            </Section>

            <Section title="记录">
              <ul class="flex flex-col gap-3 text-xs">
                <li v-for="a in detail.data.value.audit" :key="a.id" class="neu-well flex flex-col gap-1 p-3.5 sm:flex-row sm:items-baseline sm:gap-3">
                  <span class="shrink-0 text-muted tabular whitespace-nowrap">{{ fmt.dateTime(a.at) }}</span>
                  <span class="min-w-0 break-words text-ink">{{ a.detail?.summary ?? a.action }}，来自 {{ entries[a.entry] ?? a.entry }}</span>
                </li>
                <li v-if="detail.data.value.audit.length === 0" class="neu-well p-3.5 text-muted">没有记录</li>
              </ul>
            </Section>
          </div>
        </LoadState>
      </Card>
    </div>
  </div>

  <ChangeDialog
    v-if="o"
    v-model:open="refundOpen"
    title="退款"
    description="默认退实付全额、扣回这笔订单顺延的天数、退回抵扣的余额，并撤销返佣。资金需要在支付平台原路退回。"
    :request="refundRequest"
  >
    <Field v-model="refund.amount" label="退款金额（元）" :placeholder="fmt.money(o.total)" hint="留空退实付全额" inputmode="numeric" />
    <Field v-model="refund.days" label="扣回天数" :placeholder="String(o.days)" hint="留空扣回这笔订单顺延的天数" inputmode="numeric" />
    <label class="neu-toggle">
      <input v-model="refund.expireNow" type="checkbox" class="neu-toggle-input sr-only" />
      <span class="neu-toggle-track" aria-hidden="true">
        <span class="neu-toggle-knob" />
      </span>
      <span class="text-sm font-medium text-ink">订阅立即到期</span>
    </label>
    <label class="neu-toggle">
      <input v-model="refund.keepBalance" type="checkbox" class="neu-toggle-input sr-only" />
      <span class="neu-toggle-track" aria-hidden="true">
        <span class="neu-toggle-knob" />
      </span>
      <span class="text-sm font-medium text-ink">不退回下单时抵扣的余额</span>
    </label>
    <Field v-model="refund.reason" label="原因" placeholder="例如：用户申请，节点长期不可用" />
  </ChangeDialog>
  <ChangeDialog v-if="o" v-model:open="paidOpen" title="确认已收款" description="支付回调丢失时使用：先在支付平台核对确实到账，再按订单开通。" :request="paidRequest">
    <Field v-model="paid.gateway" label="支付平台流水号" />
    <Field v-model="paid.note" label="备注" />
  </ChangeDialog>
  <ChangeDialog v-if="o" v-model:open="cancelOpen" title="取消订单" :request="cancelRequest" confirm-only />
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

.neu-input {
  min-height: 44px;
  border: none;
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  color: var(--color-ink);
  font-size: 14px;
  padding-top: 10px;
  padding-bottom: 10px;
  box-shadow: var(--shadow-inset);
  transition: box-shadow 200ms ease-out;
}

.neu-input::placeholder {
  color: var(--color-muted);
}

.neu-input:focus {
  box-shadow: var(--shadow-inset), 0 0 0 2px rgb(109 93 252 / 0.3);
  outline: none;
}

.neu-input:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-seg-track {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 8px;
  border-radius: var(--radius-card);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-inset);
}

.neu-seg-tab {
  min-height: 44px;
  padding: 0 18px;
  border: none;
  border-radius: var(--radius-button);
  background-color: var(--color-surface);
  color: var(--color-muted);
  font-size: 14px;
  font-weight: 500;
  white-space: nowrap;
  cursor: pointer;
  transition: box-shadow 200ms ease-out, color 200ms ease-out;
}

.neu-seg-tab:hover {
  color: var(--color-ink);
  box-shadow: var(--shadow-hover);
}

.neu-seg-tab:active {
  box-shadow: var(--shadow-pressed);
}

.neu-seg-tab[aria-selected='true'] {
  color: var(--color-blurple);
  box-shadow: var(--shadow-extruded);
}

.neu-seg-tab[aria-selected='true']:hover {
  box-shadow: var(--shadow-hover);
}

.neu-seg-tab[aria-selected='true']:active {
  box-shadow: var(--shadow-pressed);
}

.neu-seg-tab:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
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
  .neu-input,
  .neu-seg-tab,
  .neu-select-trigger,
  .neu-toggle-track,
  .neu-toggle-knob {
    transition: none;
  }
}
</style>
