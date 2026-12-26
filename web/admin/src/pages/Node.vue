<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useQuery } from '@tanstack/vue-query'
import { api, errorText, fmt, type List, type Node, type NodeEntry, type NodePlan, type Plan, type RelayRoute } from '@linknest/api'
import { Alert, Badge, Button, Card, Field, LoadState, Section, StatusDot } from '@linknest/ui'
import { Activity, Banknote, ChevronDown, Globe, Users } from 'lucide-vue-next'
import ChangeDialog from '../components/ChangeDialog.vue'
import CliHint from '../components/CliHint.vue'
import DestinationRanking from '../components/DestinationRanking.vue'
import PageHeader from '../components/PageHeader.vue'
import { cents, type ChangeRequest } from '../lib/change'
import { backends, entryKinds, entryTone, forwardStatus, protocols, show } from '../lib/labels'

const route = useRoute()
const id = computed(() => String(route.params.id))
const q = useQuery({
  queryKey: ['node', id],
  queryFn: () => api.get<Node>('/api/v1/nodes/{id}', { params: { id: id.value } }),
  refetchInterval: 10_000,
})
const n = computed(() => q.data.value)
const settings = computed(() => Object.entries(n.value?.settings ?? {}).filter(([, v]) => v !== null && v !== '' && !(typeof v === 'object' && Object.keys(v as object).length === 0)))
const router = useRouter()
const plans = useQuery({ queryKey: ['plans'], queryFn: () => api.get<List<Plan>>('/api/v1/plans') })
const unattached = computed(() => (plans.data.value?.items ?? []).filter((p) => !n.value?.plans.some((x) => x.id === p.id)))
const entries = useQuery({
  queryKey: ['node', id, 'entries'],
  queryFn: () => api.get<List<NodeEntry>>('/api/v1/nodes/{id}/entries', { params: { id: id.value } }),
  refetchInterval: 15_000,
})
const routes = useQuery({ queryKey: ['routes'], queryFn: () => api.get<List<RelayRoute>>('/api/v1/routes') })
const entryForm = ref({ route: '', suffix: '', address: '', port: '' })

// 登记过的入口（隐含的直连入口没有 ID，不能单独选）
const realEntries = computed(() => (entries.data.value?.items ?? []).filter((e) => !e.implicit))
const entryName = (id: number) => realEntries.value.find((e) => e.id === id)?.name ?? `入口 ${id}`
// 套餐下发了哪些入口，给「所属套餐」区块显示
function planEntriesText(p: NodePlan) {
  if (p.entries === null) return '全部入口'
  if (p.entries.length === 0) return '选定的入口都已删除，不下发'
  return '只下发：' + p.entries.map(entryName).join('、')
}

// 手动操作都走变更计划：预演 → 执行，敏感时转审批
const op = ref<{ title: string; description?: string; confirm?: boolean; form?: 'attach' | 'entries'; request: () => ChangeRequest }>()
const opOpen = ref(false)
const edit = ref({ name: '', address: '', port: '', serverPort: '', rate: '', tags: '', cost: '' })
const attachPlan = ref('')
// 入口选择：all 为全部入口（以后新加的也下发），some 为只下发勾选的
const pick = ref<{ mode: 'all' | 'some'; ids: number[] }>({ mode: 'all', ids: [] })
function pickedEntries(): number[] | null {
  if (pick.value.mode === 'all') return null
  const ids = pick.value.ids.filter((id) => realEntries.value.some((e) => e.id === id))
  if (ids.length === 0) throw new Error('至少勾选一个入口；不想让这个套餐看到节点，就从套餐卸载')
  return ids
}
function run(o: NonNullable<typeof op.value>) {
  op.value = o
  opOpen.value = true
}
function openEdit() {
  const x = n.value!
  edit.value = { name: x.name, address: x.address, port: String(x.port), serverPort: String(x.server_port), rate: String(x.rate), tags: x.tags.join(', '), cost: x.monthly_cost ? String(x.monthly_cost / 100) : '' }
  run({
    title: '修改节点',
    request: () => {
      const e = edit.value
      const body: Record<string, unknown> = {}
      if (e.name.trim() !== x.name) body.name = e.name.trim()
      if (e.address.trim() !== x.address) body.address = e.address.trim()
      if (Number(e.port) !== x.port) body.port = Number(e.port)
      if (Number(e.serverPort) !== x.server_port) body.server_port = Number(e.serverPort)
      if (Number(e.rate) !== x.rate) body.rate = Number(e.rate)
      const tags = e.tags.split(/[,，\s]+/).filter(Boolean)
      if (tags.join(',') !== x.tags.join(',')) body.tags = tags
      const c = cents(e.cost) ?? 0
      if (c !== x.monthly_cost) body.monthly_cost = c
      return { method: 'patch', path: '/api/v1/nodes/{id}', params: { id: x.code }, body }
    },
  })
}
function openAttach() {
  attachPlan.value = unattached.value[0]?.code ?? ''
  pick.value = { mode: 'all', ids: realEntries.value.map((e) => e.id) }
  run({ title: '挂到套餐', form: 'attach', description: '挂上后，这个套餐的用户订阅里会出现这个节点。影响用户超过阈值时需要审批。',
    request: () => {
      const body: Record<string, unknown> = { plan: attachPlan.value }
      const ids = pickedEntries()
      if (ids) body.entries = ids
      return { method: 'post', path: '/api/v1/nodes/{id}:attach', params: { id: n.value!.code }, body }
    } })
}
function openPlanEntries(p: NodePlan) {
  pick.value = p.entries === null ? { mode: 'all', ids: realEntries.value.map((e) => e.id) } : { mode: 'some', ids: [...p.entries] }
  run({ title: `「${p.name}」下发的入口`, form: 'entries', description: '只影响这个套餐的用户；去掉的入口在客户端刷新订阅前仍可连接。',
    request: () => ({ method: 'post', path: '/api/v1/nodes/{id}:set-entries', params: { id: n.value!.code }, body: { plan: p.code, entries: pickedEntries() } }) })
}
const detach = (plan: string, name: string) =>
  run({ title: `从「${name}」卸载`, confirm: true, request: () => ({ method: 'post', path: '/api/v1/nodes/{id}:detach', params: { id: n.value!.code }, body: { plan } }) })
function openEntryAdd() {
  entryForm.value = { route: routes.data.value?.items[0]?.code ?? '', suffix: '', address: '', port: '' }
  run({
    title: '加入口',
    description: '经线路的入口由服务端在每一跳分配端口并生成转发，全部生效后出现在订阅里；不选线路、只填地址和端口是自定义入口（例如 IPLC）。',
    request: () => {
      const f = entryForm.value
      const body: Record<string, unknown> = {}
      if (f.route) body.route = f.route
      if (f.suffix.trim()) body.suffix = f.suffix.trim()
      if (f.address.trim()) body.address = f.address.trim()
      if (f.port.trim()) body.port = Number(f.port)
      return { method: 'post', path: '/api/v1/nodes/{id}/entries', params: { id: n.value!.code }, body }
    },
  })
}
const entryAction = (e: NodeEntry, action: 'enable' | 'disable' | 'delete') =>
  run({
    title: `${{ enable: '启用', disable: '停用', delete: '删除' }[action]}入口「${e.name}」`,
    confirm: true,
    request: () =>
      action === 'delete'
        ? { method: 'delete', path: '/api/v1/nodes/{id}/entries/{entry}', params: { id: n.value!.code, entry: e.id } }
        : { method: 'post', path: `/api/v1/nodes/{id}/entries/{entry}:${action}`, params: { id: n.value!.code, entry: e.id } },
  })
const rotate = () => run({ title: '轮换节点密钥', confirm: true, request: () => ({ method: 'post', path: '/api/v1/nodes/{id}:rotate-key', params: { id: n.value!.code } }) })
const remove = () => run({ title: '删除节点', confirm: true, request: () => ({ method: 'delete', path: '/api/v1/nodes/{id}', params: { id: n.value!.code } }) })
function done(p: { status: string; kind: string }) {
  if (p.status === 'applied' && p.kind === 'node.delete') router.push({ name: 'nodes' })
}
</script>

<template>
  <LoadState :loading="q.isPending.value" :error="q.error.value" :message="q.error.value ? errorText(q.error.value) : undefined" @retry="q.refetch()">
    <div v-if="n" class="flex min-w-0 flex-col gap-8 lg:gap-12">
      <PageHeader :title="n.name">
        <template #crumbs>
          <p class="flex items-center text-xs text-muted">
            <RouterLink :to="{ name: 'nodes' }" class="-my-2 inline-flex min-h-11 items-center font-medium">节点</RouterLink>
            <span class="mx-2">/</span>
            <span class="font-mono">{{ n.code }}</span>
          </p>
        </template>
        <div class="nm-pill-inset inline-flex min-h-11 items-center rounded-full bg-surface px-4 py-2">
          <StatusDot :state="n.state" class="text-sm font-medium" />
        </div>
      </PageHeader>

      <Alert v-if="n.runtime && !n.runtime.running" role="alert">
        linknest-node 报告这个节点没有跑起来：{{ n.runtime.error || '原因未知' }}
      </Alert>
      <Alert v-else-if="n.state === 'pending'" tone="warn">
        节点还没有接入，暂不出现在用户订阅里。
        <template v-if="n.backend === 'native'">机器 {{ n.host }} 上的 linknest-node 收到推送并启动节点后会自动转为在线。</template>
        <template v-else>在机器上安装节点后端，收到首次心跳后自动转为在线。</template>
      </Alert>

      <ul class="grid grid-cols-1 gap-8 sm:grid-cols-2 xl:grid-cols-4" aria-label="节点实时指标">
        <li class="nm-stat-card flex min-w-0 flex-col justify-between gap-6 rounded-[24px] bg-surface p-6 sm:p-8">
          <div class="flex items-start justify-between gap-4">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">在线用户</span>
            <span class="nm-icon-well flex size-11 shrink-0 items-center justify-center rounded-[16px] bg-surface text-muted">
              <Users class="size-5" aria-hidden="true" />
            </span>
          </div>
          <div class="flex flex-col gap-2">
            <span class="text-2xl leading-tight font-semibold tracking-tight text-ink tabular xl:text-xl">{{ fmt.num(n.online_users) }}</span>
            <span class="text-xs font-medium text-muted tabular">版本 v{{ n.version }}</span>
          </div>
        </li>

        <li class="nm-stat-card flex min-w-0 flex-col justify-between gap-6 rounded-[24px] bg-surface p-6 sm:p-8">
          <div class="flex items-start justify-between gap-4">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">今日流量</span>
            <span class="nm-icon-well flex size-11 shrink-0 items-center justify-center rounded-[16px] bg-surface text-muted">
              <Activity class="size-5" aria-hidden="true" />
            </span>
          </div>
          <div class="flex flex-col gap-2">
            <span class="text-2xl leading-tight font-semibold tracking-tight text-ink tabular xl:text-xl">{{ fmt.bytes(n.today_bytes) }}</span>
            <span class="text-xs font-medium text-muted tabular">倍率 {{ n.rate }}</span>
          </div>
        </li>

        <li class="nm-stat-card flex min-w-0 flex-col justify-between gap-6 rounded-[24px] bg-surface p-6 sm:p-8">
          <div class="flex items-start justify-between gap-4">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">订阅状态</span>
            <span class="nm-icon-well flex size-11 shrink-0 items-center justify-center rounded-[16px] bg-surface text-muted">
              <Globe class="size-5" aria-hidden="true" />
            </span>
          </div>
          <div class="flex flex-col gap-2">
            <span :class="['text-2xl leading-tight font-semibold tracking-tight xl:text-xl', n.in_subscription ? 'text-ok' : 'text-muted']">
              {{ n.in_subscription ? '已下发' : '待接入' }}
            </span>
            <span class="text-xs font-medium text-muted tabular">心跳 {{ fmt.ago(n.last_heartbeat_at) }}</span>
          </div>
        </li>

        <li class="nm-stat-card flex min-w-0 flex-col justify-between gap-6 rounded-[24px] bg-surface p-6 sm:p-8">
          <div class="flex items-start justify-between gap-4">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">月成本</span>
            <span class="nm-icon-well flex size-11 shrink-0 items-center justify-center rounded-[16px] bg-surface text-muted">
              <Banknote class="size-5" aria-hidden="true" />
            </span>
          </div>
          <div class="flex flex-col gap-2">
            <span class="text-2xl leading-tight font-semibold tracking-tight text-ink tabular xl:text-xl">
              {{ n.monthly_cost ? fmt.money(n.monthly_cost) : '未设置' }}
            </span>
            <span class="text-xs font-medium text-muted">{{ n.region || '未设置地区' }}</span>
          </div>
        </li>
      </ul>

      <div class="grid grid-cols-1 items-start gap-8 xl:grid-cols-12">
        <div class="flex min-w-0 flex-col gap-8 lg:gap-12 xl:col-span-8">
          <Section title="概况">
            <Card as="dl" class="grid grid-cols-1 gap-4 p-6 sm:grid-cols-2 sm:p-8">
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">协议</dt>
                <dd class="text-right text-sm font-medium text-ink">{{ protocols[n.protocol] ?? n.protocol }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">节点后端</dt>
                <dd class="text-right text-sm font-medium text-ink">{{ backends[n.backend] }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3 sm:col-span-2">
                <dt class="shrink-0 text-xs font-medium text-muted">地址</dt>
                <dd class="text-right font-mono text-sm text-ink break-all">{{ n.address }}:{{ n.port }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">机器</dt>
                <dd class="text-right text-sm font-medium text-ink break-all">
                  <RouterLink v-if="n.host && n.backend === 'native'" :to="{ name: 'machines' }" class="text-blurple no-underline hover:underline">{{ n.host }}</RouterLink>
                  <template v-else>{{ n.host || '—' }}</template>
                </dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">地区</dt>
                <dd class="text-right text-sm font-medium text-ink">{{ n.region || '—' }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">倍率</dt>
                <dd class="text-right text-sm font-medium text-ink tabular whitespace-nowrap">{{ n.rate }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">在线用户</dt>
                <dd class="text-right text-sm font-medium text-ink tabular whitespace-nowrap">{{ fmt.num(n.online_users) }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">今日流量</dt>
                <dd class="text-right text-sm font-medium text-ink tabular whitespace-nowrap">{{ fmt.bytes(n.today_bytes) }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">最近心跳</dt>
                <dd class="text-right text-sm font-medium text-ink tabular whitespace-nowrap">{{ fmt.ago(n.last_heartbeat_at) }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">最近上报</dt>
                <dd class="text-right text-sm font-medium text-ink tabular whitespace-nowrap">{{ fmt.ago(n.last_push_at) }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">下发到订阅</dt>
                <dd class="text-right text-sm font-medium text-ink">{{ n.in_subscription ? '是' : '否（待接入）' }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">月成本</dt>
                <dd class="text-right text-sm font-medium text-ink tabular whitespace-nowrap">{{ n.monthly_cost ? fmt.money(n.monthly_cost) : '未设置' }}</dd>
              </div>
              <div class="nm-well flex items-baseline justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="shrink-0 text-xs font-medium text-muted">版本</dt>
                <dd class="text-right text-sm font-medium text-ink tabular whitespace-nowrap">v{{ n.version }}</dd>
              </div>
            </Card>
          </Section>

          <Section title="入口" meta="订阅里每个启用的入口一条；不可用的入口暂不下发">
            <template #action>
              <Button size="sm" variant="primary" class="min-h-11" @click="openEntryAdd">加入口</Button>
            </template>
            <LoadState :loading="entries.isPending.value" :error="entries.error.value" :message="entries.error.value ? errorText(entries.error.value) : undefined" @retry="entries.refetch()">
              <Card class="flex flex-col gap-4 p-6 sm:p-8">
                <div
                  v-for="e in entries.data.value?.items ?? []"
                  :key="e.id || 'implicit'"
                  class="nm-well flex flex-col gap-4 rounded-[16px] bg-surface p-4 sm:p-6"
                >
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="text-base font-medium text-ink">{{ e.name }}</span>
                    <Badge>{{ entryKinds[e.kind] }}</Badge>
                    <RouterLink v-if="e.route" :to="{ name: 'routes' }" class="text-sm font-medium text-blurple no-underline hover:underline">
                      {{ e.route.name }}
                    </RouterLink>
                    <Badge :tone="entryTone(e)">{{ !e.enabled ? '停用' : e.available ? '可用' : '不可用' }}</Badge>
                    <span class="font-mono text-sm text-ink break-all sm:ml-auto">{{ e.host }}:{{ e.port }}</span>
                  </div>

                  <p v-if="e.enabled && !e.available" class="text-sm text-bad">{{ e.reason }}</p>
                  <p v-if="e.implicit" class="text-sm text-muted">节点还没有登记入口，订阅里用节点自己的地址。</p>

                  <ul v-if="e.forwards.length" class="flex flex-col gap-2 font-mono text-xs text-muted">
                    <li v-for="f in e.forwards" :key="f.id" class="flex flex-wrap items-center gap-2 break-all">
                      <span>
                        {{ f.hop + 1 }}. {{ f.machine }}:{{ f.listen_port }}<template v-if="f.public_port !== f.listen_port">（外网 {{ f.public_port }}）</template>
                        → {{ f.target_host }}:{{ f.target_port }}
                      </span>
                      <Badge :tone="forwardStatus[f.status].tone">{{ forwardStatus[f.status].label }}</Badge>
                    </li>
                  </ul>

                  <div class="flex flex-wrap items-center justify-between gap-4 pt-2">
                    <span class="text-xs font-medium text-muted tabular whitespace-nowrap">今日 {{ fmt.bytes(e.today_up + e.today_down) }}</span>
                    <div v-if="!e.implicit" class="flex flex-wrap items-center gap-4">
                      <button
                        v-if="e.enabled"
                        type="button"
                        class="nm-btn min-h-11 rounded-[16px] bg-surface px-4 text-sm font-medium text-blurple"
                        @click="entryAction(e, 'disable')"
                      >
                        停用
                      </button>
                      <button
                        v-else
                        type="button"
                        class="nm-btn min-h-11 rounded-[16px] bg-surface px-4 text-sm font-medium text-blurple"
                        @click="entryAction(e, 'enable')"
                      >
                        启用
                      </button>
                      <button
                        type="button"
                        class="nm-btn min-h-11 rounded-[16px] bg-surface px-4 text-sm font-medium text-coral"
                        @click="entryAction(e, 'delete')"
                      >
                        删除
                      </button>
                    </div>
                  </div>
                </div>
              </Card>
            </LoadState>
          </Section>

          <Section title="所属套餐">
            <template #action>
              <Button size="sm" variant="primary" class="min-h-11" :disabled="unattached.length === 0" @click="openAttach">挂到套餐</Button>
            </template>
            <Card class="flex flex-col gap-4 p-6 sm:p-8">
              <div
                v-for="p in n.plans"
                :key="p.id"
                class="nm-well flex flex-col gap-4 rounded-[16px] bg-surface p-4 sm:flex-row sm:items-center sm:justify-between sm:p-6"
              >
                <div class="flex min-w-0 flex-wrap items-center gap-2">
                  <Badge tone="accent">{{ p.name }}</Badge>
                  <span class="text-sm" :class="p.entries !== null && p.entries.length === 0 ? 'text-bad' : 'text-muted'">
                    {{ planEntriesText(p) }}
                  </span>
                </div>
                <div class="flex flex-wrap items-center gap-4 sm:shrink-0">
                  <button
                    v-if="realEntries.length"
                    type="button"
                    class="nm-btn min-h-11 rounded-[16px] bg-surface px-4 text-sm font-medium text-blurple"
                    :aria-label="`修改${p.name}下发的入口`"
                    @click="openPlanEntries(p)"
                  >
                    选入口
                  </button>
                  <button
                    type="button"
                    class="nm-btn min-h-11 rounded-[16px] bg-surface px-4 text-sm font-medium text-muted hover:text-ink"
                    :aria-label="`从${p.name}卸载`"
                    @click="detach(p.code, p.name)"
                  >
                    卸载
                  </button>
                </div>
              </div>
              <p v-if="n.plans.length === 0" class="nm-well rounded-[16px] bg-surface px-4 py-6 text-center text-sm text-muted">
                没有挂到任何套餐，用户看不到这个节点。
              </p>
            </Card>
          </Section>

          <DestinationRanking v-if="n.backend === 'native'" view="node" :target="n.code" />

          <Section title="协议设置" meta="私钥和密码已隐去">
            <Card class="p-6 sm:p-8">
              <dl v-if="settings.length" class="flex flex-col gap-4">
                <div
                  v-for="[k, v] in settings"
                  :key="k"
                  class="nm-well flex flex-col gap-1 rounded-[16px] bg-surface px-4 py-3 sm:flex-row sm:items-baseline sm:gap-6"
                >
                  <dt class="shrink-0 font-mono text-xs font-medium text-muted sm:w-44">{{ k }}</dt>
                  <dd class="min-w-0 flex-1 font-mono text-sm text-ink break-all">{{ show(v) }}</dd>
                </div>
              </dl>
              <p v-else class="nm-well rounded-[16px] bg-surface px-4 py-6 text-center text-sm text-muted">无额外协议设置。</p>
            </Card>
          </Section>
        </div>

        <div class="flex min-w-0 flex-col gap-8 xl:col-span-4">
          <Card v-if="n.runtime" as="section" aria-labelledby="rt-h" class="flex flex-col gap-6 p-6 sm:p-8">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h2 id="rt-h" class="text-base font-semibold text-ink">linknest-node 运行状态</h2>
              <Badge :tone="n.runtime.running ? 'ok' : 'bad'">{{ n.runtime.running ? '运行中' : '未运行' }}</Badge>
            </div>
            <dl class="flex flex-col gap-4">
              <div class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="text-xs font-medium text-muted">用户</dt>
                <dd class="text-sm font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(n.runtime.users) }}</dd>
              </div>
              <div class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="text-xs font-medium text-muted">连接</dt>
                <dd class="text-sm font-semibold text-ink tabular whitespace-nowrap">{{ fmt.num(n.runtime.connections) }}</dd>
              </div>
              <div v-if="n.runtime.listening !== undefined" class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="text-xs font-medium text-muted">端口监听</dt>
                <dd :class="['text-sm font-medium whitespace-nowrap', n.runtime.listening ? 'text-ok' : 'text-bad']">
                  {{ n.runtime.listening ? '正常' : '没有监听' }}
                </dd>
              </div>
              <div v-if="n.runtime.cert_expires_at" class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="text-xs font-medium text-muted">证书到期</dt>
                <dd class="text-sm font-medium text-ink tabular whitespace-nowrap">{{ fmt.date(n.runtime.cert_expires_at) }}</dd>
              </div>
              <div class="nm-well flex items-center justify-between gap-4 rounded-[16px] bg-surface px-4 py-3">
                <dt class="text-xs font-medium text-muted">最近应用</dt>
                <dd class="text-sm font-medium text-ink tabular whitespace-nowrap">{{ fmt.dateTime(n.runtime.applied_at) }}</dd>
              </div>
            </dl>
          </Card>

          <Card as="section" aria-labelledby="ops-h" class="flex flex-col gap-6 p-6 sm:p-8">
            <div class="flex flex-col gap-2">
              <h2 id="ops-h" class="text-base font-semibold text-ink">手动操作</h2>
              <p class="text-sm leading-relaxed text-muted">和 linknest CLI 一样先预演再执行，敏感操作转审批。</p>
            </div>
            <div class="flex flex-col gap-4 sm:flex-row sm:flex-wrap xl:flex-col">
              <Button size="sm" variant="primary" class="min-h-11 justify-center" @click="openEdit">修改</Button>
              <Button size="sm" variant="secondary" class="min-h-11 justify-center" @click="rotate">轮换密钥</Button>
              <Button size="sm" variant="danger" class="min-h-11 justify-center" @click="remove">删除</Button>
            </div>
          </Card>

          <CliHint v-if="n.backend === 'uniproxy'" title="安装或更新节点后端" :command="`linknest node install-cmd ${n.code}`">
            安装命令里含节点密钥，只在终端里取。拿到后用 tolato exec 在机器上原样执行：
          </CliHint>

          <Alert v-if="n.allow_legacy_token" tone="warn">
            这个节点还接受 Xboard 的全局 token。机器换成节点密钥后，迁移过渡期结束时应关掉。
          </Alert>
        </div>
      </div>

      <ChangeDialog v-if="op" v-model:open="opOpen" :title="op.title" :description="op.description" :request="op.request" :confirm-only="op.confirm" @done="done">
        <template v-if="op.title === '修改节点'">
          <Field v-model="edit.name" label="名称" />
          <Field v-model="edit.address" label="连接地址" />
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
            <Field v-model="edit.port" label="对外端口" inputmode="numeric" hint="客户端连接的端口" />
            <Field v-model="edit.serverPort" label="监听端口" inputmode="numeric" hint="节点实际监听" />
            <Field v-model="edit.rate" label="流量倍率" inputmode="numeric" />
          </div>
          <Field v-model="edit.tags" label="标签" hint="逗号分隔；带 standby 标签的节点可被自动处置规则用来替换掉线节点" />
          <Field v-model="edit.cost" label="月成本（元）" hint="只用于成本报表" inputmode="numeric" />
        </template>

        <template v-else-if="op.title === '加入口'">
          <label class="flex flex-col gap-2">
            <span class="text-sm font-medium text-ink">线路</span>
            <div class="relative">
              <select
                v-model="entryForm.route"
                class="nm-field min-h-11 w-full appearance-none rounded-[16px] bg-surface py-3 pr-10 pl-4 text-sm text-ink"
              >
                <option value="">不经过中转（自定义地址）</option>
                <option v-for="r in routes.data.value?.items ?? []" :key="r.id" :value="r.code">
                  {{ r.name }}：{{ r.hops.map((h) => h.host).join(' → ') }}
                </option>
              </select>
              <ChevronDown class="pointer-events-none absolute top-1/2 right-4 size-4 -translate-y-1/2 text-muted" aria-hidden="true" />
            </div>
          </label>
          <Field v-model="entryForm.suffix" label="名称后缀" hint="订阅里为「节点名 · 后缀」，默认线路名" />
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Field v-model="entryForm.address" label="入口地址" hint="中转入口可留空，用第一跳机器的对外地址" />
            <Field v-model="entryForm.port" label="入口端口" inputmode="numeric" hint="中转入口留空，由服务端分配" />
          </div>
        </template>

        <template v-else-if="op.form">
          <label v-if="op.form === 'attach'" class="flex flex-col gap-2">
            <span class="text-sm font-medium text-ink">套餐</span>
            <div class="relative">
              <select
                v-model="attachPlan"
                class="nm-field min-h-11 w-full appearance-none rounded-[16px] bg-surface py-3 pr-10 pl-4 text-sm text-ink"
              >
                <option v-for="p in unattached" :key="p.id" :value="p.code">
                  {{ p.name }}（{{ fmt.num(p.user_count) }} 名用户）
                </option>
              </select>
              <ChevronDown class="pointer-events-none absolute top-1/2 right-4 size-4 -translate-y-1/2 text-muted" aria-hidden="true" />
            </div>
          </label>

          <fieldset v-if="realEntries.length" class="flex flex-col gap-4">
            <legend class="mb-2 text-sm font-medium text-ink">下发的入口</legend>
            <label class="nm-well flex min-h-11 cursor-pointer flex-wrap items-center gap-2 rounded-[16px] bg-surface px-4 py-3 text-sm">
              <input v-model="pick.mode" type="radio" value="all" class="size-4 accent-blurple" />
              <span class="font-medium text-ink">全部入口</span>
              <span class="text-xs text-muted">以后新加的入口也下发</span>
            </label>
            <label class="nm-well flex min-h-11 cursor-pointer flex-wrap items-center gap-2 rounded-[16px] bg-surface px-4 py-3 text-sm">
              <input v-model="pick.mode" type="radio" value="some" class="size-4 accent-blurple" />
              <span class="font-medium text-ink">只下发选中的</span>
              <span class="text-xs text-muted">以后新加的入口不会自动下发</span>
            </label>
            <div v-if="pick.mode === 'some'" class="flex flex-col gap-2 pl-4 sm:pl-6">
              <label
                v-for="e in realEntries"
                :key="e.id"
                class="nm-well flex min-h-11 cursor-pointer flex-wrap items-center gap-2 rounded-[16px] bg-surface px-4 py-3 text-sm"
              >
                <input v-model="pick.ids" type="checkbox" :value="e.id" class="size-4 accent-blurple" />
                <span class="font-medium text-ink">{{ e.name }}</span>
                <Badge>{{ entryKinds[e.kind] }}</Badge>
                <span v-if="!e.enabled" class="text-xs text-muted">（已停用）</span>
                <span class="font-mono text-xs text-muted break-all sm:ml-auto">{{ e.host }}:{{ e.port }}</span>
              </label>
            </div>
          </fieldset>
          <p v-else class="nm-well rounded-[16px] bg-surface px-4 py-3 text-xs leading-relaxed text-muted">
            节点还没有登记入口，订阅里用节点自己的地址；加入口后可以按套餐选择。
          </p>
        </template>
      </ChangeDialog>
    </div>
  </LoadState>
</template>

<style scoped>
.nm-stat-card {
  box-shadow: var(--shadow-extruded);
}

.nm-well,
.nm-icon-well,
.nm-pill-inset {
  box-shadow: var(--shadow-inset);
}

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
</style>
