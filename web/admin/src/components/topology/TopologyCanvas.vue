<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { fmt, type Machine, type Node } from '@linknest/api'
import TopologyComputer from './TopologyComputer.vue'
import TopologyMachineCard from './TopologyMachineCard.vue'
import type { MachineLink } from './types'

interface Point { x: number; y: number }
interface Fiber { key: string; path: string; wall?: Point }
interface Plug {
  host: string
  start: Point
  rest: Point
  x: number
  y: number
  velocityX: number
  velocityY: number
  angle: number
  angularVelocity: number
  link?: MachineLink
}
interface Drag { pointerId: number; host: string; clientX: number; clientY: number; offset: Point; start: Point; moved: boolean; target?: string }

const props = defineProps<{ fronts: Machine[]; landings: Machine[]; nodes: Node[]; links: MachineLink[] }>()
const emit = defineEmits<{
  connect: [front: Machine, landing?: Machine]
  disconnect: [link: MachineLink]
  roles: [machine: Machine]
  reorder: [group: 'front' | 'landing', host: string, direction: number]
}>()
const canvas = ref<HTMLElement>()
const scroller = ref<HTMLElement>()
const wall = ref<HTMLElement>()
const size = ref({ width: 1100, height: 700 })
const fibers = ref<Fiber[]>([])
const plugs = ref<Plug[]>([])
const drag = ref<Drag>()
const reducedMotion = ref(true)
const visible = ref(true)
const motionEnabled = computed(() => !reducedMotion.value && visible.value)
const prefix = `topology-${useId().replace(/:/g, '')}`
let captureElement: HTMLElement | undefined
let observer: ResizeObserver | undefined
let preference: MediaQueryList | undefined
let measureFrame = 0
let motionFrame = 0
let lastTime = 0

function port(kind: string, key: string | undefined, bounds: DOMRect): Point | undefined {
  const element = [...(canvas.value?.querySelectorAll<HTMLElement>('[data-port]') ?? [])].find((item) => item.dataset.port === kind && (key === undefined || item.dataset.portKey === key))
  if (!element) return
  const rectangle = element.getBoundingClientRect()
  return { x: rectangle.left + rectangle.width / 2 - bounds.left, y: rectangle.top + rectangle.height / 2 - bounds.top }
}
function opticalPath(start: Point, end: Point) {
  const bend = Math.max(20, (end.x - start.x) * .45)
  const lift = Math.min(9, Math.max(3, (end.x - start.x) * .025))
  return `M ${start.x} ${start.y} C ${start.x + bend} ${start.y - lift}, ${end.x - bend} ${end.y - lift}, ${end.x} ${end.y}`
}
function cablePath(plug: Plug) {
  const radians = plug.angle * Math.PI / 180
  const end = { x: plug.x + Math.sin(radians) * 25, y: plug.y - Math.cos(radians) * 25 }
  const reach = Math.max(36, Math.abs(end.x - plug.start.x) * .44)
  if (plug.link && drag.value?.host !== plug.host) {
    return `M ${plug.start.x} ${plug.start.y} C ${plug.start.x + reach} ${plug.start.y + 24}, ${end.x - reach} ${end.y + 24}, ${end.x} ${end.y}`
  }
  return `M ${plug.start.x} ${plug.start.y} C ${plug.start.x + reach} ${plug.start.y}, ${end.x + Math.sin(radians) * 38} ${end.y - Math.cos(radians) * 38}, ${end.x} ${end.y}`
}
function dropTarget(clientX: number, clientY: number) {
  const target = [...(canvas.value?.querySelectorAll<HTMLElement>('[data-landing-host]') ?? [])].find((element) => {
    const bounds = element.getBoundingClientRect()
    return clientX >= bounds.left - 16 && clientX <= bounds.right && clientY >= bounds.top && clientY <= bounds.bottom
  })?.dataset.landingHost
  return target && target !== drag.value?.host ? target : undefined
}
function measure() {
  measureFrame = 0
  if (!canvas.value || !wall.value) return
  const bounds = canvas.value.getBoundingClientRect()
  size.value = { width: bounds.width, height: bounds.height }
  const wallBounds = wall.value.getBoundingClientRect()
  const wallX = wallBounds.left + wallBounds.width / 2 - bounds.left
  const compact = window.matchMedia('(max-width: 640px)').matches
  const computer = port('computer', undefined, bounds)
  const nextFibers: Fiber[] = []
  if (computer) {
    const end = { x: wallX, y: computer.y }
    nextFibers.push({ key: 'computer-wall', path: opticalPath(computer, end), wall: end })
  }
  for (const front of props.fronts) {
    const end = port('front-in', front.host, bounds)
    if (end) {
      const start = { x: wallX, y: end.y }
      nextFibers.push({ key: front.host, path: opticalPath(start, end), wall: start })
    }
  }
  fibers.value = nextFibers
  const previous = new Map(plugs.value.map((plug) => [plug.host, plug]))
  plugs.value = props.fronts.flatMap((front): Plug[] => {
    const start = port('front-out', front.host, bounds)
    if (!start) return []
    const link = props.links.find((item) => item.front === front.host)
    const landing = link ? port('landing', link.landing, bounds) : undefined
    const rest = compact ? landing ? { x: landing.x - 29, y: landing.y } : { x: start.x + 18, y: start.y } : landing ? { x: landing.x - 29, y: landing.y } : { x: start.x + 54, y: start.y + 88 }
    const existing = previous.get(front.host)
    if (existing) {
      const changed = existing.link?.key !== link?.key || Math.hypot(existing.rest.x - rest.x, existing.rest.y - rest.y) > 1
      Object.assign(existing, { start, rest, link })
      if (changed) wakeMotion()
      return [existing]
    }
    return [{ host: front.host, start, rest, x: rest.x, y: rest.y, velocityX: 0, velocityY: 0, angle: link ? -90 : 0, angularVelocity: 0, link }]
  })
}
function scheduleMeasure() {
  if (!measureFrame) measureFrame = requestAnimationFrame(measure)
}
function observeLayout() {
  observer?.disconnect()
  if (!canvas.value) return
  observer?.observe(canvas.value)
  canvas.value.querySelectorAll<HTMLElement>('[data-topology-card], [data-port="computer"]').forEach((element) => observer?.observe(element))
  scheduleMeasure()
}
function animate(time: number) {
  motionFrame = 0
  const step = Math.min(2, (time - (lastTime || time - 16.67)) / 16.67)
  lastTime = time
  let unsettled = false
  const active = drag.value
  const bounds = canvas.value?.getBoundingClientRect()
  if (active && bounds) {
    const scroll = scroller.value
    if (scroll) {
      const scrollBounds = scroll.getBoundingClientRect()
      const edge = 40
      const delta = active.clientX > scrollBounds.right - edge ? Math.min(12, (active.clientX - scrollBounds.right + edge) * .3)
        : active.clientX < scrollBounds.left + edge ? -Math.min(12, (scrollBounds.left + edge - active.clientX) * .3) : 0
      if (delta) scroll.scrollLeft += delta * step
    }
    active.target = dropTarget(active.clientX, active.clientY)
  }
  for (const plug of plugs.value) {
    const dragging = active?.host === plug.host && bounds
    const target = dragging ? { x: active.clientX - bounds.left - active.offset.x, y: active.clientY - bounds.top - active.offset.y } : plug.rest
    if (reducedMotion.value) {
      Object.assign(plug, { x: target.x, y: target.y, velocityX: 0, velocityY: 0, angle: !dragging && plug.link ? -90 : 0, angularVelocity: 0 })
      continue
    }
    plug.velocityX = (plug.velocityX + (target.x - plug.x) * .24 * step) * Math.pow(.62, step)
    plug.velocityY = (plug.velocityY + (target.y - plug.y) * .24 * step) * Math.pow(.62, step)
    plug.x += plug.velocityX * step
    plug.y += plug.velocityY * step
    const targetAngle = dragging ? Math.max(-28, Math.min(28, -plug.velocityX * 1.8)) : plug.link ? -90 : 0
    plug.angularVelocity = (plug.angularVelocity + (targetAngle - plug.angle) * .16 * step) * Math.pow(.67, step)
    plug.angle += plug.angularVelocity * step
    if (Math.hypot(target.x - plug.x, target.y - plug.y, plug.velocityX, plug.velocityY) > .12 || Math.abs(targetAngle - plug.angle) + Math.abs(plug.angularVelocity) > .12) unsettled = true
    else Object.assign(plug, { x: target.x, y: target.y, velocityX: 0, velocityY: 0, angle: targetAngle, angularVelocity: 0 })
  }
  if (unsettled || active) motionFrame = requestAnimationFrame(animate)
  else lastTime = 0
}
function wakeMotion() {
  if (!motionFrame && visible.value) motionFrame = requestAnimationFrame(animate)
}
function startDrag(event: PointerEvent, plug: Plug) {
  if (event.button !== 0 || !event.isPrimary || drag.value || !canvas.value) return
  event.preventDefault()
  const bounds = canvas.value.getBoundingClientRect()
  captureElement = event.currentTarget as HTMLElement
  captureElement.setPointerCapture(event.pointerId)
  drag.value = { pointerId: event.pointerId, host: plug.host, clientX: event.clientX, clientY: event.clientY, offset: { x: event.clientX - bounds.left - plug.x, y: event.clientY - bounds.top - plug.y }, start: { x: event.clientX, y: event.clientY }, moved: false }
  wakeMotion()
}
function moveDrag(event: PointerEvent) {
  const active = drag.value
  if (!active || active.pointerId !== event.pointerId) return
  active.clientX = event.clientX
  active.clientY = event.clientY
  active.moved ||= Math.hypot(event.clientX - active.start.x, event.clientY - active.start.y) > 8
}
function cancelDrag() {
  const pointerId = drag.value?.pointerId
  drag.value = undefined
  if (pointerId !== undefined && captureElement?.hasPointerCapture(pointerId)) captureElement.releasePointerCapture(pointerId)
  captureElement = undefined
  wakeMotion()
}
function finishDrag(event: PointerEvent) {
  const active = drag.value
  if (!active || active.pointerId !== event.pointerId) return
  const front = props.fronts.find((machine) => machine.host === active.host)
  const target = active.moved ? dropTarget(event.clientX, event.clientY) : undefined
  const landing = props.landings.find((machine) => machine.host === target)
  const link = props.links.find((item) => item.front === active.host)
  const moved = active.moved
  cancelDrag()
  if (front && landing && landing.host !== link?.landing) emit('connect', front, landing)
  else if (link && moved && !landing) emit('disconnect', link)
}
function activatePlug(plug: Plug) {
  const front = props.fronts.find((machine) => machine.host === plug.host)
  if (plug.link) emit('disconnect', plug.link)
  else if (front) emit('connect', front)
}
function updatePreference() {
  reducedMotion.value = preference?.matches ?? true
  wakeMotion()
}
function updateVisibility() {
  visible.value = !document.hidden
  if (!visible.value) {
    cancelDrag()
    cancelAnimationFrame(motionFrame)
    motionFrame = 0
    lastTime = 0
  } else {
    scheduleMeasure()
    wakeMotion()
  }
}
watch(canvas, observeLayout)
watch(() => [props.fronts, props.landings, props.links, props.nodes], async () => {
  await nextTick()
  observeLayout()
}, { deep: true, flush: 'post' })
onMounted(() => {
  observer = new ResizeObserver(scheduleMeasure)
  preference = window.matchMedia('(prefers-reduced-motion: reduce)')
  updatePreference()
  updateVisibility()
  preference.addEventListener('change', updatePreference)
  window.addEventListener('resize', scheduleMeasure)
  window.addEventListener('blur', cancelDrag)
  document.addEventListener('visibilitychange', updateVisibility)
  observeLayout()
})
onBeforeUnmount(() => {
  cancelDrag()
  observer?.disconnect()
  cancelAnimationFrame(measureFrame)
  cancelAnimationFrame(motionFrame)
  preference?.removeEventListener('change', updatePreference)
  window.removeEventListener('resize', scheduleMeasure)
  window.removeEventListener('blur', cancelDrag)
  document.removeEventListener('visibilitychange', updateVisibility)
})
</script>

<template>
  <section class="topology-board" aria-label="机器拓扑">
    <div class="board-toolbar"><span>拓扑画布</span><RouterLink :to="{ name: 'routes' }">线路详情 <span>{{ fmt.num(links.length) }}</span></RouterLink></div>
    <div ref="scroller" class="topology-scroll" tabindex="0" aria-label="完整拓扑画布，可左右滚动" @scroll.passive="scheduleMeasure">
      <div ref="canvas" class="topology-canvas" :class="{ 'is-dragging': drag }" @keydown.esc="cancelDrag">
        <svg class="wire-layer" :width="size.width" :height="size.height" :viewBox="`0 0 ${size.width} ${size.height}`" aria-hidden="true">
          <defs>
            <filter :id="`${prefix}-glow`" x="-30%" y="-50%" width="160%" height="200%"><feGaussianBlur stdDeviation="3" /></filter>
            <linearGradient :id="`${prefix}-metal`" x1="0" y1="0" x2="1" y2="0"><stop stop-color="#a6b6c8" /><stop offset=".45" stop-color="#f9fcff" /><stop offset="1" stop-color="#a8b8cb" /></linearGradient>
            <linearGradient :id="`${prefix}-plug`" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#f1f5fa" /><stop offset=".5" stop-color="#e0e5ec" /><stop offset="1" stop-color="#c6d2df" /></linearGradient>
          </defs>
          <g v-for="fiber in fibers" :key="fiber.key" class="fiber">
            <path :d="fiber.path" class="optical-glow" :filter="`url(#${prefix}-glow)`" />
            <path :d="fiber.path" class="optical-sheath" /><path :d="fiber.path" class="optical-core" />
            <circle v-if="fiber.wall" :cx="fiber.wall.x" :cy="fiber.wall.y" r="4" class="wall-light" />
            <circle v-if="motionEnabled" r="2.3" fill="#f5ffff"><animateMotion :path="fiber.path" dur="3.4s" repeatCount="indefinite" /></circle>
          </g>
          <g v-for="plug in plugs" :key="plug.host" class="cable" :class="[plug.link ? `cable-${plug.link.state}` : '', { 'cable-manual': plug.link?.origin === 'adopted_manual' }]">
            <path :d="cablePath(plug)" class="cable-shadow" /><path :d="cablePath(plug)" class="cable-sheath" /><path :d="cablePath(plug)" class="cable-core" />
            <path v-if="plug.link" :d="cablePath(plug)" class="cable-hit" role="button" tabindex="0" :aria-label="`断开 ${plug.host} 到 ${plug.link.landing}`" @click="emit('disconnect', plug.link)" @keydown.enter.prevent="emit('disconnect', plug.link)" @keydown.space.prevent="emit('disconnect', plug.link)"><title>{{ plug.host }} → {{ plug.link.landing }}</title></path>
          </g>
        </svg>
        <span v-for="plug in plugs.filter((item) => item.link?.origin === 'adopted_manual')" :key="`manual-${plug.host}`" class="manual-link-badge" :style="{ left: `${(plug.start.x + plug.x) / 2}px`, top: `${(plug.start.y + plug.y) / 2}px` }">纳管</span>

        <section class="scene-column computer-column"><header><h2>主机</h2><span>本地设备</span></header><div class="computer-scene"><TopologyComputer /></div></section>
        <section class="scene-column wall-column"><header><h2>GFW</h2></header><div ref="wall" class="firewall" aria-label="GFW 网络边界"><div class="brickwork" /></div></section>
        <section v-for="column in [{ key: 'front' as const, title: '前置鸡', label: '墙外前置', machines: fronts }, { key: 'landing' as const, title: '落地鸡', label: '墙外落地', machines: landings }]" :key="column.key" class="scene-column machine-column" :class="`${column.key}-column`">
          <header><h2>{{ column.title }}</h2><span>{{ column.label }} · {{ fmt.num(column.machines.length) }} 台</span></header>
          <div class="machine-stack">
            <TopologyMachineCard v-for="(machine, index) in column.machines" :key="machine.host" :machine="machine" :nodes="nodes" :kind="column.key" :index="index" :count="column.machines.length" :target="column.key === 'landing' && drag?.target === machine.host" :self="column.key === 'landing' && drag?.host === machine.host" @roles="emit('roles', $event)" @reorder="emit('reorder', column.key, machine.host, $event)" />
            <div v-if="!column.machines.length" class="column-empty"><span>暂无{{ column.title }}</span><RouterLink :to="{ name: 'machines' }">去打标签</RouterLink></div>
          </div>
        </section>
        <div class="plug-corridor" aria-hidden="true" />

        <button v-for="plug in plugs" :key="`plug-${plug.host}`" type="button" class="power-plug" :class="{ 'is-held': drag?.host === plug.host, 'is-connected': plug.link }" :style="{ left: `${plug.x}px`, top: `${plug.y}px`, transform: `translate(-50%, -50%) rotate(${plug.angle}deg)` }" :aria-label="plug.link ? `拔下 ${plug.host} 到 ${plug.link.landing} 的插头` : `连接 ${plug.host} 的插头`" :data-plug-host="plug.host" @pointerdown="startDrag($event, plug)" @pointermove="moveDrag" @pointerup="finishDrag" @pointercancel="cancelDrag" @lostpointercapture="drag && cancelDrag()" @keydown.enter.prevent="activatePlug(plug)" @keydown.space.prevent="activatePlug(plug)">
          <svg viewBox="0 0 48 72" aria-hidden="true">
            <rect x="18" y="6" width="12" height="17" rx="4" :fill="`url(#${prefix}-plug)`" stroke="#b6c6d5" />
            <path d="M19 11H29M19 15H29" stroke="#c2cfdc" />
            <rect x="13" y="49" width="7" height="19" rx="1" :fill="`url(#${prefix}-metal)`" stroke="#b0bfd0" /><rect x="28" y="49" width="7" height="19" rx="1" :fill="`url(#${prefix}-metal)`" stroke="#b0bfd0" />
            <path d="M13 21Q8 21 8 27L10 47Q10 53 16 53H32Q38 53 38 47L40 27Q40 21 35 21Z" :fill="`url(#${prefix}-plug)`" stroke="#f5f8fc" stroke-width="1.5" />
            <path d="M14 30 15 43M34 30 33 43M20 42H28M21 46H27" fill="none" stroke="#b4c6d8" stroke-width="1.4" stroke-linecap="round" />
            <circle cx="24" cy="30" r="1.6" fill="#97b0bf" />
          </svg>
        </button>
      </div>
    </div>
  </section>
</template>

<style scoped>
.topology-board { --topology-base: #e0e5ec; min-width: 0; max-width: 100%; overflow: hidden; border-radius: 28px; background: var(--topology-base); color: #3d526b; box-shadow: 12px 12px 30px #bec7d3, -12px -12px 30px #f7faff; }
.board-toolbar { display: flex; min-height: 76px; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 20px; padding: 16px 30px; font-size: 13px; font-weight: 600; }
.board-toolbar a { display: inline-flex; min-height: 44px; align-items: center; gap: 10px; padding: 0 14px; border-radius: 12px; box-shadow: 4px 4px 10px #c0c9d5, -4px -4px 10px #f7faff; font-size: 12px; font-weight: 500; text-decoration: none; }
.board-toolbar a span { font-variant-numeric: tabular-nums; }
.topology-scroll { width: 100%; overflow-x: auto; overscroll-behavior-x: contain; scrollbar-gutter: stable; }
.topology-canvas { position: relative; display: grid; grid-template-columns: 190px 52px minmax(210px, 1fr) minmax(210px, 1fr); column-gap: 92px; min-width: 1040px; min-height: 660px; padding: 16px 48px 56px; isolation: isolate; }
.scene-column { display: grid; min-width: 0; grid-template-rows: 64px 1fr; }
.scene-column header { position: relative; z-index: 3; text-align: center; }
h2 { margin: 0; font-size: 21px; line-height: 1.5; font-weight: 650; }
.scene-column header span { display: block; margin-top: 5px; font-size: 12px; color: #62728a; }
.computer-scene { display: flex; align-items: center; min-width: 0; }
.wall-column { padding-bottom: 12px; }
.firewall { position: relative; z-index: 1; align-self: stretch; min-height: 440px; margin: 24px 0 12px; border-radius: 8px 5px 5px 8px; background: var(--topology-base); box-shadow: 6px 6px 12px #bdc9d7, -6px -6px 12px #f8fbff, inset 1px 1px 1px #fff; }
.firewall::after { position: absolute; inset: -5px -7px -5px auto; width: 7px; border-radius: 0 5px 5px 0; background: #c3cfde; box-shadow: inset 1px 0 1px #edf3fa; content: ''; }
.brickwork { position: absolute; inset: 6px 0; opacity: .8; background-image: linear-gradient(90deg, transparent 24px, #c0ccda 25px, #f8fbff 26px, transparent 27px), linear-gradient(0deg, #c0ccda 1px, #f8fbff 2px, transparent 3px); background-size: 50px 52px, 100% 26px; border-radius: inherit; }
.brickwork::after { position: absolute; inset: 26px 0 0; background: repeating-linear-gradient(90deg, #c1ccda 0 1px, #f8fbff 1px 2px, transparent 2px 50px); mask-image: repeating-linear-gradient(0deg, #000 0 26px, transparent 26px 52px); content: ''; }
.machine-stack { display: flex; min-width: 0; flex-direction: column; justify-content: center; gap: 80px; padding: 30px 0 48px; }
.plug-corridor { display: none; }
.column-empty { display: flex; min-height: 130px; flex-direction: column; align-items: center; justify-content: center; gap: 12px; border-radius: 20px; box-shadow: inset 4px 4px 10px #c3ccd8, inset -4px -4px 10px #f7faff; font-size: 13px; color: #62728a; }
.column-empty a { display: inline-flex; min-height: 44px; align-items: center; color: #536b87; }
.wire-layer { position: absolute; z-index: 2; inset: 0; overflow: visible; pointer-events: none; }
.wire-layer path { fill: none; stroke-linecap: round; }
.optical-glow { stroke: #9dc8d1; stroke-width: 9px; opacity: .7; }
.optical-sheath { stroke: #b6d2dc; stroke-width: 4px; }
.optical-core { stroke: #f0ffff; stroke-width: 1.5px; }
.wall-light { fill: #f0ffff; stroke: #b3d5df; stroke-width: 1px; filter: drop-shadow(0 0 5px #9dd5e2); }
.cable-shadow { stroke: #b1c0d0; stroke-width: 9px; opacity: .55; transform: translate(2px, 3px); }
.cable-sheath { stroke: #f4f8fc; stroke-width: 7px; }
.cable-core { stroke: #c1d0df; stroke-width: 2.5px; }
.cable-manual .cable-sheath { stroke: #dcece6; }
.cable-manual .cable-core { stroke: #659b87; stroke-dasharray: 7 5; stroke-width: 3px; }
.cable-failed .cable-core { stroke: #bf928e; }
.cable-disabled .cable-core { stroke: #a4afbd; }
.manual-link-badge { position: absolute; z-index: 4; padding: 3px 8px; transform: translate(-50%, -50%); border-radius: 999px; background: #dcece6; color: #426e5e; box-shadow: 2px 2px 5px #c0cbd2, -2px -2px 5px #f8fbff; font-size: 10px; line-height: 1.2; pointer-events: none; }
.cable-hit { stroke: transparent; stroke-width: 24px; cursor: pointer; pointer-events: stroke; }
.cable-hit:focus-visible { stroke: #8aacae66; outline: none; }
.power-plug { position: absolute; z-index: 5; display: block; width: 52px; height: 76px; padding: 2px; border: 0; background: transparent; cursor: grab; touch-action: none; user-select: none; -webkit-user-select: none; -webkit-touch-callout: none; filter: drop-shadow(3px 4px 4px #b4c1d0) drop-shadow(-2px -2px 3px #f8fbff); }
.power-plug svg { display: block; width: 48px; height: 72px; pointer-events: none; }
.power-plug.is-held { z-index: 8; cursor: grabbing; }
.power-plug:focus-visible { outline: 2px solid #778dab; outline-offset: 4px; border-radius: 12px; }
.is-dragging { touch-action: none; }
.is-dragging .cable-hit { pointer-events: none; }
.is-dragging, .is-dragging :deep(*) { cursor: grabbing; user-select: none; }
.topology-scroll:focus-visible, .board-toolbar a:focus-visible { outline: 2px solid #778dab; outline-offset: -4px; }
@media (max-width: 640px) {
  .topology-board { border-radius: 22px; box-shadow: 7px 7px 18px #bec7d3, -7px -7px 18px #f7faff; }
  .board-toolbar { min-height: 72px; padding: 12px 18px; }
  .topology-scroll { overflow-x: hidden; scrollbar-gutter: auto; }
  .topology-canvas { box-sizing: border-box; grid-template-columns: minmax(58px, 19fr) minmax(20px, 7fr) minmax(96px, 34fr) minmax(20px, 7fr) minmax(96px, 34fr); column-gap: 1px; width: 100%; min-width: 0; min-height: 440px; padding: 10px 4px 32px; }
  .scene-column { grid-template-rows: minmax(58px, auto) 1fr; }
  h2 { font-size: 13px; line-height: 1.35; }
  .scene-column header span { margin-top: 3px; font-size: 10px; line-height: 1.3; }
  .computer-column header span { overflow-wrap: normal; }
  .machine-column header span { overflow-wrap: normal; }
  .landing-column { grid-column: 5; }
  .plug-corridor { display: block; grid-column: 4; grid-row: 1; }
  .machine-stack { gap: 20px; padding: 16px 0 28px; }
  .firewall { min-height: 280px; margin: 16px 0 12px; }
  .power-plug { width: 44px; height: 44px; padding: 0; }
  .power-plug svg { width: 28px; height: 42px; }
  .manual-link-badge { padding: 2px 5px; font-size: 9px; }
}
@media (prefers-reduced-motion: reduce) {
  .fiber animateMotion { display: none; }
}
</style>
