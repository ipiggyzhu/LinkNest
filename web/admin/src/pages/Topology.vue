<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { usePageQuery } from '@linknest/ui'
import { adminQueries } from '../lib/queries'
import { Cable, Unplug } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { api, errorText, fmt, isApiError, type ChangePlan, type DiscoveredLink, type Machine, type RelayRoute } from '@linknest/api'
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

const machineQuery = usePageQuery({ ...adminQueries.machines, refetchInterval: 15_000 })
const nodeQuery = usePageQuery({ ...adminQueries.nodes, refetchInterval: 15_000 })
const routeQuery = usePageQuery({ ...adminQueries.routes, refetchInterval: 15_000 })
const discoveredQuery = usePageQuery({ ...adminQueries.discoveredLinks, refetchInterval: 30_000 })
const machines = computed(() => machineQuery.data.value?.items ?? [])
const nodes = computed(() => nodeQuery.data.value?.items ?? [])
const routes = computed(() => routeQuery.data.value?.items ?? [])
const discoveredLinks = computed(() => discoveredQuery.data.value?.items ?? [])
const unparsedEvidence = computed(() => discoveredQuery.data.value?.unparsed_evidence ?? [])
const discoveryLoaded = computed(() => Boolean(discoveredQuery.data.value) || Boolean(discoveredQuery.error.value))
const discoveryLoadError = computed(() => discoveredQuery.error.value)
const discoveryFetching = computed(() => discoveredQuery.isFetching.value)
const loading = computed(() => machineQuery.isPending.value || nodeQuery.isPending.value || routeQuery.isPending.value)
const loadError = computed(() => machineQuery.error.value ?? nodeQuery.error.value ?? routeQuery.error.value)
const nodeById = computed(() => new Map(nodes.value.map((node) => [node.id, node])))
const machineByHost = computed(() => new Map(machines.value.map((machine) => [machine.host, machine])))
const adoptedRouteIds = computed(() => new Set(discoveredLinks.value.filter((item) => item.status === 'adopted' && item.route_id !== undefined).map((item) => item.route_id)))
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
      const link = grouped.get(key) ?? { key, front, landing, origin: adoptedRouteIds.value.has(route.id) ? 'adopted_manual' : 'managed', entries: [], todayBytes: 0, state: 'normal' }
      if (adoptedRouteIds.value.has(route.id)) link.origin = 'adopted_manual'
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

const selectedDiscovery = ref<DiscoveredLink>()
const discoveryAction = ref<'adopt' | 'managed'>('adopt')
const discoveryDialogOpen = ref(false)
const selectedMappings = ref<Record<string, number>>({})
const landingNodeOptions = computed(() => landings.value.flatMap((machine) => machine.nodes.flatMap((reference) => {
  const node = nodeById.value.get(reference.id)
  return node ? [{ machine, node }] : []
})))

function mappingOptions(item: DiscoveredLink) {
  const machine = item.landing_machine ? machines.value.find((candidate) => candidate.host === item.landing_machine) : undefined
  return machine ? landingNodeOptions.value.filter((option) => option.machine.host === machine.host) : landingNodeOptions.value
}

function needsMapping(item: DiscoveredLink) {
  return item.status === 'needs_mapping' || item.external_target || Boolean(item.conflicts?.length)
}

function discoverySource(item: DiscoveredLink) {
  const sources = [...new Set(item.hops.map((hop) => hop.source).filter((source): source is string => Boolean(source)))]
  return sources.length ? sources.map((source) => source.toLowerCase() === 'dnat' ? 'DNAT' : source).join(' / ') : '来源未标注'
}

function discoveryIssue(item: DiscoveredLink) {
  if (item.status === 'adopted') return ''
  const conflict = item.conflicts?.[0]
  const portTaken = conflict?.match(/^port_taken:.*:(\d+)$/)
  if (portTaken) return `端口 ${portTaken[1]} 已有登记转发，认领前请核对`
  return item.problem || (conflict ? '发现端口冲突，认领前请核对' : item.external_target ? '目标为外部地址，请选择实际落地节点' : item.status === 'needs_mapping' ? '未匹配到落地节点' : '')
}

function openDiscovery(item: DiscoveredLink, action: 'adopt' | 'managed') {
  selectedDiscovery.value = item
  discoveryAction.value = action
  if (action === 'adopt' && item.landing_node_id) selectedMappings.value[item.id] = item.landing_node_id
  discoveryDialogOpen.value = true
}

function discoveryRequest(): ChangeRequest {
  const item = selectedDiscovery.value
  if (!item) throw new Error('请选择一条发现链路')
  if (discoveryAction.value === 'managed') {
    return { method: 'post', path: '/api/v1/discovered-links/{id}:managed', params: { id: item.id }, body: {} }
  }
  const landingNodeId = selectedMappings.value[item.id]
  if (needsMapping(item) && !landingNodeId) throw new Error('先点选一个落地节点')
  return { method: 'post', path: '/api/v1/discovered-links/{id}:adopt', params: { id: item.id }, body: landingNodeId ? { landing_node_id: landingNodeId } : {} }
}

function discoveryError(error: unknown) {
  if (isApiError(error, 'port_range_required')) return `${error.message || 'NAT 前置机未配置可分配端口段'}${error.hint ? `。${error.hint}` : ''}`
  return errorText(error)
}

async function discoveryDone(plan: ChangePlan) {
  if (plan.status !== 'applied') return
  await Promise.all([discoveredQuery.refetch(), machineQuery.refetch(), nodeQuery.refetch(), routeQuery.refetch()])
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
    <section v-if="discoveryLoaded" class="discovery-panel" aria-labelledby="discovery-title">
      <header class="discovery-heading">
        <div class="min-w-0"><h2 id="discovery-title">发现已有链路</h2><p v-if="discoveredLinks.length">先认领登记，再决定是否转成托管入口。</p><p v-else-if="unparsedEvidence.length">发现无法解析的证据，核对后再处理。</p><p v-else>已自动扫描，暂未发现手动链路。</p></div>
        <Button class="discovery-refresh" :loading="discoveryFetching" @click="discoveredQuery.refetch()">重新扫描</Button>
      </header>
      <Alert v-if="discoveryLoadError" tone="warn">{{ errorText(discoveryLoadError) }}</Alert>
      <div v-if="discoveredLinks.length" class="discovery-grid">
        <article v-for="item in discoveredLinks" :key="item.id" class="discovery-card">
          <div class="discovery-card-top">
            <span class="discovery-status" :class="`status-${item.status}`">{{ item.status === 'adopted' ? '已纳管' : item.status === 'needs_mapping' ? '待映射' : '待认领' }}</span>
            <span class="discovery-protocol">{{ item.protocol.toUpperCase() }}</span>
          </div>
          <div class="discovery-route">
            <span class="discovery-machine">{{ item.front_machine }}<small>入口 {{ item.public_port || item.listen_port }}</small></span>
            <span class="discovery-arrow" aria-hidden="true">→</span>
            <span class="discovery-machine">{{ item.landing_node || (item.external_target ? '外部目标' : item.landing_machine) || '待选择落地节点' }}<small>{{ item.landing_machine || '落地待确认' }}</small></span>
          </div>
          <div class="discovery-meta"><span>来源：{{ discoverySource(item) }}</span><span v-if="item.route_id">线路 #{{ item.route_id }}</span></div>
          <p v-if="discoveryIssue(item)" class="discovery-issue">{{ discoveryIssue(item) }}</p>
          <label v-if="item.status !== 'adopted' && needsMapping(item)" class="discovery-mapping">选择落地节点
            <select v-model.number="selectedMappings[item.id]" class="topology-select" :aria-label="`为 ${item.front_machine} 选择落地节点`">
              <option :value="undefined" disabled>点选现有节点</option>
              <option v-for="option in mappingOptions(item)" :key="option.node.id" :value="option.node.id">{{ option.machine.host }} · {{ option.node.name || option.node.code }}</option>
            </select>
          </label>
          <footer class="discovery-actions">
            <Button v-if="item.status !== 'adopted'" variant="primary" class="min-h-[44px]" :disabled="needsMapping(item) && !selectedMappings[item.id]" @click="openDiscovery(item, 'adopt')">认领</Button>
            <Button v-else variant="primary" class="min-h-[44px]" @click="openDiscovery(item, 'managed')">转托管</Button>
          </footer>
        </article>
      </div>
      <details v-if="unparsedEvidence.length" class="unparsed-box">
        <summary>无法解析的原始证据 <span>{{ unparsedEvidence.length }}</span></summary>
        <p class="scan-scope">扫描范围：节点上报的 addr、iptables、nft、进程、realm、haproxy、nginx 证据；原始行仅供核对，不会据此自动认领。</p>
        <article v-for="(evidence, index) in unparsedEvidence" :key="`${evidence.machine}-${evidence.scanned_at}-${index}`" class="evidence-row">
          <div><strong>{{ evidence.machine }}</strong><time>{{ fmt.date(evidence.scanned_at) }}</time></div>
          <pre>{{ evidence.raw }}</pre>
        </article>
      </details>
    </section>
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

    <ChangeDialog
      v-model:open="discoveryDialogOpen"
      :title="discoveryAction === 'managed' ? '转为托管链路' : '认领已有链路'"
      :description="discoveryAction === 'managed' ? '并行创建新托管入口，确认后切换订阅。' : '只登记现有 manual 转发，不改订阅、不下发规则；先看预演，再确认认领。'"
      :request="discoveryRequest"
      :format-error="discoveryError"
      :preview-note="discoveryAction === 'managed' ? '回滚可切回 manual；旧机器转发不会自动停止，是否停用由你决定。' : undefined"
      @done="discoveryDone"
    >
      <div v-if="selectedDiscovery" class="card-well discovery-preview-summary">
        <strong>{{ selectedDiscovery.front_machine }}:{{ selectedDiscovery.public_port || selectedDiscovery.listen_port }}</strong>
        <span>→</span>
        <strong>{{ selectedDiscovery.landing_node || selectedDiscovery.landing_machine || '所选落地节点' }}</strong>
        <p v-if="discoveryAction === 'managed'">新托管入口就绪后切换订阅。</p>
      </div>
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
.discovery-panel { display: flex; min-width: 0; flex-direction: column; gap: 14px; padding: 20px; border: 1px solid #d5e0e8; border-radius: 22px; background: linear-gradient(145deg, #e7edf2, #dce4ec); box-shadow: 7px 7px 16px #c6cfd8, -7px -7px 16px #f8fbff; }
.discovery-heading { display: flex; min-width: 0; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; }
.discovery-heading h2 { margin: 0; color: #344c61; font-size: 17px; font-weight: 650; }
.discovery-heading p { margin: 3px 0 0; color: #687c8f; font-size: 12px; line-height: 1.45; }
.discovery-refresh { min-height: 40px; }
.discovery-grid { display: grid; min-width: 0; grid-template-columns: repeat(auto-fit, minmax(min(100%, 310px), 1fr)); gap: 14px; }
.discovery-card { display: flex; min-width: 0; flex-direction: column; gap: 12px; padding: 16px; border: 1px solid #edf2f6; border-radius: 18px; background: #e3e9ef; box-shadow: inset 2px 2px 5px #c9d2dc, inset -2px -2px 5px #f5faff; }
.discovery-card-top, .discovery-meta, .discovery-actions { display: flex; min-width: 0; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px; }
.discovery-status { padding: 4px 9px; border-radius: 999px; background: #d8e0e8; color: #5d7186; box-shadow: inset 1px 1px 2px #c1ccd6, inset -1px -1px 2px #f6faff; font-size: 11px; }
.status-adopted { background: #d8e9e1; color: #426e5e; }
.status-needs_mapping { background: #f0e6cf; color: #826b3b; }
.discovery-protocol { color: #536b87; font-size: 11px; font-weight: 700; letter-spacing: .04em; }
.discovery-route { display: grid; min-width: 0; grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr); align-items: center; gap: 9px; }
.discovery-machine { min-width: 0; color: #344c61; font-size: 13px; font-weight: 650; overflow-wrap: anywhere; }
.discovery-machine small { display: block; margin-top: 3px; color: #708297; font-size: 11px; font-weight: 450; }
.discovery-arrow { color: #679383; font-size: 18px; }
.discovery-meta { justify-content: flex-start; gap: 5px 14px; color: #728397; font-size: 11px; }
.discovery-issue { margin: -3px 0 0; color: #8c6841; font-size: 12px; line-height: 1.45; overflow-wrap: anywhere; }
.discovery-mapping { display: flex; min-width: 0; flex-direction: column; gap: 6px; color: #667a8e; font-size: 11px; }
.discovery-mapping .topology-select { width: 100%; min-height: 42px; padding: 9px 11px; font-size: 12px; }
.discovery-actions { justify-content: flex-end; padding-top: 1px; }
.unparsed-box { overflow: hidden; border-radius: 14px; background: #e2e8ee; box-shadow: inset 2px 2px 5px #c8d1db, inset -2px -2px 5px #f6faff; }
.unparsed-box summary { min-height: 44px; padding: 13px 15px; color: #536b87; font-size: 12px; font-weight: 600; cursor: pointer; }
.unparsed-box summary span { margin-left: 5px; color: #8292a2; font-weight: 450; }
.scan-scope { margin: 0; padding: 0 15px 12px; color: #718295; font-size: 11px; line-height: 1.55; }
.evidence-row { min-width: 0; padding: 12px 15px; border-top: 1px solid #d2dce5; }
.evidence-row > div { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 5px 12px; color: #536b87; font-size: 11px; }
.evidence-row time { color: #8493a1; }
.evidence-row pre { max-height: 180px; margin: 8px 0 0; overflow: auto; color: #495e72; font: 11px/1.5 ui-monospace, SFMono-Regular, Menlo, monospace; white-space: pre-wrap; overflow-wrap: anywhere; }
.discovery-preview-summary { display: flex; min-width: 0; flex-wrap: wrap; align-items: baseline; gap: 6px 10px; color: #4a6176; font-size: 13px; overflow-wrap: anywhere; }
.discovery-preview-summary p { flex-basis: 100%; margin: 4px 0 0; color: #758699; font-size: 12px; line-height: 1.5; }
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
  .discovery-panel { gap: 12px; padding: 14px; border-radius: 18px; }
  .discovery-heading h2 { font-size: 15px; }
  .discovery-refresh { min-height: 38px; padding-inline: 12px; font-size: 12px; }
  .discovery-grid { grid-template-columns: minmax(0, 1fr); gap: 10px; }
  .discovery-card { gap: 10px; padding: 13px; border-radius: 15px; }
  .discovery-route { gap: 7px; }
  .discovery-machine { font-size: 12px; }
  .discovery-machine small { font-size: 10px; }
  .discovery-actions > button { width: 100%; }
  .untagged-grid { gap: 24px; }
}
</style>
