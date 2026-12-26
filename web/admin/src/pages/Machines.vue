<script setup lang="ts">
import { computed, ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { api, errorText, fmt, type List, type Machine, type PortRange } from '@linknest/api'
import { Badge, Button, Card, Empty, Field, LoadState } from '@linknest/ui'
import ChangeDialog from '../components/ChangeDialog.vue'
import CliHint from '../components/CliHint.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import type { ChangeRequest } from '../lib/change'
import { forwardModes, hopStates, machineStates } from '../lib/labels'

const q = useQuery({ queryKey: ['machines'], queryFn: () => api.get<List<Machine>>('/api/v1/machines'), refetchInterval: 15_000 })
const machines = computed(() => q.data.value?.items ?? [])
const summary = computed(() => {
  let enrolled = 0
  let connected = 0
  let forwards = 0
  let failedForwards = 0
  let todayBytes = 0
  let monthBytes = 0
  for (const m of machines.value) {
    if (m.status === 'enrolled') {
      enrolled += 1
      if (m.connected) connected += 1
    }
    if (m.network) {
      forwards += m.network.forwards
      failedForwards += m.network.failed_forwards
      todayBytes += m.network.today_up + m.network.today_down
      monthBytes += m.network.month_up + m.network.month_down
    }
  }
  return { total: machines.value.length, enrolled, connected, forwards, failedForwards, todayBytes, monthBytes }
})

const rangeText = (rs: PortRange[]) => rs.map((r) => (r.public_from ? `${r.local}:${r.public_from}` : r.local)).join(', ')
function parseRanges(s: string): PortRange[] {
  return s
    .split(/[,，\s]+/)
    .filter(Boolean)
    .map((x) => {
      const [local, pub] = x.split(':')
      if (!/^\d+(-\d+)?$/.test(local) || (pub !== undefined && !/^\d+$/.test(pub))) throw new Error(`端口段「${x}」格式应为 40000-49999 或 20000-20099:30000`)
      return pub ? { local, public_from: Number(pub) } : { local }
    })
}

// 设置网络属性：对外地址、端口段（NAT 映射）、转发模式。改已在使用的入口机器会改变订阅，转审批。
const open = ref(false)
const host = ref('')
const form = ref({ address: '', ranges: '', reserved: '', nat: false, mode: 'auto' })
function request(): ChangeRequest {
  return {
    method: 'patch',
    path: '/api/v1/machines/{id}/network',
    params: { id: host.value },
    body: {
      public_address: form.value.address.trim(),
      port_ranges: parseRanges(form.value.ranges),
      reserved_ports: parseRanges(form.value.reserved),
      nat: form.value.nat,
      forward_mode: form.value.mode,
    },
  }
}
function openSet(m: Machine) {
  const n = m.network
  host.value = m.host
  form.value = { address: n?.public_address ?? '', ranges: rangeText(n?.port_ranges ?? []), reserved: rangeText(n?.reserved_ports ?? []), nat: n?.nat ?? false, mode: n?.forward_mode ?? 'auto' }
  open.value = true
}
</script>

<template>
  <div class="flex min-w-0 flex-col gap-8">
    <PageHeader title="机器" lead="一台机器跑一个 linknest-node，承载机器上全部 linknest-node 节点和中转转发。往已接入的机器上加节点或入口，推送后几秒内生效。" />

    <CliHint title="接入一台新机器" command="linknest machine install-cmd tokyo-01">
      取得安装命令（含一小时内有效的一次性注册码），再用 tolato exec 在机器上原样执行：
    </CliHint>

    <LoadState :loading="q.isPending.value" :error="q.error.value" :message="q.error.value ? errorText(q.error.value) : undefined" @retry="q.refetch()">
      <div class="flex min-w-0 flex-col gap-8">
        <div v-if="machines.length > 0" class="grid grid-cols-1 gap-8 sm:grid-cols-2 lg:grid-cols-4">
          <Card class="flex flex-col gap-2 p-6 sm:p-8">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">机器总数</span>
            <span class="text-2xl font-semibold whitespace-nowrap tabular text-ink">{{ fmt.num(summary.total) }}</span>
            <span class="text-xs whitespace-nowrap tabular text-muted">已接入 {{ fmt.num(summary.enrolled) }} 台</span>
          </Card>

          <Card class="flex flex-col gap-2 p-6 sm:p-8">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium tracking-[0.08em] text-muted">推送通道已连接</span>
              <span
                class="neu-dot shrink-0"
                :class="summary.enrolled === 0 ? '' : summary.connected === summary.enrolled ? 'neu-dot-ok' : 'neu-dot-bad'"
                aria-hidden="true"
              />
            </div>
            <span class="text-2xl font-semibold whitespace-nowrap tabular text-ink">
              {{ fmt.num(summary.connected) }} / {{ fmt.num(summary.enrolled) }}
            </span>
            <span class="text-xs text-muted">
              {{ summary.enrolled > summary.connected ? `${fmt.num(summary.enrolled - summary.connected)} 台轮询中` : '全部实时推送中' }}
            </span>
          </Card>

          <Card class="flex flex-col gap-2 p-6 sm:p-8">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium tracking-[0.08em] text-muted">活跃转发</span>
              <span
                class="neu-dot shrink-0"
                :class="summary.failedForwards > 0 ? 'neu-dot-bad' : summary.forwards > 0 ? 'neu-dot-ok' : ''"
                aria-hidden="true"
              />
            </div>
            <span class="text-2xl font-semibold whitespace-nowrap tabular text-ink">{{ fmt.num(summary.forwards) }}</span>
            <span class="text-xs whitespace-nowrap tabular" :class="summary.failedForwards > 0 ? 'font-medium text-bad' : 'text-muted'">
              {{ summary.failedForwards > 0 ? `失败 ${fmt.num(summary.failedForwards)} 条` : '无失败转发' }}
            </span>
          </Card>

          <Card class="flex flex-col gap-2 p-6 sm:p-8">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">中转流量</span>
            <span class="text-2xl font-semibold whitespace-nowrap tabular text-ink">{{ fmt.bytes(summary.todayBytes) }}</span>
            <div class="flex flex-wrap gap-x-2 gap-y-1 text-xs tabular text-muted">
              <span>今日</span>
              <span class="whitespace-nowrap">本月 {{ fmt.bytes(summary.monthBytes) }}</span>
            </div>
          </Card>
        </div>

        <div class="hidden md:block">
          <Table :min-width="1100" label="机器列表">
            <thead>
              <tr>
                <th>机器</th>
                <th>接入状态</th>
                <th>推送通道</th>
                <th>节点</th>
                <th>网络</th>
                <th>转发</th>
                <th>版本</th>
                <th class="!text-right">最近联系</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="m in machines" :key="m.host">
                <td class="align-top">
                  <span class="font-semibold text-ink">{{ m.host }}</span>
                  <p v-if="m.hostname && m.hostname !== m.host" class="mt-1 text-xs text-muted">主机名 {{ m.hostname }}</p>
                </td>
                <td class="align-top">
                  <Badge :tone="machineStates[m.status]?.tone">{{ machineStates[m.status]?.label ?? m.status }}</Badge>
                </td>
                <td class="align-top whitespace-nowrap">
                  <div v-if="m.status === 'enrolled'" class="inline-flex items-center gap-2">
                    <span class="neu-dot shrink-0" :class="m.connected ? 'neu-dot-ok' : ''" aria-hidden="true" />
                    <span :class="m.connected ? 'text-ink' : 'text-muted'">{{ m.connected ? '已连接' : '未连接，轮询中' }}</span>
                  </div>
                  <span v-else class="text-muted">—</span>
                </td>
                <td class="align-top">
                  <div v-if="m.nodes.length > 0" class="flex flex-wrap items-center gap-y-1">
                    <template v-for="(n, i) in m.nodes" :key="n.id">
                      <span v-if="i" class="text-muted">、</span>
                      <RouterLink :to="{ name: 'node', params: { id: n.code } }" class="font-medium text-blurple hover:text-accent-strong">
                        {{ n.name }}
                      </RouterLink>
                    </template>
                  </div>
                  <span v-else class="text-muted">—</span>
                </td>
                <td class="align-top text-xs">
                  <template v-if="m.network">
                    <p class="font-mono text-sm whitespace-nowrap text-ink">{{ m.network.address }}</p>
                    <p class="mt-1 flex flex-wrap items-center gap-2 text-muted">
                      <Badge v-if="m.network.nat" tone="warn">NAT</Badge>
                      <span class="tabular">端口段 {{ rangeText(m.network.effective_port_ranges) || '未配置' }}</span>
                    </p>
                    <div class="mt-2">
                      <Button size="sm" @click="openSet(m)">设置</Button>
                    </div>
                  </template>
                  <span v-else class="text-muted">—</span>
                </td>
                <td class="align-top text-xs">
                  <template v-if="m.network && m.network.forwards > 0">
                    <p class="whitespace-nowrap tabular text-ink">
                      {{ m.network.forwards }} 条<span v-if="m.network.failed_forwards" class="font-medium text-bad">，失败 {{ m.network.failed_forwards }}</span>
                    </p>
                    <p class="mt-1 whitespace-nowrap tabular text-muted">端口 {{ m.network.ports_used }} / {{ m.network.ports_total }}</p>
                    <p class="mt-1 whitespace-nowrap tabular text-muted">今日 {{ fmt.bytes(m.network.today_up + m.network.today_down) }} · 本月 {{ fmt.bytes(m.network.month_up + m.network.month_down) }}</p>
                    <p v-if="m.network.runtime" class="mt-1 text-muted">实际模式 {{ m.network.runtime.mode }}</p>
                    <p v-if="m.network.runtime?.error" class="mt-1 max-w-[240px] break-words text-bad">{{ m.network.runtime.error }}</p>
                    <div v-if="m.network.state !== 'online'" class="mt-2">
                      <Badge :tone="hopStates[m.network.state].tone">{{ hopStates[m.network.state].label }}</Badge>
                    </div>
                  </template>
                  <span v-else class="text-muted">—</span>
                </td>
                <td class="align-top text-xs">
                  <template v-if="m.agent_version">
                    <p class="whitespace-nowrap text-ink">linknest-node {{ m.agent_version }}</p>
                    <p class="mt-1 text-muted">{{ m.kernel }}</p>
                  </template>
                  <template v-else><span class="text-muted">—</span></template>
                </td>
                <td class="align-top text-right whitespace-nowrap text-muted">{{ fmt.ago(m.last_seen_at) }}</td>
              </tr>
              <tr v-if="machines.length === 0">
                <td colspan="8">
                  <Empty title="还没有机器接入 linknest-node">现有节点用 V2bX / XrayR 也能正常工作；需要精确计费、即时下发或托管中转时再接入。</Empty>
                </td>
              </tr>
            </tbody>
          </Table>
        </div>

        <div class="flex flex-col gap-8 md:hidden">
          <Card v-if="machines.length === 0" class="p-6">
            <Empty title="还没有机器接入 linknest-node">现有节点用 V2bX / XrayR 也能正常工作；需要精确计费、即时下发或托管中转时再接入。</Empty>
          </Card>

          <Card v-for="m in machines" :key="m.host" class="flex flex-col gap-4 p-6">
            <div class="flex items-start justify-between gap-4">
              <div class="min-w-0">
                <h2 class="text-base font-semibold break-all text-ink">{{ m.host }}</h2>
                <p v-if="m.hostname && m.hostname !== m.host" class="mt-1 text-xs break-all text-muted">主机名 {{ m.hostname }}</p>
              </div>
              <Badge :tone="machineStates[m.status]?.tone" class="shrink-0">{{ machineStates[m.status]?.label ?? m.status }}</Badge>
            </div>

            <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-2 text-xs">
              <div class="flex items-center gap-2">
                <span class="text-muted">推送通道</span>
                <template v-if="m.status === 'enrolled'">
                  <span class="neu-dot shrink-0" :class="m.connected ? 'neu-dot-ok' : ''" aria-hidden="true" />
                  <span class="text-ink">{{ m.connected ? '已连接' : '未连接，轮询中' }}</span>
                </template>
                <span v-else class="text-muted">—</span>
              </div>
              <span class="whitespace-nowrap text-muted">最近联系 {{ fmt.ago(m.last_seen_at) }}</span>
            </div>

            <div class="flex flex-col gap-2">
              <span class="text-xs font-medium tracking-[0.08em] text-muted">节点</span>
              <div v-if="m.nodes.length > 0" class="flex flex-wrap items-center gap-4 text-sm">
                <RouterLink
                  v-for="n in m.nodes"
                  :key="n.id"
                  :to="{ name: 'node', params: { id: n.code } }"
                  class="neu-pill-link inline-flex min-h-11 items-center px-4 text-sm font-medium text-blurple hover:text-accent-strong"
                >
                  {{ n.name }}
                </RouterLink>
              </div>
              <span v-else class="text-sm text-muted">—</span>
            </div>

            <div v-if="m.network" class="neu-recessed flex flex-col gap-4 p-4">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="text-xs font-medium tracking-[0.08em] text-muted">网络</span>
                <Button size="sm" class="min-h-11" @click="openSet(m)">设置</Button>
              </div>
              <p class="font-mono text-sm break-all text-ink">{{ m.network.address }}</p>
              <div class="flex flex-wrap items-center gap-2 text-xs text-muted">
                <Badge v-if="m.network.nat" tone="warn">NAT</Badge>
                <span class="break-all tabular">端口段 {{ rangeText(m.network.effective_port_ranges) || '未配置' }}</span>
              </div>
            </div>

            <div v-if="m.network && m.network.forwards > 0" class="neu-recessed flex flex-col gap-2 p-4 text-xs">
              <div class="flex items-center justify-between gap-2">
                <span class="font-medium tracking-[0.08em] text-muted">转发</span>
                <Badge v-if="m.network.state !== 'online'" :tone="hopStates[m.network.state].tone">{{ hopStates[m.network.state].label }}</Badge>
              </div>
              <p class="text-sm font-medium whitespace-nowrap tabular text-ink">
                {{ m.network.forwards }} 条<span v-if="m.network.failed_forwards" class="text-bad">，失败 {{ m.network.failed_forwards }}</span>
              </p>
              <div class="flex flex-wrap gap-x-6 gap-y-2 tabular text-muted">
                <span class="whitespace-nowrap">端口 {{ m.network.ports_used }} / {{ m.network.ports_total }}</span>
                <span class="whitespace-nowrap">今日 {{ fmt.bytes(m.network.today_up + m.network.today_down) }}</span>
                <span class="whitespace-nowrap">本月 {{ fmt.bytes(m.network.month_up + m.network.month_down) }}</span>
              </div>
              <p v-if="m.network.runtime" class="text-muted">实际模式 {{ m.network.runtime.mode }}</p>
              <p v-if="m.network.runtime?.error" class="break-words text-bad">{{ m.network.runtime.error }}</p>
            </div>

            <div v-if="m.agent_version" class="flex flex-wrap items-center justify-between gap-2 text-xs text-muted">
              <span class="font-mono text-ink">linknest-node {{ m.agent_version }}</span>
              <span>{{ m.kernel }}</span>
            </div>
          </Card>
        </div>
      </div>
    </LoadState>
  </div>

  <ChangeDialog
    v-model:open="open"
    :title="`设置 ${host} 的网络属性`"
    description="NAT 机器只有内网地址：填商家给的域名或外网 IP，并写明端口映射。修改已在使用的入口机器的对外地址或端口映射会改变订阅，需要审批。"
    :request="request"
  >
    <Field v-model="form.address" label="对外地址" hint="别的机器和客户端连它用的地址；留空用 tolato 上报的 IP。域名由服务端解析后下发" />
    <Field v-model="form.ranges" label="可分配端口段" hint="逗号分隔；NAT 映射写成 本机段:外网起点，例如 20000-20099:30000。留空为默认段 40000-49999" />
    <Field v-model="form.reserved" label="现有规则占用的端口段" hint="机器上手写 DNAT、socat 占用的端口，分配时避开，例如 60000-62000" />
    <label class="neu-toggle-row flex min-h-11 cursor-pointer items-center justify-between gap-4 py-1">
      <span class="text-sm text-ink">NAT 机器（只在上面的端口段内分配）</span>
      <span class="neu-toggle shrink-0">
        <input v-model="form.nat" type="checkbox" class="neu-toggle-input" />
        <span class="neu-toggle-track" aria-hidden="true">
          <span class="neu-toggle-knob" />
        </span>
      </span>
    </label>
    <label class="flex flex-col gap-2">
      <span class="text-sm font-medium text-ink">转发模式</span>
      <select v-model="form.mode" class="field-input neu-select">
        <option v-for="(label, k) in forwardModes" :key="k" :value="k">{{ label }}</option>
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

.neu-dot {
  width: 10px;
  height: 10px;
  border-radius: var(--radius-pill, 999px);
  background: var(--color-surface, #e0e5ec);
  box-shadow: var(--shadow-pressed, inset 4px 4px 8px #b8bcc2, inset -4px -4px 8px #ffffff);
  transition: background-color 200ms ease-out, box-shadow 200ms ease-out;
}

.neu-dot-ok {
  background: var(--color-mint, #4ecdc4);
  box-shadow: 2px 2px 5px #b8bcc2, -2px -2px 5px #ffffff;
}

.neu-dot-bad {
  background: var(--color-coral, #ff6b6b);
  box-shadow: 2px 2px 5px #b8bcc2, -2px -2px 5px #ffffff;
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
  .neu-dot,
  .neu-pill-link,
  .neu-select,
  .neu-toggle-track,
  .neu-toggle-knob {
    transition: none;
  }
}
</style>
