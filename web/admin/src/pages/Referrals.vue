<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { usePageQuery } from '@linknest/ui'
import { api, errorText, fmt, type Commission, type ReferralRules } from '@linknest/api'
import { Badge, Button, Card, Empty, Field, LoadState, Section } from '@linknest/ui'
import ChangeDialog from '../components/ChangeDialog.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import type { ChangeRequest } from '../lib/change'
import { commissionStates } from '../lib/labels'

const route = useRoute()
const router = useRouter()
const filters = [
  { value: '', label: '全部' },
  { value: 'frozen', label: '已冻结' },
  { value: 'pending', label: '待入账' },
  { value: 'settled', label: '已入账' },
  { value: 'cancelled', label: '已作废' },
]
const filter = computed(() => (typeof route.query.status === 'string' ? route.query.status : ''))
const rules = usePageQuery({ queryKey: ['referral', 'rules'], queryFn: () => api.get<ReferralRules>('/api/v1/referrals/settings') })
const list = usePageQuery({
  queryKey: ['referrals', filter],
  queryFn: () => api.get<{ items: Commission[]; totals: { pending: number; frozen: number; settled: number } }>('/api/v1/referrals', { query: { status: filter.value } }),
})

const editOpen = ref(false)
const form = ref({ enabled: false, rate: '', wait: '', first: false, subnet: '' })
function openEdit() {
  const r = rules.data.value
  if (!r) return
  form.value = { enabled: r.enabled, rate: String(r.rate_percent), wait: String(r.wait_days), first: r.first_order_only, subnet: String(r.subnet_limit) }
  editOpen.value = true
}
const editRequest = (): ChangeRequest => ({
  method: 'put', path: '/api/v1/referrals/settings',
  body: { enabled: form.value.enabled, rate_percent: Number(form.value.rate), wait_days: Number(form.value.wait), first_order_only: form.value.first, subnet_limit: Number(form.value.subnet) },
})

const releaseOpen = ref(false)
const releasing = ref<Commission>()
function release(c: Commission) {
  releasing.value = c
  releaseOpen.value = true
}
const releaseRequest = (): ChangeRequest => ({ method: 'post', path: '/api/v1/referrals/{id}:release', params: { id: releasing.value!.inviter_id }, body: { commission: releasing.value!.id } })
</script>

<template>
  <div class="flex min-w-0 flex-col gap-8 sm:gap-10">
    <PageHeader title="邀请返佣" lead="被邀请人付款后返佣先待入账，等待期内没有退款才入账到邀请人余额，续费时抵扣。命中风控的自动冻结，解冻和改规则都要审批。" />

    <Section v-if="list.data.value" title="汇总">
      <dl class="grid grid-cols-1 gap-8 sm:grid-cols-[repeat(auto-fit,minmax(230px,1fr))]">
        <Card class="flex flex-col gap-3 p-6 sm:p-8">
          <dt class="text-xs font-medium tracking-[0.08em] text-muted">待入账</dt>
          <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.money(list.data.value.totals.pending) }}</dd>
        </Card>
        <Card class="flex flex-col gap-3 p-6 sm:p-8">
          <dt class="flex items-center gap-2 text-xs font-medium tracking-[0.08em] text-muted">
            <span class="neu-dot bg-coral" aria-hidden="true" />
            已冻结
          </dt>
          <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.money(list.data.value.totals.frozen) }}</dd>
        </Card>
        <Card class="flex flex-col gap-3 p-6 sm:p-8">
          <dt class="flex items-center gap-2 text-xs font-medium tracking-[0.08em] text-muted">
            <span class="neu-dot bg-mint" aria-hidden="true" />
            已入账
          </dt>
          <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.money(list.data.value.totals.settled) }}</dd>
        </Card>
      </dl>
    </Section>

    <Section title="规则">
      <template #action>
        <Button variant="primary" size="sm" :disabled="!rules.data.value" @click="openEdit">修改</Button>
      </template>
      <LoadState :loading="rules.isPending.value" :error="rules.error.value" @retry="rules.refetch()">
        <Card v-if="rules.data.value" as="dl" class="grid grid-cols-1 gap-x-8 gap-y-6 p-6 sm:grid-cols-2 sm:p-8 lg:grid-cols-3">
          <div class="flex flex-col gap-2">
            <dt class="text-xs font-medium tracking-[0.08em] text-muted">返佣</dt>
            <dd><Badge :tone="rules.data.value.enabled ? 'ok' : 'neutral'">{{ rules.data.value.enabled ? '开启' : '关闭' }}</Badge></dd>
          </div>
          <div class="flex flex-col gap-2">
            <dt class="text-xs font-medium tracking-[0.08em] text-muted">比例</dt>
            <dd class="text-base font-medium text-ink tabular">实付金额的 {{ rules.data.value.rate_percent }}%</dd>
          </div>
          <div class="flex flex-col gap-2">
            <dt class="text-xs font-medium tracking-[0.08em] text-muted">入账</dt>
            <dd class="text-base font-medium text-ink tabular">{{ rules.data.value.wait_days }} 天内没有退款</dd>
          </div>
          <div class="flex flex-col gap-2">
            <dt class="text-xs font-medium tracking-[0.08em] text-muted">只返首单</dt>
            <dd class="text-base font-medium text-ink">{{ rules.data.value.first_order_only ? '是' : '否' }}</dd>
          </div>
          <div class="flex flex-col gap-2 sm:col-span-2">
            <dt class="text-xs font-medium tracking-[0.08em] text-muted">风控</dt>
            <dd class="text-base font-medium text-ink tabular">{{ rules.data.value.subnet_limit ? `24 小时内同网段被邀请人超过 ${rules.data.value.subnet_limit} 个时冻结` : '不检查' }}</dd>
          </div>
        </Card>
      </LoadState>
    </Section>

    <Section class="min-w-0" title="返佣明细">
      <div class="flex flex-col gap-8">
        <div role="tablist" aria-label="按状态筛选" class="neu-tablist">
          <button
            v-for="f in filters"
            :key="f.value"
            role="tab"
            type="button"
            :aria-selected="filter === f.value"
            class="neu-tab"
            @click="router.replace({ query: { status: f.value } })"
          >
            {{ f.label }}
          </button>
        </div>

        <LoadState :loading="list.isPending.value" :error="list.error.value" :message="list.error.value ? errorText(list.error.value) : undefined" @retry="list.refetch()">
          <Table :min-width="780" label="返佣明细">
            <thead>
              <tr>
                <th>邀请人</th>
                <th>被邀请人</th>
                <th>订单</th>
                <th class="!text-right">金额</th>
                <th>状态</th>
                <th>说明</th>
                <th />
              </tr>
            </thead>
            <tbody>
              <tr v-for="c in list.data.value?.items ?? []" :key="c.id">
                <td class="break-all"><RouterLink :to="{ name: 'users', query: { id: String(c.inviter_id) } }">{{ fmt.maskEmail(c.inviter_email) }}</RouterLink></td>
                <td class="break-all">{{ c.invitee_email ? fmt.maskEmail(c.invitee_email) : '已删除' }}</td>
                <td class="whitespace-nowrap"><RouterLink :to="{ name: 'orders', query: { id: c.trade_no } }" class="font-mono text-xs tabular">{{ c.trade_no }}</RouterLink></td>
                <td class="whitespace-nowrap text-right font-medium tabular">{{ fmt.money(c.amount) }}</td>
                <td class="whitespace-nowrap"><Badge :tone="commissionStates[c.status]?.tone">{{ commissionStates[c.status]?.label }}</Badge></td>
                <td class="text-xs text-muted">{{ c.reason || (c.status === 'pending' ? `${fmt.date(c.release_at)} 入账` : '') }}</td>
                <td class="whitespace-nowrap text-right"><Button v-if="c.status === 'frozen'" size="sm" @click="release(c)">解冻</Button></td>
              </tr>
              <tr v-if="(list.data.value?.items ?? []).length === 0"><td colspan="7"><Empty title="没有返佣记录" /></td></tr>
            </tbody>
          </Table>
        </LoadState>
      </div>
    </Section>

    <ChangeDialog v-model:open="editOpen" title="修改返佣规则" description="只影响之后产生的返佣。涉及钱，需要审批。" :request="editRequest">
      <div class="flex flex-col gap-5">
        <label class="neu-toggle-row">
          <span class="text-sm font-medium text-ink">开启邀请返佣</span>
          <span class="inline-flex items-center">
            <input v-model="form.enabled" type="checkbox" class="neu-toggle-input sr-only" />
            <span class="neu-toggle-track" aria-hidden="true"><span class="neu-toggle-knob" /></span>
          </span>
        </label>
        <Field v-model="form.rate" label="返佣比例（%）" inputmode="numeric" />
        <Field v-model="form.wait" label="入账等待天数" hint="这么多天内没有退款才入账" inputmode="numeric" />
        <label class="neu-toggle-row">
          <span class="text-sm font-medium text-ink">只对被邀请人的首单返佣</span>
          <span class="inline-flex items-center">
            <input v-model="form.first" type="checkbox" class="neu-toggle-input sr-only" />
            <span class="neu-toggle-track" aria-hidden="true"><span class="neu-toggle-knob" /></span>
          </span>
        </label>
        <Field v-model="form.subnet" label="同网段冻结阈值" hint="24 小时内同一网段的被邀请人超过这个数时自动冻结，0 不检查" inputmode="numeric" />
      </div>
    </ChangeDialog>
    <ChangeDialog v-if="releasing" v-model:open="releaseOpen" :title="`解冻返佣 ${fmt.money(releasing.amount)}`" :request="releaseRequest" confirm-only />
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

.neu-toggle-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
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
  flex-shrink: 0;
  padding: 4px;
  border-radius: 16px;
  background: var(--color-surface);
  box-shadow: var(--shadow-inset);
  transition: box-shadow 200ms ease-out;
}

.neu-toggle-knob {
  width: 24px;
  height: 24px;
  border-radius: 999px;
  background: var(--color-surface);
  box-shadow: var(--shadow-extruded);
  transform: translateX(0);
  transition: transform 200ms ease-out, background-color 200ms ease-out, box-shadow 200ms ease-out;
}

.neu-toggle-input:checked + .neu-toggle-track .neu-toggle-knob {
  transform: translateX(24px);
  background: var(--color-blurple);
  box-shadow: var(--shadow-hover);
}

.neu-toggle-input:focus-visible + .neu-toggle-track {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

@media (prefers-reduced-motion: reduce) {
  .neu-tab,
  .neu-toggle-track,
  .neu-toggle-knob {
    transition: none;
  }
}
</style>
