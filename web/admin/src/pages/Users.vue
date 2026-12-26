<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useInfiniteQuery, useQuery } from '@tanstack/vue-query'
import { api, errorText, fmt, type List, type Plan, type User, type UserDetail } from '@linknest/api'
import { Badge, Button, Card, Empty, Field, LoadState, Progress, Section } from '@linknest/ui'
import ChangeDialog from '../components/ChangeDialog.vue'
import DestinationRanking from '../components/DestinationRanking.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import type { ChangeRequest } from '../lib/change'
import { entries, userStates } from '../lib/labels'

const route = useRoute()
const router = useRouter()
const filters = [
  { value: '', label: '全部' },
  { value: 'active', label: '使用中' },
  { value: 'expiring', label: '7 天内到期' },
  { value: 'expired', label: '已到期' },
  { value: 'over_quota', label: '超额停用' },
  { value: 'banned', label: '已封禁' },
]
const filter = computed(() => (typeof route.query.state === 'string' ? route.query.state : ''))
const q = computed(() => (typeof route.query.q === 'string' ? route.query.q : ''))
const search = ref(q.value)
watch(q, (v) => (search.value = v))
const selected = computed(() => (typeof route.query.id === 'string' ? route.query.id : ''))
const reveal = ref(false)

function setQuery(patch: Record<string, string | undefined>) {
  const next: Record<string, string> = {}
  for (const [k, v] of Object.entries({ ...route.query, ...patch })) if (typeof v === 'string' && v) next[k] = v
  router.replace({ query: next })
}

const list = useInfiniteQuery({
  queryKey: ['users', filter, q],
  queryFn: ({ pageParam }) =>
    api.get<List<User>>('/api/v1/users', {
      query: {
        q: q.value,
        state: filter.value === 'expiring' ? 'active' : filter.value,
        expiring_within_days: filter.value === 'expiring' ? 7 : undefined,
        cursor: pageParam || undefined,
        limit: 50,
      },
    }),
  initialPageParam: 0,
  getNextPageParam: (last) => last.next_cursor ?? undefined,
})
const users = computed(() => list.data.value?.pages.flatMap((p) => p.items) ?? [])
const detail = useQuery({
  queryKey: ['user', selected],
  queryFn: () => api.get<UserDetail>('/api/v1/users/{id}', { params: { id: selected.value } }),
  enabled: computed(() => !!selected.value),
})
const email = (e: string) => (reveal.value ? e : fmt.maskEmail(e))

// 手动操作：和 linknest user 命令一样走变更计划
const plans = useQuery({ queryKey: ['plans'], queryFn: () => api.get<List<Plan>>('/api/v1/plans') })
type Op = { kind: 'edit' | 'create' | 'confirm'; title: string; description?: string; request: () => ChangeRequest }
const op = ref<Op>()
const opOpen = ref(false)
const edit = ref({ email: '', password: '', plan: '', extend: '', days: '30', transfer: '', devices: '', speed: '' })
function run(o: Op) {
  op.value = o
  opOpen.value = true
}
function openEdit(u: User) {
  edit.value = { email: u.email, password: '', plan: u.plan?.code ?? '', extend: '', days: '', transfer: String(Math.round(u.transfer_bytes / 1073741824)),
    devices: u.device_limit === null ? '' : String(u.device_limit), speed: u.speed_limit_mbps === null ? '' : String(u.speed_limit_mbps) }
  run({
    kind: 'edit', title: '修改用户', description: '续期从当前到期日接着算；换套餐会重置本周期流量。',
    request: () => {
      const e = edit.value
      const body: Record<string, unknown> = {}
      if (e.plan && e.plan !== u.plan?.code) body.plan = e.plan
      if (Number(e.extend) > 0) body.extend_days = Number(e.extend)
      if (e.transfer !== String(Math.round(u.transfer_bytes / 1073741824))) body.transfer_gb = Number(e.transfer)
      if (e.devices !== (u.device_limit === null ? '' : String(u.device_limit))) body.device_limit = Number(e.devices || 0)
      if (e.speed !== (u.speed_limit_mbps === null ? '' : String(u.speed_limit_mbps))) body.speed_limit_mbps = Number(e.speed || 0)
      return { method: 'patch', path: '/api/v1/users/{id}', params: { id: u.id }, body }
    },
  })
}
function openCreate() {
  edit.value = { email: '', password: '', plan: plans.data.value?.items[0]?.code ?? '', extend: '', days: '30', transfer: '', devices: '', speed: '' }
  run({
    kind: 'create', title: '新建用户', description: '不设密码时，用户用「找回密码」设置后登录用户侧。',
    request: () => {
      const e = edit.value
      const body: Record<string, unknown> = { email: e.email.trim(), plan: e.plan }
      if (e.password) body.password = e.password
      if (Number(e.days) > 0) body.days = Number(e.days)
      return { method: 'post', path: '/api/v1/users', body }
    },
  })
}
const confirm = (title: string, request: () => ChangeRequest, description?: string) => run({ kind: 'confirm', title, description, request })
function opDone(p: { status: string; kind: string }) {
  if (p.status === 'applied' && p.kind === 'user.delete') setQuery({ id: undefined })
}

function traffic(u: User) {
  return `${fmt.bytes(u.used_bytes)} / ${fmt.bytes(u.transfer_bytes)}`
}
function expiry(u: User) {
  if (!u.expires_at) return '长期'
  const days = Math.floor((new Date(u.expires_at).getTime() - Date.now()) / 86400000)
  if (days < 0) return fmt.date(u.expires_at)
  if (days === 0) return '今天到期'
  return fmt.date(u.expires_at)
}
</script>

<template>
  <div class="flex min-w-0 flex-col gap-8">
    <PageHeader title="用户">
      <Button variant="primary" class="min-h-11" @click="openCreate">新建用户</Button>
    </PageHeader>

    <Card class="flex flex-col gap-6 p-6 sm:p-8">
      <form
        role="search"
        class="flex flex-wrap items-center gap-4"
        @submit.prevent="setQuery({ q: search.trim().replace(/^u_/, ''), id: undefined })"
      >
        <label class="sr-only" for="user-q">搜索</label>
        <input
          id="user-q"
          v-model="search"
          type="search"
          placeholder="搜索邮箱或用户 ID"
          class="neu-search-input min-w-0 flex-[1_1_240px]"
        />
        <Button type="submit" class="min-h-11">搜索</Button>
      </form>

      <div class="flex flex-wrap items-center justify-between gap-4">
        <div role="tablist" aria-label="按状态筛选" class="neu-seg-track flex flex-wrap items-center gap-2">
          <button
            v-for="f in filters"
            :key="f.value"
            role="tab"
            type="button"
            :aria-selected="filter === f.value"
            class="neu-seg-btn"
            :class="filter === f.value ? 'neu-seg-btn-active' : ''"
            @click="setQuery({ state: f.value, id: undefined })"
          >
            {{ f.label }}
          </button>
        </div>

        <label class="flex min-h-11 cursor-pointer items-center gap-4 text-xs font-medium text-muted">
          <span>显示完整邮箱</span>
          <span class="neu-toggle shrink-0">
            <input v-model="reveal" type="checkbox" class="neu-toggle-input" />
            <span class="neu-toggle-track" aria-hidden="true">
              <span class="neu-toggle-knob" />
            </span>
          </span>
        </label>
      </div>
    </Card>

    <div class="flex min-w-0 flex-wrap items-start gap-8">
      <div class="order-2 flex min-w-0 flex-[3_1_540px] flex-col gap-8 lg:order-1">
        <LoadState :loading="list.isPending.value" :error="list.error.value" :message="list.error.value ? errorText(list.error.value) : undefined" @retry="list.refetch()">
          <div class="flex min-w-0 flex-col gap-8">
            <div class="hidden md:block">
              <Table :min-width="560" label="用户列表">
                <thead>
                  <tr>
                    <th>用户</th>
                    <th>套餐</th>
                    <th>状态</th>
                    <th class="!text-right">本月流量</th>
                    <th class="!text-right">到期</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="u in users"
                    :key="u.id"
                    class="cursor-pointer"
                    @click="setQuery({ id: String(u.id) })"
                  >
                    <td>
                      <div class="flex items-start gap-2">
                        <span
                          class="neu-dot mt-1.5 shrink-0"
                          :class="String(u.id) === selected ? 'neu-dot-active' : ''"
                          aria-hidden="true"
                        />
                        <div class="min-w-0">
                          <div class="flex flex-wrap items-center gap-2">
                            <button
                              type="button"
                              class="neu-link-btn text-left text-sm font-semibold text-blurple hover:text-accent-strong"
                              @click.stop="setQuery({ id: String(u.id) })"
                            >
                              {{ email(u.email) }}
                            </button>
                            <span v-if="String(u.id) === selected" class="neu-chip-inset text-xs font-medium text-blurple">当前</span>
                          </div>
                          <p class="mt-1 font-mono text-xs text-muted">u_{{ u.id }}</p>
                        </div>
                      </div>
                    </td>
                    <td>{{ u.plan?.name ?? '—' }}</td>
                    <td>
                      <Badge :tone="userStates[u.state]?.tone">{{ userStates[u.state]?.label ?? u.state }}</Badge>
                    </td>
                    <td class="text-right whitespace-nowrap tabular">{{ traffic(u) }}</td>
                    <td class="text-right whitespace-nowrap tabular">{{ expiry(u) }}</td>
                  </tr>
                  <tr v-if="users.length === 0">
                    <td colspan="5">
                      <Empty title="没有找到用户">换个关键词或筛选条件试试。</Empty>
                    </td>
                  </tr>
                </tbody>
              </Table>
            </div>

            <div class="flex flex-col gap-8 md:hidden">
              <Card v-if="users.length === 0" class="p-6">
                <Empty title="没有找到用户">换个关键词或筛选条件试试。</Empty>
              </Card>

              <Card
                v-for="u in users"
                :key="u.id"
                class="neu-interactive-card flex flex-col gap-4 p-6"
                @click="setQuery({ id: String(u.id) })"
              >
                <div class="flex items-start justify-between gap-4">
                  <button
                    type="button"
                    class="neu-link-btn flex min-h-11 min-w-0 flex-1 items-start gap-2 text-left"
                    @click.stop="setQuery({ id: String(u.id) })"
                  >
                    <span
                      class="neu-dot mt-1.5 shrink-0"
                      :class="String(u.id) === selected ? 'neu-dot-active' : ''"
                      aria-hidden="true"
                    />
                    <span class="min-w-0">
                      <span class="block text-sm font-semibold break-all text-blurple">{{ email(u.email) }}</span>
                      <span class="mt-1 flex flex-wrap items-center gap-2">
                        <span class="font-mono text-xs text-muted">u_{{ u.id }}</span>
                        <span v-if="String(u.id) === selected" class="neu-chip-inset text-xs font-medium text-blurple">当前</span>
                      </span>
                    </span>
                  </button>
                  <Badge :tone="userStates[u.state]?.tone" class="shrink-0">{{ userStates[u.state]?.label ?? u.state }}</Badge>
                </div>

                <div class="neu-recessed flex flex-wrap justify-between gap-x-6 gap-y-4 p-4">
                  <div class="flex flex-col gap-1">
                    <span class="text-xs text-muted">套餐</span>
                    <span class="text-sm font-medium text-ink">{{ u.plan?.name ?? '—' }}</span>
                  </div>
                  <div class="flex flex-col gap-1">
                    <span class="text-xs text-muted">本月流量</span>
                    <span class="text-sm font-semibold whitespace-nowrap tabular text-ink">{{ traffic(u) }}</span>
                  </div>
                  <div class="flex flex-col gap-1">
                    <span class="text-xs text-muted">到期</span>
                    <span class="text-sm font-semibold whitespace-nowrap tabular text-ink">{{ expiry(u) }}</span>
                  </div>
                </div>
              </Card>
            </div>

            <Button
              v-if="list.hasNextPage.value"
              class="min-h-11 self-center"
              :loading="list.isFetchingNextPage.value"
              @click="list.fetchNextPage()"
            >
              加载更多
            </Button>
          </div>
        </LoadState>
      </div>

      <Card v-if="selected" as="section" aria-labelledby="user-h" class="order-1 flex min-w-0 flex-[2_1_340px] flex-col gap-6 p-6 sm:p-8 lg:order-2">
        <LoadState :loading="detail.isPending.value" :error="detail.error.value" :message="detail.error.value ? errorText(detail.error.value) : undefined" @retry="detail.refetch()">
          <template v-if="detail.data.value">
            <div class="flex flex-col gap-6">
              <div class="flex flex-col gap-2">
                <div class="flex flex-wrap items-start justify-between gap-4">
                  <h2 id="user-h" class="min-w-0 flex-1 text-lg font-semibold break-all text-ink">{{ email(detail.data.value.user.email) }}</h2>
                  <div class="flex shrink-0 items-center gap-2">
                    <Badge :tone="userStates[detail.data.value.user.state]?.tone">{{ userStates[detail.data.value.user.state]?.label }}</Badge>
                    <button
                      type="button"
                      class="neu-close-btn lg:hidden"
                      aria-label="收起用户详情"
                      @click="setQuery({ id: undefined })"
                    >
                      收起
                    </button>
                  </div>
                </div>
                <p class="text-xs text-muted">
                  <span class="font-mono">u_{{ detail.data.value.user.id }}</span>，{{ fmt.date(detail.data.value.user.created_at) }} 创建
                </p>
              </div>

              <div class="neu-recessed flex flex-col gap-4 p-4 sm:p-6">
                <div class="flex flex-wrap items-baseline justify-between gap-2">
                  <span class="text-xs font-medium tracking-[0.08em] text-muted">本月流量</span>
                  <span class="text-sm font-semibold whitespace-nowrap tabular text-ink">
                    {{ fmt.bytes(detail.data.value.user.used_bytes) }} / {{ fmt.bytes(detail.data.value.user.transfer_bytes) }}
                  </span>
                </div>
                <Progress :value="detail.data.value.user.used_bytes" :max="detail.data.value.user.transfer_bytes" label="本月已用流量" />
                <div class="flex flex-wrap gap-x-4 gap-y-1 text-xs tabular text-muted">
                  <span class="whitespace-nowrap">上行 {{ fmt.bytes(detail.data.value.user.used_up) }}</span>
                  <span class="whitespace-nowrap">下行 {{ fmt.bytes(detail.data.value.user.used_down) }}</span>
                </div>
              </div>

              <dl class="grid grid-cols-[auto_1fr] gap-x-6 gap-y-4 text-sm">
                <dt class="text-muted">套餐</dt>
                <dd class="font-medium text-ink">{{ detail.data.value.user.plan?.name ?? '无' }}</dd>
                <dt class="text-muted">到期</dt>
                <dd class="whitespace-nowrap tabular text-ink">{{ detail.data.value.user.expires_at ? fmt.date(detail.data.value.user.expires_at) : '长期' }}</dd>
                <dt class="text-muted">流量重置</dt>
                <dd class="text-ink">{{ detail.data.value.user.next_reset_at ? fmt.monthDay(detail.data.value.user.next_reset_at) : '不重置' }}</dd>
                <dt class="text-muted">在线设备</dt>
                <dd class="whitespace-nowrap tabular text-ink">
                  {{ detail.data.value.user.devices_online }}<template v-if="detail.data.value.user.device_limit"> / {{ detail.data.value.user.device_limit }}</template> 台
                </dd>
                <dt class="text-muted">限速</dt>
                <dd class="whitespace-nowrap tabular text-ink">{{ detail.data.value.user.speed_limit_mbps ? detail.data.value.user.speed_limit_mbps + ' Mbps' : '按套餐' }}</dd>
                <dt class="text-muted">订阅 token</dt>
                <dd class="text-ink">{{ detail.data.value.user.token_reset_at ? fmt.dateTime(detail.data.value.user.token_reset_at) + ' 重置过' : '未重置过' }}</dd>
                <dt class="text-muted">余额</dt>
                <dd class="whitespace-nowrap tabular text-ink">{{ fmt.money(detail.data.value.user.balance) }}</dd>
                <template v-if="detail.data.value.user.invited_by">
                  <dt class="text-muted">邀请人</dt>
                  <dd>
                    <button
                      type="button"
                      class="neu-link-btn font-mono text-sm font-medium text-blurple hover:text-accent-strong"
                      @click="setQuery({ id: String(detail.data.value.user.invited_by) })"
                    >
                      u_{{ detail.data.value.user.invited_by }}
                    </button>
                  </dd>
                </template>
              </dl>

              <div class="flex flex-wrap gap-4">
                <Button size="sm" variant="primary" class="min-h-11" @click="openEdit(detail.data.value.user)">续期或修改</Button>
                <Button
                  size="sm"
                  class="min-h-11"
                  @click="confirm('重置流量', () => ({ method: 'post', path: '/api/v1/users/{id}:reset-traffic', params: { id: detail.data.value!.user.id } }))"
                >
                  重置流量
                </Button>
                <Button
                  size="sm"
                  class="min-h-11"
                  @click="confirm('重置订阅链接', () => ({ method: 'post', path: '/api/v1/users/{id}:reset-token', params: { id: detail.data.value!.user.id } }), '旧链接立即失效，用户所有设备都要重新导入。')"
                >
                  重置订阅
                </Button>
                <Button
                  size="sm"
                  class="min-h-11"
                  @click="confirm(detail.data.value.user.state === 'banned' ? '解封用户' : '封禁用户', () => ({ method: 'patch', path: '/api/v1/users/{id}', params: { id: detail.data.value!.user.id }, body: { banned: detail.data.value!.user.state !== 'banned' } }))"
                >
                  {{ detail.data.value.user.state === 'banned' ? '解封' : '封禁' }}
                </Button>
                <Button
                  size="sm"
                  variant="danger"
                  class="min-h-11"
                  @click="confirm('删除用户', () => ({ method: 'delete', path: '/api/v1/users/{id}', params: { id: detail.data.value!.user.id } }))"
                >
                  删除
                </Button>
              </div>

              <div class="flex flex-wrap gap-4">
                <RouterLink
                  :to="{ name: 'orders', query: { q: detail.data.value.user.email } }"
                  class="neu-pill-link inline-flex min-h-11 items-center px-4 text-xs font-medium text-blurple hover:text-accent-strong"
                >
                  订单
                </RouterLink>
                <RouterLink
                  :to="{ name: 'referrals', query: {} }"
                  class="neu-pill-link inline-flex min-h-11 items-center px-4 text-xs font-medium text-blurple hover:text-accent-strong"
                >
                  邀请返佣
                </RouterLink>
              </div>

              <DestinationRanking view="user" :target="detail.data.value.user.id" />

              <Section title="最近记录">
                <div class="neu-recessed flex flex-col gap-4 p-4">
                  <ul class="flex flex-col gap-4 text-xs">
                    <li v-for="a in detail.data.value.recent_audit" :key="a.id" class="flex flex-col gap-1 sm:flex-row sm:gap-4">
                      <span class="shrink-0 whitespace-nowrap tabular text-muted sm:w-28">{{ fmt.dateTime(a.at) }}</span>
                      <span class="text-ink">{{ a.detail?.summary ?? a.action }}，来自 {{ entries[a.entry] ?? a.entry }}</span>
                    </li>
                    <li v-if="detail.data.value.recent_audit.length === 0" class="text-muted">没有记录</li>
                  </ul>
                </div>
                <RouterLink
                  :to="{ name: 'audit', query: { target: `user:${detail.data.value.user.id}` } }"
                  class="inline-flex min-h-11 items-center text-xs font-medium text-blurple hover:text-accent-strong"
                >
                  在审计日志中查看全部
                </RouterLink>
              </Section>
            </div>
          </template>
        </LoadState>
      </Card>
    </div>
  </div>

  <ChangeDialog v-if="op" v-model:open="opOpen" :title="op.title" :description="op.description" :request="op.request" :confirm-only="op.kind === 'confirm'" @done="opDone">
    <template v-if="op.kind === 'create'">
      <Field v-model="edit.email" label="邮箱" type="email" required />
      <Field v-model="edit.password" label="密码（可选）" type="password" autocomplete="new-password" hint="至少 8 位" />
      <Field v-model="edit.days" label="有效天数" hint="留空为长期有效" inputmode="numeric" />
    </template>
    <template v-else-if="op.kind === 'edit'">
      <Field v-model="edit.extend" label="续期天数" hint="留空不续期" inputmode="numeric" />
      <Field v-model="edit.transfer" label="每周期流量（GB）" inputmode="numeric" />
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <Field v-model="edit.devices" label="设备数上限" hint="0 为不限" inputmode="numeric" />
        <Field v-model="edit.speed" label="限速（Mbps）" hint="0 为不限" inputmode="numeric" />
      </div>
    </template>
    <label v-if="op.kind !== 'confirm'" class="flex flex-col gap-2">
      <span class="text-sm font-medium text-ink">套餐</span>
      <select v-model="edit.plan" class="field-input neu-select">
        <option v-for="p in plans.data.value?.items ?? []" :key="p.id" :value="p.code">{{ p.name }}</option>
      </select>
    </label>
  </ChangeDialog>
</template>

<style scoped>
.neu-recessed {
  background: var(--color-surface, #e0e5ec);
  border-radius: var(--radius-input, 16px);
  box-shadow: var(--shadow-inset, inset 8px 8px 16px #b8bcc2, inset -8px -8px 16px #ffffff);
}

.neu-search-input {
  min-height: 44px;
  padding: 12px 16px;
  border: 0;
  border-radius: var(--radius-input, 16px);
  background: var(--color-surface, #e0e5ec);
  color: var(--color-ink, #3d4451);
  font-size: 14px;
  font-weight: 400;
  box-shadow: var(--shadow-inset, inset 8px 8px 16px #b8bcc2, inset -8px -8px 16px #ffffff);
  transition: box-shadow 200ms ease-out;
}

.neu-search-input::placeholder {
  color: var(--color-muted);
}

.neu-search-input:focus {
  outline: none;
  box-shadow: inset 8px 8px 16px rgb(109 93 252 / 0.3), inset -8px -8px 16px #ffffff;
}

.neu-search-input:focus-visible {
  outline: 2px solid var(--color-blurple, #6d5dfc);
  outline-offset: 3px;
}

.neu-seg-track {
  padding: 8px;
  border-radius: var(--radius-input, 16px);
  background: var(--color-surface, #e0e5ec);
  box-shadow: var(--shadow-inset, inset 8px 8px 16px #b8bcc2, inset -8px -8px 16px #ffffff);
}

.neu-seg-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 0 16px;
  border: 0;
  border-radius: var(--radius-button, 16px);
  background: transparent;
  color: var(--color-muted);
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: box-shadow 200ms ease-out, color 200ms ease-out, background-color 200ms ease-out;
}

.neu-seg-btn:hover {
  background: var(--color-surface, #e0e5ec);
  color: var(--color-ink, #3d4451);
  box-shadow: var(--shadow-hover, 4px 4px 8px #b8bcc2, -4px -4px 8px #ffffff);
}

.neu-seg-btn:active {
  background: var(--color-surface, #e0e5ec);
  box-shadow: var(--shadow-pressed, inset 4px 4px 8px #b8bcc2, inset -4px -4px 8px #ffffff);
}

.neu-seg-btn-active {
  background: var(--color-surface, #e0e5ec);
  color: var(--color-blurple, #6d5dfc);
  font-weight: 600;
  box-shadow: var(--shadow-hover, 4px 4px 8px #b8bcc2, -4px -4px 8px #ffffff);
}

.neu-seg-btn-active:hover {
  background: var(--color-surface, #e0e5ec);
  color: var(--color-blurple, #6d5dfc);
  box-shadow: var(--shadow-hover, 4px 4px 8px #b8bcc2, -4px -4px 8px #ffffff);
}

.neu-seg-btn:focus-visible {
  outline: 2px solid var(--color-blurple, #6d5dfc);
  outline-offset: 3px;
}

.neu-close-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 0 16px;
  border: 0;
  border-radius: var(--radius-button, 16px);
  background: var(--color-surface, #e0e5ec);
  color: var(--color-muted);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  box-shadow: var(--shadow-extruded, 8px 8px 16px #b8bcc2, -8px -8px 16px #ffffff);
  transition: box-shadow 200ms ease-out, color 200ms ease-out;
}

.neu-close-btn:hover {
  color: var(--color-ink, #3d4451);
  box-shadow: var(--shadow-hover, 4px 4px 8px #b8bcc2, -4px -4px 8px #ffffff);
}

.neu-close-btn:active {
  box-shadow: var(--shadow-pressed, inset 4px 4px 8px #b8bcc2, inset -4px -4px 8px #ffffff);
}

.neu-close-btn:focus-visible {
  outline: 2px solid var(--color-blurple, #6d5dfc);
  outline-offset: 3px;
}

.neu-chip-inset {
  display: inline-flex;
  align-items: center;
  background: var(--color-surface, #e0e5ec);
  border-radius: var(--radius-pill, 999px);
  box-shadow: var(--shadow-pressed, inset 4px 4px 8px #b8bcc2, inset -4px -4px 8px #ffffff);
  padding: 4px 12px;
}

.neu-dot {
  width: 10px;
  height: 10px;
  border-radius: var(--radius-pill, 999px);
  background: var(--color-surface, #e0e5ec);
  box-shadow: var(--shadow-pressed, inset 4px 4px 8px #b8bcc2, inset -4px -4px 8px #ffffff);
  transition: background-color 200ms ease-out, box-shadow 200ms ease-out;
}

.neu-dot-active {
  background: var(--color-blurple, #6d5dfc);
  box-shadow: 2px 2px 5px #b8bcc2, -2px -2px 5px #ffffff;
}

.neu-interactive-card {
  cursor: pointer;
  transition: box-shadow 200ms ease-out, transform 200ms ease-out;
}

.neu-interactive-card:hover {
  box-shadow: var(--shadow-hover, 4px 4px 8px #b8bcc2, -4px -4px 8px #ffffff);
  transform: translateY(-2px);
}

.neu-interactive-card:active {
  box-shadow: var(--shadow-pressed, inset 4px 4px 8px #b8bcc2, inset -4px -4px 8px #ffffff);
  transform: translateY(0);
}

.neu-link-btn {
  border-radius: var(--radius-button, 16px);
  transition: color 200ms ease-out;
}

.neu-link-btn:focus-visible {
  outline: 2px solid var(--color-blurple, #6d5dfc);
  outline-offset: 3px;
}

.neu-pill-link {
  background: var(--color-surface, #e0e5ec);
  border-radius: var(--radius-pill, 999px);
  box-shadow: var(--shadow-extruded, 8px 8px 16px #b8bcc2, -8px -8px 16px #ffffff);
  transition: box-shadow 200ms ease-out, color 200ms ease-out;
}

.neu-pill-link:hover {
  box-shadow: var(--shadow-hover, 4px 4px 8px #b8bcc2, -4px -4px 8px #ffffff);
}

.neu-pill-link:active {
  box-shadow: var(--shadow-pressed, inset 4px 4px 8px #b8bcc2, inset -4px -4px 8px #ffffff);
}

.neu-pill-link:focus-visible {
  outline: 2px solid var(--color-blurple, #6d5dfc);
  outline-offset: 3px;
}

.neu-select {
  width: 100%;
  min-height: 44px;
  padding: 12px 16px;
  border: 0;
  border-radius: var(--radius-input, 16px);
  background: var(--color-surface, #e0e5ec);
  color: var(--color-ink, #3d4451);
  font-size: 14px;
  font-weight: 400;
  box-shadow: var(--shadow-inset, inset 8px 8px 16px #b8bcc2, inset -8px -8px 16px #ffffff);
  transition: box-shadow 200ms ease-out;
}

.neu-select:focus {
  outline: none;
  box-shadow: inset 8px 8px 16px rgb(109 93 252 / 0.3), inset -8px -8px 16px #ffffff;
}

.neu-select:focus-visible {
  outline: 2px solid var(--color-blurple, #6d5dfc);
  outline-offset: 3px;
}

.neu-toggle {
  position: relative;
  display: inline-flex;
  align-items: center;
  width: 56px;
  height: 32px;
}

.neu-toggle-input {
  position: absolute;
  inset: 0;
  margin: 0;
  opacity: 0;
  cursor: pointer;
}

.neu-toggle-track {
  position: relative;
  display: inline-flex;
  align-items: center;
  width: 56px;
  height: 32px;
  padding: 4px;
  border-radius: var(--radius-input, 16px);
  background: var(--color-surface, #e0e5ec);
  box-shadow: var(--shadow-inset, inset 8px 8px 16px #b8bcc2, inset -8px -8px 16px #ffffff);
  pointer-events: none;
  transition: box-shadow 200ms ease-out;
}

.neu-toggle-knob {
  width: 24px;
  height: 24px;
  border-radius: var(--radius-pill, 999px);
  background: var(--color-surface, #e0e5ec);
  box-shadow: var(--shadow-extruded, 8px 8px 16px #b8bcc2, -8px -8px 16px #ffffff);
  transform: translateX(0);
  transition: transform 200ms ease-out, background-color 200ms ease-out, box-shadow 200ms ease-out;
}

.neu-toggle-input:checked + .neu-toggle-track .neu-toggle-knob {
  background: var(--color-blurple, #6d5dfc);
  box-shadow: var(--shadow-hover, 4px 4px 8px #b8bcc2, -4px -4px 8px #ffffff);
  transform: translateX(24px);
}

.neu-toggle-input:focus-visible + .neu-toggle-track {
  outline: 2px solid var(--color-blurple, #6d5dfc);
  outline-offset: 3px;
}

@media (prefers-reduced-motion: reduce) {
  .neu-search-input,
  .neu-seg-btn,
  .neu-close-btn,
  .neu-dot,
  .neu-interactive-card,
  .neu-link-btn,
  .neu-pill-link,
  .neu-select,
  .neu-toggle-track,
  .neu-toggle-knob {
    transition: none;
  }

  .neu-interactive-card:hover,
  .neu-interactive-card:active {
    transform: none;
  }
}
</style>
