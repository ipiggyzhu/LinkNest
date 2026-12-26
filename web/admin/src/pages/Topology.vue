<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useQuery } from '@tanstack/vue-query'
import { Cable, Unplug } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { api, errorText, fmt, isApiError, type ChangePlan, type List, type Machine, type Node, type RelayRoute } from '@linknest/api'
import { Alert, Button, Card, Dialog, Field, LoadState } from '@linknest/ui'
import ChangeDialog from '../components/ChangeDialog.vue'
import PageHeader from '../components/PageHeader.vue'
import TopologyCanvas from '../components/topology/TopologyCanvas.vue'
import TopologyMachineCard from '../components/topology/TopologyMachineCard.vue'
import type { MachineLink } from '../components/topology/types'
import { isOutsideRegion } from '../components/topology/regions'
import type { ChangeRequest } from '../lib/change'

type Role = Machine['roles'][number]
type OrderGroup = 'front' | 'landing' | 'untagged'
interface DisconnectStep { title: string; request: ChangeRequest; routeId?: number }

const machineQuery = useQuery({ queryKey: ['machines'], queryFn: () => api.get<List<Machine>>('/api/v1/machines'), refetchInterval: 15_000 })
const nodeQuery = useQuery({ queryKey: ['nodes'], queryFn: () => api.get<List<Node>>('/api/v1/nodes'), refetchInterval: 15_000 })
const routeQuery = useQuery({ queryKey: ['routes'], queryFn: () => api.get<List<RelayRoute>>('/api/v1/routes'), refetchInterval: 15_000 })
const machines = computed(() => machineQuery.data.value?.items ?? [])
const nodes = computed(() => nodeQuery.data.value?.items ?? [])
const routes = computed(() => routeQuery.data.value?.items ?? [])
const loading = computed(() => machineQuery.isPending.value || nodeQuery.isPending.value || routeQuery.isPending.value)
const loadError = computed(() => machineQuery.error.value ?? nodeQuery.error.value ?? routeQuery.error.value)
const nodeById = computed(() => new Map(nodes.value.map((node) => [node.id, node])))
const machineByHost = computed(() => new Map(machines.value.map((machine) => [machine.host, machine])))
const roleMachines = (role: Role) => machines.value.filter((machine) => machine.roles.includes(role))
const orderKey = 'linknest-topology-order'
const orderGroups: OrderGroup[] = ['front', 'landing', 'untagged']

function readOrder(): Record<OrderGroup, string[]> {
  const saved: Record<OrderGroup, string[]> = { front: [], landing: [], untagged: [] }
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(orderKey) ?? '{}')
    if (stored && typeof stored === 'object') {
      for (const group of orderGroups) {
        const values = (stored as Record<string, unknown>)[group]
        if (Array.isArray(values)) saved[group] = [...new Set(values.filter((value): value is string => typeof value === 'string'))]
      }
    }
  } catch {
    return saved
  }
  return saved
}

const order = ref(readOrder())
function sorted<Item>(items: Item[], group: OrderGroup, key: (item: Item) => string): Item[] {
  const positions = new Map(order.value[group].map((value, index) => [value, index]))
  return [...items].sort((first, second) => (positions.get(key(first)) ?? Infinity) - (positions.get(key(second)) ?? Infinity) || key(first).localeCompare(key(second)))
}

const fronts = computed(() => sorted(roleMachines('front'), 'front', (machine) => machine.host))
const landings = computed(() => sorted(roleMachines('landing'), 'landing', (machine) => machine.host))
const untagged = computed(() => sorted(machines.value.filter((machine) => machine.roles.length === 0), 'untagged', (machine) => machine.host))

watch([machines, nodes], () => {
  if (!machineQuery.data.value || !nodeQuery.data.value) return
  const available: Record<OrderGroup, string[]> = {
    front: roleMachines('front').map((machine) => machine.host),
    landing: roleMachines('landing').map((machine) => machine.host),
    untagged: machines.value.filter((machine) => machine.roles.length === 0).map((machine) => machine.host),
  }
  for (const group of orderGroups) {
    const existing = order.value[group].filter((key) => available[group].includes(key))
    order.value[group] = [...existing, ...available[group].filter((key) => !existing.includes(key)).sort()]
  }
}, { immediate: true })
watch(order, (value) => {
  try {
    localStorage.setItem(orderKey, JSON.stringify(value))
  } catch {
    return
  }
}, { deep: true, immediate: true })

function moveCard(group: OrderGroup, key: string, direction: number) {
  const values = [...order.value[group]]
  const index = values.indexOf(key)
  const destination = index + direction
  if (index < 0 || destination < 0 || destination >= values.length) return
  values.splice(index, 1)
  values.splice(destination, 0, key)
  order.value[group] = values
}

const links = computed(() => {
  const owner = new Map<number, string>()
  for (const machine of landings.value) for (const node of machine.nodes) owner.set(node.id, machine.host)
  const grouped = new Map<string, MachineLink>()
  for (const route of routes.value) {
    const front = route.hops[0]?.host
    if (!front || !machineByHost.value.get(front)?.roles.includes('front')) continue
    for (const entry of route.entries) {
      const landing = owner.get(entry.node_id)
      if (!landing || landing === front) continue
      const key = JSON.stringify([front, landing])
      const link = grouped.get(key) ?? { key, front, landing, entries: [], todayBytes: 0, state: 'normal' }
      link.entries.push({ entry, routeId: route.id })
      link.todayBytes += entry.today_up + entry.today_down
      grouped.set(key, link)
    }
  }
  for (const link of grouped.values()) {
    const enabled = link.entries.filter(({ entry }) => entry.enabled)
    link.state = enabled.length === 0 ? 'disabled' : enabled.some(({ entry }) => !entry.available || entry.forwards.some((forward) => forward.status === 'failed')) ? 'failed' : 'normal'
  }
  return [...grouped.values()]
})
const errorMessages: Record<string, string> = {
  front_role_required: '前置机缺少前置标签',
  landing_role_required: '落地机缺少落地标签',
  machine_not_enrolled: '前置机未接入 linknest-node',
  landing_has_no_nodes: '落地机没有节点',
  node_not_on_landing_machine: '节点不属于该落地机',
  port_exhausted: '前置机端口段不足，请先去机器页修改网络端口段',
  machine_link_exists: '已全部连通',
  machine_link_race: '并发冲突，请重试',
}
function topologyError(error: unknown) {
  if (isApiError(error) && errorMessages[error.code]) return errorMessages[error.code]
  const message = errorText(error)
  return Object.entries(errorMessages).find(([code]) => message.includes(code))?.[1] ?? message
}

const roleOpen = ref(false)
const roleMachine = ref<Machine>()
const frontChecked = ref(false)
const landingChecked = ref(false)
function openRoles(machine: Machine) {
  roleMachine.value = machine
  frontChecked.value = machine.roles.includes('front')
  landingChecked.value = machine.roles.includes('landing')
  roleOpen.value = true
}
function roleRequest(): ChangeRequest {
  if (!roleMachine.value) throw new Error('请先选择机器')
  const roles: Role[] = []
  if (frontChecked.value) roles.push('front')
  if (landingChecked.value) roles.push('landing')
  return { method: 'patch', path: '/api/v1/machines/{id}/roles', params: { id: roleMachine.value.host }, body: { roles } }
}

const linkOpen = ref(false)
const linkFront = ref('')
const linkLanding = ref('')
const linkName = ref('')
const selectedNodes = ref<string[]>([])
const pendingReconnect = ref<{ front: string; landing: string }>()
const landingNodes = computed(() => machineByHost.value.get(linkLanding.value)?.nodes ?? [])
function selectLanding(host: string) {
  linkLanding.value = host
  selectedNodes.value = (machineByHost.value.get(host)?.nodes ?? []).map((node) => node.code)
  linkName.value = `${linkFront.value} → ${host}`
}
function openLink(front: Machine, landing?: Machine) {
  const target = landing ?? landings.value.find((machine) => machine.host !== front.host)
  if (!target) {
    toast.error('请先给另一台机器打落地标签')
    return
  }
  if (disconnectQueue.value.length || disconnectOpen.value || linkOpen.value) return
  const existing = links.value.find((link) => link.front === front.host && link.landing !== target.host)
  if (existing) {
    pendingReconnect.value = { front: front.host, landing: target.host }
    openDisconnect(existing)
    return
  }
  if (links.value.some((link) => link.front === front.host && link.landing === target.host)) return
  linkFront.value = front.host
  selectLanding(target.host)
  linkOpen.value = true
}
function linkRequest(): ChangeRequest {
  const front = machineByHost.value.get(linkFront.value)
  const landing = machineByHost.value.get(linkLanding.value)
  if (!front?.roles.includes('front')) throw new Error(errorMessages.front_role_required)
  if (!landing?.roles.includes('landing')) throw new Error(errorMessages.landing_role_required)
  if (front.host === landing.host) throw new Error('不能连接机器自身')
  if (links.value.some((link) => link.front === front.host && link.landing !== landing.host)) throw new Error('请先断开这台前置已有的连线')
  if (front.status !== 'enrolled') throw new Error(errorMessages.machine_not_enrolled)
  if (!landing.nodes.length) throw new Error(errorMessages.landing_has_no_nodes)
  if (!selectedNodes.value.length) throw new Error('请至少选择一个落地节点')
  if (selectedNodes.value.some((code) => !landing.nodes.some((node) => node.code === code))) throw new Error(errorMessages.node_not_on_landing_machine)
  if (!linkName.value.trim()) throw new Error('请输入连线名称')
  const body: Record<string, unknown> = { front_machine: front.host, landing_machine: landing.host, name: linkName.value.trim() }
  if (selectedNodes.value.length !== landing.nodes.length) body.nodes = [...selectedNodes.value]
  return { method: 'post', path: '/api/v1/machine-links', body }
}

const disconnectOpen = ref(false)
const disconnectLink = ref<MachineLink>()
const disconnectQueue = ref<DisconnectStep[]>([])
const disconnectStep = ref<DisconnectStep>()
const disconnectStepOpen = ref(false)
const disconnectAdvancing = ref(false)
const disconnectProgress = ref(0)
const disconnectTotal = ref(0)
function openDisconnect(link: MachineLink) {
  if (disconnectQueue.value.length) return
  disconnectLink.value = link
  disconnectOpen.value = true
}
async function showNextDisconnect() {
  try {
    while (disconnectQueue.value.length) {
      const step = disconnectQueue.value[0]
      if (step.routeId !== undefined) {
        const route = await api.get<RelayRoute>('/api/v1/routes/{id}', { params: { id: step.routeId } })
        if (route.entries.length) {
          toast('线路仍有其他入口，已保留线路')
          disconnectQueue.value.shift()
          disconnectProgress.value += 1
          continue
        }
      }
      disconnectStep.value = step
      await nextTick()
      disconnectStepOpen.value = true
      return
    }
    disconnectStep.value = undefined
    toast.success('连线已断开')
    await Promise.all([routeQuery.refetch(), machineQuery.refetch(), nodeQuery.refetch()])
    const reconnect = pendingReconnect.value
    pendingReconnect.value = undefined
    if (reconnect && !links.value.some((link) => link.front === reconnect.front)) {
      const front = machineByHost.value.get(reconnect.front)
      const landing = machineByHost.value.get(reconnect.landing)
      if (front && landing) openLink(front, landing)
    } else if (reconnect) {
      toast.error('原连线仍有入口，未切换落地机')
    }
  } catch (error) {
    pendingReconnect.value = undefined
    disconnectQueue.value = []
    disconnectStep.value = undefined
    toast.error(`断线已停止：${topologyError(error)}`)
  }
}
async function beginDisconnect() {
  const link = disconnectLink.value
  if (!link) return
  disconnectQueue.value = link.entries.map(({ entry }) => ({
    title: `删除入口：${entry.node} · ${entry.host}:${entry.port}`,
    request: { method: 'delete', path: '/api/v1/nodes/{id}/entries/{entry}', params: { id: entry.node_id, entry: entry.id } },
  }))
  for (const routeId of new Set(link.entries.map((item) => item.routeId))) {
    disconnectQueue.value.push({ title: '入口删除后清理空线路', routeId, request: { method: 'delete', path: '/api/v1/routes/{id}', params: { id: routeId } } })
  }
  disconnectTotal.value = disconnectQueue.value.length
  disconnectProgress.value = 0
  disconnectAdvancing.value = true
  disconnectOpen.value = false
  await nextTick()
  await showNextDisconnect()
  disconnectAdvancing.value = false
}
function disconnectRequest(): ChangeRequest {
  if (!disconnectStep.value) throw new Error('没有待执行的断线步骤')
  return disconnectStep.value.request
}
async function disconnectDone(plan: ChangePlan) {
  if (plan.status !== 'applied') {
    pendingReconnect.value = undefined
    disconnectQueue.value = []
    disconnectStep.value = undefined
    toast(plan.status === 'pending_approval' ? '断线已暂停，审批通过后请回到拓扑继续剩余操作' : `断线已停止：${topologyError(plan.error ?? plan.status)}`)
    return
  }
  disconnectAdvancing.value = true
  disconnectQueue.value.shift()
  disconnectProgress.value += 1
  await nextTick()
  await showNextDisconnect()
  disconnectAdvancing.value = false
}
watch(disconnectStepOpen, (open) => {
  if (!open && !disconnectAdvancing.value && disconnectQueue.value.length) {
    pendingReconnect.value = undefined
    disconnectQueue.value = []
    disconnectStep.value = undefined
    toast('断线已停止，已执行的步骤不会撤销')
  }
})
watch(disconnectOpen, (open) => {
  if (!open && !disconnectAdvancing.value) pendingReconnect.value = undefined
})

function retry() {
  void machineQuery.refetch()
  void nodeQuery.refetch()
  void routeQuery.refetch()
}
</script>

<template>
  <div class="topology-page">
    <PageHeader title="链式代理"><Button @click="retry">刷新</Button></PageHeader>
    <LoadState :loading="loading" :error="loadError" :message="loadError ? topologyError(loadError) : undefined" @retry="retry">
      <Card v-if="!machines.length" class="flex flex-col items-center gap-5 p-10 text-center">
        <Cable class="size-8 text-muted" aria-hidden="true" />
        <h2 class="text-xl font-semibold text-ink">还没有机器</h2>
        <RouterLink :to="{ name: 'machines' }" class="topology-action">去接入机器</RouterLink>
      </Card>
      <template v-else>
        <TopologyCanvas :fronts="fronts" :landings="landings" :nodes="nodes" :links="links" @connect="openLink" @disconnect="openDisconnect" @roles="openRoles" @reorder="moveCard" />
        <section v-if="untagged.length" class="untagged-section" aria-labelledby="untagged-title">
          <h2 id="untagged-title">未打标签 <span>{{ fmt.num(untagged.length) }}</span></h2>
          <div class="untagged-grid"><TopologyMachineCard v-for="(machine, index) in untagged" :key="machine.host" :machine="machine" :nodes="nodes" kind="untagged" :index="index" :count="untagged.length" @roles="openRoles" @reorder="moveCard('untagged', machine.host, $event)" /></div>
        </section>
      </template>
    </LoadState>

    <ChangeDialog v-model:open="roleOpen" :title="`机器标签：${roleMachine?.host ?? ''}`" description="前置负责流量接入，落地承载节点；可同时选择，全部关闭则清除标签。" :request="roleRequest">
      <label class="role-switch"><span><strong>前置</strong><small>作为链路第一跳接收流量</small></span><input v-model="frontChecked" type="checkbox" role="switch" class="topology-checkbox" /></label>
      <label class="role-switch"><span><strong>落地</strong><small>承载最终代理节点</small></span><input v-model="landingChecked" type="checkbox" role="switch" class="topology-checkbox" /></label>
    </ChangeDialog>

    <ChangeDialog v-model:open="linkOpen" title="连接前置与落地" description="先预演端口分配与入口变更，确认后再建立连接；影响较大时需要审批。" :request="linkRequest">
      <div class="card-well text-sm"><span class="text-muted">前置机器</span><p class="mt-1 break-all font-semibold text-ink">{{ linkFront }}</p></div>
      <label class="flex min-w-0 flex-col gap-2 text-xs text-muted">落地机器<select :value="linkLanding" class="topology-select" @change="selectLanding(($event.target as HTMLSelectElement).value)"><option v-for="machine in landings.filter((item) => item.host !== linkFront)" :key="machine.host" :value="machine.host">{{ machine.host }}</option></select></label>
      <Field v-model="linkName" label="连线名称" required />
      <fieldset class="flex min-w-0 flex-col gap-3"><legend class="mb-3 text-xs font-medium text-muted">落地节点（默认全部，可取消部分）</legend><label v-for="node in landingNodes" :key="node.id" class="node-option"><input v-model="selectedNodes" :value="node.code" type="checkbox" class="topology-checkbox" /><span class="min-w-0"><strong class="block break-words text-sm text-ink">{{ node.name || node.code }}</strong><small class="break-words text-muted">{{ nodeById.get(node.id)?.protocol }}<template v-if="nodeById.get(node.id)?.region && isOutsideRegion(nodeById.get(node.id)!.region)"> · {{ nodeById.get(node.id)?.region }}</template></small></span></label><p v-if="!landingNodes.length" class="text-sm text-muted">落地机没有节点，请先去节点页添加。</p></fieldset>
    </ChangeDialog>

    <Dialog v-model:open="disconnectOpen" :title="pendingReconnect ? '先断开，再连接？' : '断开这条连线？'" description="逐项删除下列入口，再清理空线路；每一步都先预演、确认后执行。">
      <div class="card-well break-all text-sm font-semibold text-ink">{{ disconnectLink?.front }} → {{ disconnectLink?.landing }}<p v-if="pendingReconnect" class="mt-2 text-sm font-normal text-muted">断开后连接 {{ pendingReconnect.landing }}</p></div>
      <ul class="flex flex-col gap-3 text-sm text-ink"><li v-for="item in disconnectLink?.entries ?? []" :key="`${item.entry.node_id}-${item.entry.id}`" class="card-well"><p class="break-words font-medium">{{ item.entry.node || `节点 ${item.entry.node_id}` }}</p><p class="mt-1 break-all text-xs text-muted">{{ item.entry.host }}:{{ item.entry.port }} · 入口 {{ item.entry.id }}</p></li></ul>
      <Alert tone="warn">断线会影响使用这些入口的订阅。失败停在当前步骤，取消不会撤销已执行操作；如需审批，将暂停后续删除。仍有其他入口的线路会保留。</Alert>
      <div class="flex flex-wrap justify-end gap-3"><Button @click="disconnectOpen = false">取消</Button><Button variant="primary" @click="beginDisconnect"><Unplug class="mr-2 size-4" aria-hidden="true" />开始逐项预演</Button></div>
    </Dialog>
    <ChangeDialog v-if="disconnectStep" :key="JSON.stringify(disconnectStep.request.params)" v-model:open="disconnectStepOpen" :title="`断线预演 ${disconnectProgress + 1}/${disconnectTotal}`" :description="disconnectStep.title" :request="disconnectRequest" confirm-only @done="disconnectDone" />
  </div>
</template>

<style scoped>
.topology-page { display: flex; min-width: 0; max-width: 100%; flex-direction: column; gap: 30px; }
.untagged-section { display: flex; min-width: 0; flex-direction: column; gap: 24px; padding-top: 12px; }
.untagged-section h2 { font-size: 16px; font-weight: 600; color: #3d526b; }
.untagged-section h2 span { margin-left: 8px; font-size: 13px; font-weight: 400; color: #62728a; }
.untagged-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 240px), 1fr)); gap: 28px; }
.topology-action { display: inline-flex; min-height: 44px; align-items: center; justify-content: center; padding: 10px 16px; border-radius: 12px; background: var(--color-surface); color: #536b87; box-shadow: var(--shadow-extruded); font-size: 13px; text-decoration: none; }
.card-well { min-width: 0; padding: 16px; border-radius: 14px; background: var(--color-surface); box-shadow: var(--shadow-inset); }
.role-switch, .node-option { display: flex; min-width: 0; min-height: 60px; align-items: center; gap: 14px; padding: 14px; border-radius: 14px; box-shadow: var(--shadow-inset); }
.role-switch { justify-content: space-between; }
.role-switch strong { display: block; color: var(--color-ink); font-size: 14px; }
.role-switch small { display: block; margin-top: 4px; color: var(--color-muted); font-size: 12px; }
.topology-checkbox { width: 20px; height: 20px; flex-shrink: 0; accent-color: #778dab; }
.topology-select { min-width: 0; min-height: 44px; padding: 12px; border: 0; border-radius: 12px; background: var(--color-surface); color: var(--color-ink); box-shadow: var(--shadow-inset); font-size: 14px; }
button:focus-visible, a:focus-visible, input:focus-visible, select:focus-visible { outline: 2px solid #778dab; outline-offset: 4px; }
@media (max-width: 640px) {
  .topology-page { gap: 24px; }
  .untagged-grid { gap: 24px; }
}
</style>
