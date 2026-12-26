<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { ArrowDown, ArrowUp, ExternalLink, Tags } from 'lucide-vue-next'
import { fmt, type Machine, type Node } from '@linknest/api'
import { isOutsideRegion } from './regions'

const props = defineProps<{
  machine: Machine
  nodes: Node[]
  kind: 'front' | 'landing' | 'untagged'
  index: number
  count: number
  target?: boolean
  self?: boolean
}>()
const emit = defineEmits<{ roles: [machine: Machine]; reorder: [direction: number] }>()
const machineNodes = computed(() => props.nodes.filter((node) => props.machine.nodes.some((item) => item.id === node.id)))
const detailNode = computed(() => machineNodes.value[0])
const bytes = computed(() => machineNodes.value.reduce((total, node) => total + node.today_bytes, 0))
const regions = computed(() => {
  const machineRegion = (props.machine as Machine & { region?: string }).region
  return [...new Set([machineRegion, ...machineNodes.value.map((node) => node.region)].filter((region): region is string => typeof region === 'string' && isOutsideRegion(region)))]
})
const status = computed(() => props.machine.status === 'enrolled'
  ? props.machine.connected ? '在线' : '离线'
  : { pending_enroll: '等待接入', not_enrolled: '未接入', revoked: '已吊销' }[props.machine.status])
</script>

<template>
  <article
    class="machine-card" :class="[{ 'is-target': target, 'is-self': self }, `card-${kind}`]"
    :data-landing-host="kind === 'landing' ? machine.host : undefined" data-topology-card
  >
    <span v-if="kind === 'front'" class="card-port port-in" data-port="front-in" :data-port-key="machine.host" aria-hidden="true" />
    <span v-if="kind === 'front'" class="card-port port-out" data-port="front-out" :data-port-key="machine.host" aria-hidden="true" />
    <span v-if="kind === 'landing'" class="socket" data-port="landing" :data-port-key="machine.host" aria-hidden="true"><i /><i /></span>
    <div class="card-title"><h3>{{ machine.host }}</h3><span v-if="machine.roles.length > 1" class="dual-role">双标</span></div>
    <div class="card-status"><span class="status" :class="{ online: machine.connected && machine.status === 'enrolled' }"><i />{{ status }}</span><span v-for="region in regions" :key="region" class="region">{{ region }}</span></div>
    <dl class="card-metrics">
      <div><dt>今日流量</dt><dd>{{ fmt.bytes(bytes) }}</dd></div>
      <div><dt>节点</dt><dd>{{ fmt.num(machine.nodes.length) }}</dd></div>
    </dl>
    <footer>
      <RouterLink :to="{ name: 'machines', query: { host: machine.host } }" :aria-label="`机器详情：${machine.host}`"><span class="action-label">机器</span><ExternalLink /></RouterLink>
      <RouterLink :to="detailNode ? { name: 'node', params: { id: detailNode.code } } : { name: 'nodes' }" :aria-label="detailNode ? `节点详情：${detailNode.name || detailNode.code}` : `节点列表：${machine.host}`"><span class="action-label">节点</span><ExternalLink /></RouterLink>
      <button type="button" class="role-button" :aria-label="`标签：${machine.host}`" @click="emit('roles', machine)"><Tags /></button>
      <div class="sort-controls"><button type="button" :disabled="index === 0" :aria-label="`上移 ${machine.host}`" @click="emit('reorder', -1)"><ArrowUp /></button><button type="button" :disabled="index === count - 1" :aria-label="`下移 ${machine.host}`" @click="emit('reorder', 1)"><ArrowDown /></button></div>
    </footer>
  </article>
</template>

<style scoped>
.machine-card { position: relative; z-index: 3; min-width: 0; padding: 20px 20px 8px; border-radius: 22px; background: var(--topology-base, #e0e5ec); color: #3d526b; box-shadow: 9px 9px 20px #bec7d3, -9px -9px 20px #f7faff; }
.card-title { display: flex; align-items: flex-start; gap: 8px; }
h3 { min-width: 0; flex: 1; margin: 0; font-size: 16px; line-height: 1.5; font-weight: 650; overflow-wrap: normal; word-break: normal; }
.dual-role { flex-shrink: 0; margin-top: 2px; padding: 2px 6px; border-radius: 5px; box-shadow: inset 2px 2px 4px #c3ccd8, inset -2px -2px 4px #f7faff; font-size: 12px; color: #52667e; }
.card-status { display: flex; min-height: 20px; flex-wrap: wrap; align-items: center; gap: 5px 12px; margin-top: 5px; font-size: 12px; color: #62728a; }
.status { display: inline-flex; align-items: center; gap: 5px; }
.status i { width: 5px; height: 5px; border-radius: 50%; background: #9aa8b7; box-shadow: 0 0 0 3px #d8dfe8; }
.status.online i { background: #6a968c; box-shadow: 0 0 5px #8cbbb1; }
.region { overflow-wrap: anywhere; }
.card-metrics { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 12px 18px; margin: 18px 0 6px; font-size: 12px; }
.card-metrics div { min-width: 0; }
dt { color: #62728a; }
dd { margin: 4px 0 0; font-size: 14px; font-weight: 600; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
footer { display: flex; flex-wrap: wrap; align-items: center; gap: 0 8px; font-size: 12px; }
footer a, footer button { display: inline-flex; min-height: 44px; align-items: center; justify-content: center; gap: 4px; color: #536b87; }
footer a { text-decoration: none; }
footer svg { width: 12px; height: 12px; }
footer .role-button { margin-left: auto; min-width: 28px; }
footer .role-button svg { width: 15px; height: 15px; }
.sort-controls { display: flex; }
.sort-controls button { width: 24px; }
button:disabled { opacity: .3; }
.card-port { position: absolute; top: 50%; width: 8px; height: 8px; transform: translateY(-50%); border-radius: 50%; background: #edfaff; box-shadow: 0 0 0 3px #d6e0e9, 0 0 8px #b1c8d8; }
.port-in { left: -4px; }
.port-out { right: -4px; }
.socket { position: absolute; z-index: 1; left: -12px; top: 50%; display: flex; width: 24px; height: 54px; flex-direction: column; align-items: center; justify-content: center; gap: 9px; transform: translateY(-50%); border-radius: 11px; background: var(--topology-base, #e0e5ec); box-shadow: inset 3px 3px 5px #aebed0, inset -3px -3px 5px #fff, 2px 2px 5px #c3ccd8, -2px -2px 5px #f8fbff; }
.socket i { width: 10px; height: 4px; border-radius: 1px; background: #9dadbf; box-shadow: inset 1px 1px 2px #7f95ae, 1px 1px 1px #fff; }
.is-target { outline: 2px solid #8aacae; outline-offset: 6px; }
.is-self { opacity: .55; }
a:focus-visible, button:focus-visible { outline: 2px solid #778dab; outline-offset: 3px; border-radius: 5px; }
@media (max-width: 640px) {
  .machine-card { padding: 10px 7px 7px; border-radius: 14px; }
  .card-landing { padding-left: 22px; }
  h3 { font-size: 12px; line-height: 1.35; }
  .dual-role { margin-top: 0; padding: 2px 4px; font-size: 10px; }
  .card-status { gap: 4px 7px; margin-top: 5px; font-size: 11px; }
  .card-metrics { flex-direction: column; gap: 5px; margin: 9px 0 5px; }
  dt { font-size: 12px; }
  dd { font-size: 12px; }
  footer { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 0; margin-top: 2px; }
  footer a, footer button { width: 100%; min-width: 0; min-height: 30px; gap: 0; }
  .action-label { display: none; }
  footer .role-button { margin-left: 0; }
  footer .role-button svg { width: 14px; height: 14px; }
  .sort-controls { display: contents; }
  .sort-controls button { width: 100%; min-width: 0; min-height: 30px; }
  footer svg { width: 13px; height: 13px; }
}
</style>
