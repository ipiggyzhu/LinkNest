<script setup lang="ts">
import { computed, ref } from 'vue'
import { usePageQuery } from '@linknest/ui'
import { api, errorText, fmt, type Coupon, type List, type Plan } from '@linknest/api'
import { Badge, Button, Empty, Field, LoadState } from '@linknest/ui'
import ChangeDialog from '../components/ChangeDialog.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import { cents, periodKeys, type ChangeRequest } from '../lib/change'
import { couponStates, periods } from '../lib/labels'

const list = usePageQuery({ queryKey: ['coupons'], queryFn: () => api.get<List<Coupon>>('/api/v1/coupons') })
const plans = usePageQuery({ queryKey: ['plans'], queryFn: () => api.get<List<Plan>>('/api/v1/plans') })
const coupons = computed(() => list.data.value?.items ?? [])
const enabledCount = computed(() => coupons.value.filter((c) => c.enabled).length)
const disabledCount = computed(() => coupons.value.filter((c) => !c.enabled).length)
const totalUsed = computed(() => coupons.value.reduce((s, c) => s + c.used, 0))
const planName = (id: number) => plans.data.value?.items.find((p) => p.id === id)?.name ?? `#${id}`

function value(c: Coupon) {
  return c.kind === 'percent' ? `减 ${c.value}%` : `减 ${fmt.money(c.value)}`
}
function scope(c: Coupon) {
  const p = c.plan_ids.length ? c.plan_ids.map(planName).join('、') : '全部套餐'
  const d = c.periods.length ? c.periods.map((x) => periods[x] ?? x).join('、') : '全部周期'
  return `${p}，${d}`
}

const empty = () => ({ code: '', name: '', kind: 'amount' as 'amount' | 'percent', value: '', plans: [] as string[], periods: [] as string[], maxUses: '', perUser: '1', starts: '', ends: '' })
const form = ref(empty())
const editing = ref<Coupon>()
const open = ref(false)
function openCreate() {
  editing.value = undefined
  form.value = empty()
  open.value = true
}
function openEdit(c: Coupon) {
  editing.value = c
  form.value = {
    code: c.code, name: c.name, kind: c.kind, value: c.kind === 'amount' ? String(c.value / 100) : String(c.value),
    plans: c.plan_ids.map((id) => plans.data.value?.items.find((p) => p.id === id)?.code ?? String(id)), periods: [...c.periods],
    maxUses: c.max_uses ? String(c.max_uses) : '', perUser: c.per_user ? String(c.per_user) : '',
    starts: c.starts_at ? fmt.date(c.starts_at) : '', ends: c.ends_at ? fmt.date(c.ends_at) : '',
  }
  open.value = true
}
function toTime(v: string) {
  return v ? new Date(v + 'T00:00:00').toISOString() : undefined
}
function request(): ChangeRequest {
  const f = form.value
  const body: Record<string, unknown> = {
    name: f.name.trim(), kind: f.kind, value: f.kind === 'amount' ? cents(f.value) : Number(f.value), plans: f.plans, periods: f.periods,
    max_uses: Number(f.maxUses || 0), per_user: Number(f.perUser || 0),
  }
  if (f.starts) body.starts_at = toTime(f.starts)
  if (f.ends) body.ends_at = toTime(f.ends)
  if (editing.value) return { method: 'patch', path: '/api/v1/coupons/{id}', params: { id: editing.value.code }, body }
  return { method: 'post', path: '/api/v1/coupons', body: { ...body, code: f.code.trim() } }
}

const toggleOpen = ref(false)
const toggling = ref<Coupon>()
function toggle(c: Coupon) {
  toggling.value = c
  toggleOpen.value = true
}
const toggleRequest = (): ChangeRequest => ({ method: 'patch', path: '/api/v1/coupons/{id}', params: { id: toggling.value!.code }, body: { enabled: !toggling.value!.enabled } })
</script>

<template>
  <div class="flex min-w-0 flex-col gap-8">
    <PageHeader title="优惠券" lead="发券、改券涉及钱，需要审批；只停用一张券不需要。">
      <Button variant="primary" class="min-h-[44px]" @click="openCreate">新建优惠券</Button>
    </PageHeader>

    <LoadState :loading="list.isPending.value" :error="list.error.value" :message="list.error.value ? errorText(list.error.value) : undefined" @retry="list.refetch()">
      <div class="flex min-w-0 flex-col gap-8">
        <section aria-label="优惠券概览" class="grid grid-cols-1 gap-8 sm:grid-cols-3">
          <div class="neu-card flex min-w-0 flex-col gap-2 p-6">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">优惠券总数</span>
            <p class="text-2xl font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(coupons.length) }}</p>
            <p class="flex items-center gap-2 text-xs text-muted">
              <span :class="['h-2 w-2 shrink-0 rounded-full', enabledCount > 0 ? 'bg-mint' : 'neu-dot-idle']" aria-hidden="true" />
              <span class="tabular whitespace-nowrap">启用中 {{ fmt.num(enabledCount) }} 张</span>
            </p>
          </div>
          <div class="neu-card flex min-w-0 flex-col gap-2 p-6">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">累计使用</span>
            <p class="text-2xl font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(totalUsed) }}</p>
            <p class="text-xs text-muted">全部优惠码核销次数</p>
          </div>
          <div class="neu-card flex min-w-0 flex-col gap-2 p-6">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">已停用</span>
            <p class="text-2xl font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(disabledCount) }}</p>
            <p class="text-xs text-muted">{{ disabledCount > 0 ? '停用券可随时重新启用' : '所有优惠券均处于启用状态' }}</p>
          </div>
        </section>

        <section aria-label="优惠券列表区域" class="neu-card flex min-w-0 flex-col gap-6 p-6 sm:p-8">
          <div class="flex flex-wrap items-center justify-between gap-4">
            <h2 class="text-lg font-medium text-ink">优惠券列表</h2>
            <span class="neu-pill-recessed text-xs font-medium text-muted tabular whitespace-nowrap">{{ fmt.num(coupons.length) }} 张</span>
          </div>

          <div class="min-w-0">
            <Table :min-width="760" label="优惠券">
              <thead>
                <tr>
                  <th>优惠码</th>
                  <th>优惠</th>
                  <th>适用</th>
                  <th class="!text-right">已用</th>
                  <th>状态</th>
                  <th>截止</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                <tr v-for="c in coupons" :key="c.id">
                  <td>
                    <div class="flex flex-col items-start gap-1">
                      <span class="neu-code-chip font-mono text-sm font-medium text-ink whitespace-nowrap">{{ c.code }}</span>
                      <p class="text-xs text-muted">{{ c.name }}</p>
                    </div>
                  </td>
                  <td class="whitespace-nowrap font-medium text-ink tabular">{{ value(c) }}</td>
                  <td class="text-xs text-ink sm:text-sm">
                    {{ scope(c) }}<template v-if="c.per_user">，每人 <span class="tabular">{{ c.per_user }}</span> 次</template>
                  </td>
                  <td class="whitespace-nowrap text-right tabular">
                    <div class="inline-flex flex-col items-end gap-1.5">
                      <span class="text-ink">{{ c.used }}<template v-if="c.max_uses"> / {{ c.max_uses }}</template></span>
                      <span v-if="c.max_uses" class="neu-meter-track" aria-hidden="true">
                        <span class="neu-meter-fill" :style="{ width: `${Math.min(100, Math.round((c.used / c.max_uses) * 100))}%` }" />
                      </span>
                    </div>
                  </td>
                  <td class="whitespace-nowrap">
                    <Badge :tone="couponStates[c.state]?.tone">{{ couponStates[c.state]?.label }}</Badge>
                  </td>
                  <td class="whitespace-nowrap text-muted tabular">{{ c.ends_at ? fmt.date(c.ends_at) : '不限' }}</td>
                  <td class="whitespace-nowrap text-right">
                    <div class="inline-flex items-center justify-end gap-2">
                      <Button size="sm" variant="ghost" class="min-h-[44px]" @click="openEdit(c)">修改</Button>
                      <Button size="sm" variant="ghost" class="min-h-[44px]" @click="toggle(c)">{{ c.enabled ? '停用' : '启用' }}</Button>
                    </div>
                  </td>
                </tr>
                <tr v-if="coupons.length === 0">
                  <td colspan="7"><Empty title="还没有优惠券">新建后，用户在下单时输入优惠码即可使用。</Empty></td>
                </tr>
              </tbody>
            </Table>
          </div>
        </section>
      </div>
    </LoadState>
  </div>

  <ChangeDialog v-model:open="open" :title="editing ? `修改优惠码 ${editing.code}` : '新建优惠券'" :request="request">
    <Field v-if="!editing" v-model="form.code" label="优惠码" hint="字母、数字、下划线和连字符，3–32 位；用户输入时不区分大小写" required />
    <Field v-model="form.name" label="名称" required />
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-[160px_1fr] sm:items-start">
      <label class="flex flex-col gap-2">
        <span class="text-sm font-medium text-ink">类型</span>
        <select v-model="form.kind" class="neu-select">
          <option value="amount">减金额</option>
          <option value="percent">打折</option>
        </select>
      </label>
      <Field v-model="form.value" :label="form.kind === 'amount' ? '减免金额（元）' : '减免百分比（1–100）'" inputmode="numeric" required />
    </div>

    <div class="neu-well p-4 sm:p-5">
      <fieldset class="flex flex-col gap-3 border-0 p-0">
        <legend class="mb-2 text-sm font-medium text-ink">适用套餐（不选为全部）</legend>
        <div class="flex flex-wrap gap-3">
          <label v-for="p in plans.data.value?.items ?? []" :key="p.id" class="neu-pill-toggle">
            <input v-model="form.plans" type="checkbox" :value="p.code" class="neu-pill-input sr-only" />
            <span class="neu-pill-face">
              <span class="neu-pill-dot" aria-hidden="true" />
              <span>{{ p.name }}</span>
            </span>
          </label>
        </div>
      </fieldset>
    </div>

    <div class="neu-well p-4 sm:p-5">
      <fieldset class="flex flex-col gap-3 border-0 p-0">
        <legend class="mb-2 text-sm font-medium text-ink">适用周期（不选为全部）</legend>
        <div class="flex flex-wrap gap-3">
          <label v-for="k in periodKeys" :key="k" class="neu-pill-toggle">
            <input v-model="form.periods" type="checkbox" :value="k" class="neu-pill-input sr-only" />
            <span class="neu-pill-face">
              <span class="neu-pill-dot" aria-hidden="true" />
              <span>{{ periods[k] }}</span>
            </span>
          </label>
        </div>
      </fieldset>
    </div>

    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
      <Field v-model="form.maxUses" label="总次数" hint="留空不限" inputmode="numeric" />
      <Field v-model="form.perUser" label="每人次数" hint="留空不限" inputmode="numeric" />
      <Field v-model="form.starts" label="开始日期" type="date" />
      <Field v-model="form.ends" label="截止日期" type="date" />
    </div>
  </ChangeDialog>
  <ChangeDialog v-if="toggling" v-model:open="toggleOpen" :title="`${toggling.enabled ? '停用' : '启用'}优惠码 ${toggling.code}`" :request="toggleRequest" confirm-only />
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

.neu-code-chip {
  display: inline-block;
  padding: 4px 12px;
  border-radius: var(--radius-pill);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-pressed);
}

.neu-dot-idle {
  background-color: var(--color-surface);
  box-shadow: var(--shadow-pressed);
}

.neu-meter-track {
  display: block;
  width: 72px;
  height: 6px;
  overflow: hidden;
  border-radius: var(--radius-pill);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-pressed);
}

.neu-meter-fill {
  display: block;
  height: 100%;
  border-radius: var(--radius-pill);
  background-color: var(--color-blurple);
}

.neu-select {
  width: 100%;
  min-height: 44px;
  appearance: none;
  border: none;
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  color: var(--color-ink);
  font-size: 14px;
  padding: 10px 40px 10px 16px;
  box-shadow: var(--shadow-inset);
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='%233d4451' stroke-width='1.75' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 14px center;
  background-size: 16px 16px;
  transition: box-shadow 200ms ease-out;
}

.neu-select:focus {
  box-shadow: var(--shadow-inset), 0 0 0 2px rgb(109 93 252 / 0.3);
  outline: none;
}

.neu-select:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-pill-toggle {
  display: inline-flex;
  cursor: pointer;
  user-select: none;
}

.neu-pill-face {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 44px;
  padding: 0 16px;
  border-radius: var(--radius-button);
  background-color: var(--color-surface);
  color: var(--color-ink);
  font-size: 14px;
  font-weight: 500;
  box-shadow: var(--shadow-extruded);
  transition: box-shadow 200ms ease-out, color 200ms ease-out, transform 200ms ease-out;
}

.neu-pill-dot {
  width: 8px;
  height: 8px;
  border-radius: var(--radius-pill);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-pressed);
  transition: background-color 200ms ease-out, box-shadow 200ms ease-out;
}

.neu-pill-toggle:hover .neu-pill-face {
  box-shadow: var(--shadow-hover);
  transform: translateY(-1px);
}

.neu-pill-toggle:active .neu-pill-face {
  box-shadow: var(--shadow-pressed);
  transform: translateY(0);
}

.neu-pill-input:checked + .neu-pill-face {
  color: var(--color-blurple);
  box-shadow: var(--shadow-pressed);
  transform: translateY(0);
}

.neu-pill-input:checked + .neu-pill-face .neu-pill-dot {
  background-color: var(--color-blurple);
  box-shadow: none;
}

.neu-pill-input:focus-visible + .neu-pill-face {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

@media (prefers-reduced-motion: reduce) {
  .neu-select,
  .neu-pill-face,
  .neu-pill-dot {
    transition: none;
  }

  .neu-pill-toggle:hover .neu-pill-face {
    transform: none;
  }
}
</style>
