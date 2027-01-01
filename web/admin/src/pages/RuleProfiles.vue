<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { usePageQuery } from '@linknest/ui'
import { api, errorText, fmt, type List, type RulePreset, type RuleProfile } from '@linknest/api'
import { Alert, Badge, Button, Card, Empty, Field, LoadState, Section } from '@linknest/ui'
import { ChevronDown } from 'lucide-vue-next'
import ChangeDialog from '../components/ChangeDialog.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import type { ChangeRequest } from '../lib/change'

const route = useRoute()
const router = useRouter()
const list = usePageQuery({ queryKey: ['rule-profiles'], queryFn: () => api.get<List<RuleProfile>>('/api/v1/rule-profiles') })
const profiles = computed(() => list.data.value?.items ?? [])
const presets = usePageQuery({ queryKey: ['rule-profiles', 'presets'], queryFn: () => api.get<List<RulePreset>>('/api/v1/rule-profiles/presets') })
const selectedCode = computed(() => (typeof route.query.profile === 'string' ? route.query.profile : profiles.value[0]?.code))
const detail = usePageQuery({
  queryKey: ['rule-profile', selectedCode],
  queryFn: () => api.get<RuleProfile>('/api/v1/rule-profiles/{id}', { params: { id: selectedCode.value! } }),
  enabled: computed(() => !!selectedCode.value),
})
const imported = computed(() => new Set(profiles.value.map((p) => p.source_url)))

function selectProfile(code: string) {
  router.replace({ query: { profile: code } })
}

function source(p: RuleProfile) {
  if (!p.source_url) return '粘贴的内容'
  try {
    const u = new URL(p.source_url)
    return u.pathname.split('/').pop() || u.host
  } catch {
    return p.source_url
  }
}

// 新建：从 ACL4SSR 预设导入、填 ini 地址或直接粘贴内容
type Mode = 'preset' | 'url' | 'content'
const form = ref({ mode: 'preset' as Mode, preset: '', code: '', name: '', description: '', url: '', content: '', selectable: true })
const creating = ref(false)
const formOpen = ref(false)
function openCreate(preset?: RulePreset) {
  creating.value = true
  form.value = { mode: 'preset', preset: preset?.code ?? presets.data.value?.items[0]?.code ?? '', code: '', name: '', description: '', url: '', content: '', selectable: true }
  formOpen.value = true
}
function openEdit(p: RuleProfile) {
  creating.value = false
  form.value = { mode: p.source_url ? 'url' : 'content', preset: '', code: p.code, name: p.name, description: p.description, url: p.source_url,
    content: p.source_url ? '' : (p.content ?? ''), selectable: p.user_selectable }
  formOpen.value = true
}
function formRequest(): ChangeRequest {
  const f = form.value
  const body: Record<string, unknown> = { user_selectable: f.selectable }
  if (f.name.trim()) body.name = f.name.trim()
  if (creating.value || f.description !== detail.data.value?.description) body.description = f.description.trim()
  if (f.mode === 'preset') {
    if (!f.preset) throw new Error('选择一个 ACL4SSR 模板')
    body.preset = f.preset
  } else if (f.mode === 'url') {
    if (!f.url.trim()) throw new Error('填写 ini 模板地址')
    if (creating.value || f.url.trim() !== detail.data.value?.source_url) body.source_url = f.url.trim()
  } else {
    if (!f.content.trim()) throw new Error('粘贴 ini 模板内容')
    if (creating.value || f.content !== detail.data.value?.content || detail.data.value?.source_url) body.content = f.content
  }
  if (creating.value) {
    if (f.code.trim()) body.code = f.code.trim()
    return { method: 'post', path: '/api/v1/rule-profiles', body }
  }
  return { method: 'patch', path: '/api/v1/rule-profiles/{id}', params: { id: f.code }, body }
}
const presetPicked = computed(() => presets.data.value?.items.find((p) => p.code === form.value.preset))

const op = ref<{ title: string; request: () => ChangeRequest }>()
const opOpen = ref(false)
function run(title: string, request: () => ChangeRequest) {
  op.value = { title, request }
  opOpen.value = true
}
</script>

<template>
  <div class="flex flex-col gap-8">
    <PageHeader title="分流规则" lead="决定订阅里有哪些策略组、哪些网站走哪个组。在套餐里设为默认规则，用户还可以在用户侧从允许自选的规则里换一个。">
      <Button variant="primary" class="min-h-[44px]" @click="openCreate()">新建规则</Button>
    </PageHeader>

    <LoadState :loading="list.isPending.value" :error="list.error.value" :message="list.error.value ? errorText(list.error.value) : undefined" @retry="list.refetch()">
      <div class="grid grid-cols-1 items-start gap-8 xl:grid-cols-12">
        <div class="min-w-0" :class="detail.data.value ? 'xl:col-span-7' : 'xl:col-span-12'">
          <div class="hidden md:block">
            <Table :min-width="560" label="分流规则列表">
              <thead>
                <tr>
                  <th>规则</th>
                  <th>来源</th>
                  <th>策略组</th>
                  <th>最近拉取</th>
                  <th class="!text-right">套餐</th>
                  <th class="!text-right">自选用户</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="p in profiles"
                  :key="p.id"
                  class="neu-row cursor-pointer"
                  @click="selectProfile(p.code)"
                >
                  <td>
                    <div class="flex items-start gap-4">
                      <span
                        class="mt-2 size-2.5 shrink-0 rounded-full"
                        :class="p.code === selectedCode ? 'bg-blurple' : 'neu-dot bg-surface'"
                        aria-hidden="true"
                      />
                      <div class="min-w-0">
                        <button
                          type="button"
                          class="neu-row-btn cursor-pointer text-left text-sm"
                          :class="p.code === selectedCode ? 'font-semibold text-blurple' : 'font-medium text-ink hover:text-blurple'"
                          :aria-pressed="p.code === selectedCode"
                          @click.stop="selectProfile(p.code)"
                        >
                          {{ p.name }}
                        </button>
                        <p class="font-mono text-xs text-muted">{{ p.code }}</p>
                      </div>
                    </div>
                  </td>
                  <td class="text-xs text-ink">{{ source(p) }}</td>
                  <td class="tabular whitespace-nowrap text-ink">{{ p.groups.length }} 个</td>
                  <td class="text-xs whitespace-nowrap">
                    <span v-if="p.fetch_error" class="font-medium text-coral">拉取失败</span>
                    <span v-else-if="p.source_url" class="tabular text-ink">{{ p.fetched_at ? fmt.dateTime(p.fetched_at) : '—' }}</span>
                    <span v-else class="text-muted">不需要</span>
                  </td>
                  <td class="tabular text-right whitespace-nowrap text-ink">{{ p.plan_count }}</td>
                  <td class="tabular text-right whitespace-nowrap text-ink">{{ fmt.num(p.user_count) }}</td>
                </tr>
                <tr v-if="profiles.length === 0">
                  <td colspan="6">
                    <Empty title="还没有分流规则">没有设置时订阅用内置的简单规则（国内直连，其余走代理）。从下面导入一个 ACL4SSR 模板开始。</Empty>
                  </td>
                </tr>
              </tbody>
            </Table>
          </div>

          <div class="flex flex-col gap-8 md:hidden">
            <Card v-if="profiles.length === 0" class="neu-card rounded-[24px] bg-surface p-6">
              <Empty title="还没有分流规则">没有设置时订阅用内置的简单规则（国内直连，其余走代理）。从下面导入一个 ACL4SSR 模板开始。</Empty>
            </Card>

            <button
              v-for="p in profiles"
              :key="p.id"
              type="button"
              class="neu-pick-card flex w-full cursor-pointer flex-col gap-4 rounded-[24px] bg-surface p-6 text-left"
              :class="{ 'is-selected': p.code === selectedCode }"
              :aria-pressed="p.code === selectedCode"
              @click="selectProfile(p.code)"
            >
              <div class="flex items-start justify-between gap-4">
                <div class="flex min-w-0 items-start gap-4">
                  <span
                    class="mt-2 size-2.5 shrink-0 rounded-full"
                    :class="p.code === selectedCode ? 'bg-blurple' : 'neu-dot bg-surface'"
                    aria-hidden="true"
                  />
                  <div class="min-w-0">
                    <p class="text-base font-semibold break-words" :class="p.code === selectedCode ? 'text-blurple' : 'text-ink'">{{ p.name }}</p>
                    <p class="font-mono text-xs break-all text-muted">{{ p.code }}</p>
                  </div>
                </div>
                <span v-if="p.fetch_error" class="shrink-0 text-xs font-medium text-coral">拉取失败</span>
              </div>

              <div class="neu-well flex flex-wrap gap-x-6 gap-y-4 rounded-[16px] bg-surface p-4 text-xs">
                <div class="flex flex-col gap-2">
                  <span class="text-muted">策略组</span>
                  <span class="tabular font-semibold whitespace-nowrap text-ink">{{ p.groups.length }} 个</span>
                </div>
                <div class="flex flex-col gap-2">
                  <span class="text-muted">套餐</span>
                  <span class="tabular font-semibold whitespace-nowrap text-ink">{{ p.plan_count }}</span>
                </div>
                <div class="flex flex-col gap-2">
                  <span class="text-muted">自选用户</span>
                  <span class="tabular font-semibold whitespace-nowrap text-ink">{{ fmt.num(p.user_count) }}</span>
                </div>
              </div>

              <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-muted">
                <span class="min-w-0 break-all">来源：{{ source(p) }}</span>
                <span v-if="!p.fetch_error && p.source_url" class="tabular whitespace-nowrap">
                  {{ p.fetched_at ? fmt.dateTime(p.fetched_at) : '—' }}
                </span>
                <span v-else-if="!p.fetch_error" class="whitespace-nowrap">不需要拉取</span>
              </div>
            </button>
          </div>
        </div>

        <Card
          v-if="detail.data.value"
          as="section"
          aria-labelledby="rp-h"
          class="neu-card flex min-w-0 flex-col gap-6 rounded-[24px] bg-surface p-6 sm:p-8 xl:col-span-5 xl:col-start-8 xl:row-span-2 xl:row-start-1"
        >
          <div class="flex items-start justify-between gap-4">
            <div class="flex min-w-0 flex-col gap-2">
              <h2 id="rp-h" class="text-xl font-semibold break-words text-ink">{{ detail.data.value.name }}</h2>
              <p class="tabular text-xs text-muted">版本 v{{ detail.data.value.version }}，{{ fmt.monthDay(detail.data.value.updated_at) }}修改</p>
            </div>
            <Badge v-if="detail.isFetching.value" tone="neutral" class="shrink-0">更新中</Badge>
          </div>

          <div class="flex flex-wrap gap-4">
            <Button size="sm" class="min-h-[44px]" @click="openEdit(detail.data.value)">修改</Button>
            <Button
              v-if="detail.data.value.source_url"
              size="sm"
              class="min-h-[44px]"
              @click="run('立即拉取', () => ({ method: 'post', path: '/api/v1/rule-profiles/{id}:refresh', params: { id: detail.data.value!.code } }))"
            >
              立即拉取
            </Button>
            <Button
              size="sm"
              variant="danger"
              class="min-h-[44px]"
              @click="run('删除分流规则', () => ({ method: 'delete', path: '/api/v1/rule-profiles/{id}', params: { id: detail.data.value!.code } }))"
            >
              删除
            </Button>
          </div>

          <Alert v-if="detail.data.value.fetch_error" tone="warn">上次拉取失败：{{ detail.data.value.fetch_error }}。订阅继续使用之前拉到的内容。</Alert>
          <Alert v-if="detail.data.value.parse_error" tone="bad">模板解析失败：{{ detail.data.value.parse_error }}。使用它的用户暂时拿到内置规则。</Alert>

          <p v-if="detail.data.value.description" class="text-sm leading-relaxed text-muted">{{ detail.data.value.description }}</p>

          <dl class="neu-well flex flex-col gap-4 rounded-[16px] bg-surface p-4 text-sm sm:p-6">
            <div class="flex flex-col gap-2 sm:grid sm:grid-cols-[80px_1fr] sm:items-baseline sm:gap-4">
              <dt class="text-xs font-medium text-muted">来源</dt>
              <dd class="min-w-0 break-all text-ink">
                <a v-if="detail.data.value.source_url" :href="detail.data.value.source_url" target="_blank" rel="noopener">{{ detail.data.value.source_url }}</a>
                <span v-else>直接粘贴的内容</span>
              </dd>
            </div>
            <div v-if="detail.data.value.source_url" class="flex flex-col gap-2 sm:grid sm:grid-cols-[80px_1fr] sm:items-baseline sm:gap-4">
              <dt class="text-xs font-medium text-muted">最近拉取</dt>
              <dd class="tabular min-w-0 text-ink">{{ detail.data.value.fetched_at ? fmt.dateTime(detail.data.value.fetched_at) : '—' }}，每 6 小时自动更新</dd>
            </div>
            <div class="flex flex-col gap-2 sm:grid sm:grid-cols-[80px_1fr] sm:items-baseline sm:gap-4">
              <dt class="text-xs font-medium text-muted">用户自选</dt>
              <dd class="text-ink">{{ detail.data.value.user_selectable ? '允许' : '不允许' }}</dd>
            </div>
            <div class="flex flex-col gap-2 sm:grid sm:grid-cols-[80px_1fr] sm:items-baseline sm:gap-4">
              <dt class="text-xs font-medium text-muted">使用的用户</dt>
              <dd class="tabular whitespace-nowrap text-ink">{{ fmt.num(detail.data.value.user_count) }} 名</dd>
            </div>
            <div class="flex flex-col gap-2 sm:grid sm:grid-cols-[80px_1fr] sm:items-baseline sm:gap-4">
              <dt class="text-xs font-medium text-muted">规则</dt>
              <dd class="tabular text-ink">{{ detail.data.value.rule_count }} 条，引用 {{ detail.data.value.list_count }} 个规则文件</dd>
            </div>
          </dl>

          <Section title="策略组" :meta="`${detail.data.value.groups.length} 个`">
            <ul class="flex flex-wrap gap-4">
              <li
                v-for="g in detail.data.value.groups"
                :key="g"
                class="neu-pill rounded-full bg-surface px-4 py-2 text-xs font-medium text-ink"
              >
                {{ g }}
              </li>
            </ul>
          </Section>

          <Section v-if="detail.data.value.warnings?.length" title="解析时跳过的内容">
            <ul class="neu-well flex flex-col gap-2 rounded-[16px] bg-surface p-4 text-xs leading-relaxed text-muted">
              <li v-for="w in detail.data.value.warnings" :key="w" class="break-words">{{ w }}</li>
            </ul>
          </Section>

          <Section v-if="detail.data.value.lists?.length" title="规则文件" meta="客户端第一次请求时下载">
            <ul class="neu-well flex flex-col gap-4 rounded-[16px] bg-surface p-4 text-xs">
              <li
                v-for="l in detail.data.value.lists"
                :key="l.url"
                class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between sm:gap-4"
              >
                <a :href="l.url" target="_blank" rel="noopener" class="min-w-0 break-all sm:truncate">{{ l.name }}</a>
                <span v-if="l.fetch_error" class="shrink-0 font-medium text-coral" :title="l.fetch_error">拉取失败</span>
                <span v-else-if="l.fetched_at" class="tabular shrink-0 whitespace-nowrap text-muted">{{ fmt.dateTime(l.fetched_at) }}</span>
                <span v-else class="shrink-0 whitespace-nowrap text-muted">还没下载</span>
              </li>
            </ul>
          </Section>
        </Card>

        <div class="min-w-0" :class="detail.data.value ? 'xl:col-span-7 xl:col-start-1' : 'xl:col-span-12'">
          <Section title="ACL4SSR 模板" meta="规则文件由 LinkNest 缓存后从订阅域名下发，用户不需要直连 GitHub">
            <ul class="grid grid-cols-1 gap-8 md:grid-cols-2">
              <li
                v-for="p in presets.data.value?.items ?? []"
                :key="p.code"
                class="neu-card flex flex-col justify-between gap-4 rounded-[24px] bg-surface p-6"
              >
                <div class="flex flex-col gap-2">
                  <div class="flex items-start justify-between gap-4">
                    <span class="min-w-0 text-base font-semibold text-ink">{{ p.name }}</span>
                    <Badge v-if="imported.has(p.source_url)" tone="ok" class="shrink-0">已导入</Badge>
                    <Button v-else size="sm" class="min-h-[44px] shrink-0" @click="openCreate(p)">导入</Button>
                  </div>
                  <p class="text-sm leading-relaxed text-muted">{{ p.description }}</p>
                </div>
              </li>
            </ul>
            <p class="text-xs leading-relaxed text-muted">
              模板来自 <a href="https://github.com/ACL4SSR/ACL4SSR" target="_blank" rel="noopener">ACL4SSR</a>（CC-BY-SA-4.0）。也可以填任意 subconverter 格式的 ini 地址，或者直接粘贴内容。
            </p>
          </Section>
        </div>
      </div>
    </LoadState>
  </div>

  <ChangeDialog
    v-model:open="formOpen"
    :title="creating ? '新建分流规则' : `修改分流规则 ${form.name}`"
    description="预演时会下载并解析模板，确认策略组和规则数量后再执行。"
    :request="formRequest"
  >
    <fieldset class="flex flex-col gap-2">
      <legend class="mb-2 text-sm font-medium text-ink">模板来源</legend>
      <div
        class="neu-well grid gap-2 rounded-[24px] bg-surface p-2"
        :class="creating ? 'grid-cols-1 sm:grid-cols-3' : 'grid-cols-2'"
      >
        <label
          v-if="creating"
          class="neu-seg flex min-h-[44px] cursor-pointer items-center justify-center rounded-[16px] px-4 py-2 text-sm"
          :class="form.mode === 'preset' ? 'is-active font-semibold text-blurple' : 'font-medium text-muted hover:text-ink'"
        >
          <input v-model="form.mode" type="radio" value="preset" class="sr-only" />
          ACL4SSR 模板
        </label>
        <label
          class="neu-seg flex min-h-[44px] cursor-pointer items-center justify-center rounded-[16px] px-4 py-2 text-sm"
          :class="form.mode === 'url' ? 'is-active font-semibold text-blurple' : 'font-medium text-muted hover:text-ink'"
        >
          <input v-model="form.mode" type="radio" value="url" class="sr-only" />
          ini 地址
        </label>
        <label
          class="neu-seg flex min-h-[44px] cursor-pointer items-center justify-center rounded-[16px] px-4 py-2 text-sm"
          :class="form.mode === 'content' ? 'is-active font-semibold text-blurple' : 'font-medium text-muted hover:text-ink'"
        >
          <input v-model="form.mode" type="radio" value="content" class="sr-only" />
          粘贴内容
        </label>
      </div>
    </fieldset>

    <template v-if="form.mode === 'preset'">
      <label class="flex flex-col gap-2">
        <span class="text-sm font-medium text-ink">模板</span>
        <span class="relative block">
          <select
            v-model="form.preset"
            class="neu-input min-h-[44px] w-full appearance-none rounded-[16px] bg-surface py-3 pr-12 pl-4 text-sm text-ink"
          >
            <option v-for="p in presets.data.value?.items ?? []" :key="p.code" :value="p.code">{{ p.name }}</option>
          </select>
          <ChevronDown class="pointer-events-none absolute top-1/2 right-4 size-4 -translate-y-1/2 text-muted" aria-hidden="true" />
        </span>
        <span v-if="presetPicked" class="text-xs leading-relaxed text-muted">{{ presetPicked.description }}</span>
      </label>
    </template>

    <Field
      v-else-if="form.mode === 'url'"
      v-model="form.url"
      label="ini 模板地址"
      hint="subconverter 格式，例如 ACL4SSR 的 Clash/config/*.ini；服务端每 6 小时重新拉取"
      placeholder="https://"
    />

    <label v-else class="flex flex-col gap-2">
      <span class="text-sm font-medium text-ink">ini 模板内容</span>
      <textarea
        v-model="form.content"
        rows="10"
        spellcheck="false"
        class="neu-input min-h-40 w-full rounded-[16px] bg-surface px-4 py-3 font-mono text-xs leading-relaxed text-ink"
        placeholder="ruleset=🎯 全球直连,https://…&#10;custom_proxy_group=🚀 节点选择`select`.*"
      />
      <span class="text-xs leading-relaxed text-muted">只使用 ruleset 和 custom_proxy_group 两类配置，其余忽略。</span>
    </label>

    <Field v-if="creating" v-model="form.code" label="代号" :hint="form.mode === 'preset' ? '留空用模板的代号' : '小写字母、数字和连字符'" />
    <Field v-model="form.name" label="名称" :hint="form.mode === 'preset' && creating ? '留空用模板的名称；用户侧会看到这个名字' : '用户侧会看到这个名字'" />
    <Field v-model="form.description" label="说明" hint="用户侧选择时显示" />

    <label class="flex min-h-[44px] cursor-pointer items-center justify-between gap-4 py-2">
      <span class="text-sm font-medium text-ink">允许用户在用户侧自选</span>
      <span class="relative inline-flex shrink-0 items-center">
        <input v-model="form.selectable" type="checkbox" role="switch" :aria-checked="form.selectable" class="peer sr-only" />
        <span class="neu-toggle-track flex h-8 w-[56px] items-center rounded-[16px] bg-surface p-1 peer-focus-visible:outline-2 peer-focus-visible:outline-offset-[3px] peer-focus-visible:outline-blurple">
          <span
            class="neu-toggle-knob size-6 rounded-full"
            :class="form.selectable ? 'is-on translate-x-6 bg-blurple' : 'translate-x-0 bg-surface'"
          />
        </span>
      </span>
    </label>
  </ChangeDialog>

  <ChangeDialog v-if="op" v-model:open="opOpen" :title="op.title" :request="op.request" confirm-only />
</template>

<style scoped>
.neu-card {
  border: none;
  box-shadow: var(--shadow-extruded);
}

.neu-well {
  border: none;
  box-shadow: var(--shadow-inset);
}

.neu-pill {
  border: none;
  box-shadow: var(--shadow-hover);
}

.neu-dot {
  box-shadow: var(--shadow-pressed);
}

.neu-row-btn {
  transition: color 200ms ease-out;
}

.neu-row-btn:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-pick-card {
  border: none;
  box-shadow: var(--shadow-extruded);
  transition: box-shadow 200ms ease-out, transform 200ms ease-out;
}

.neu-pick-card:hover {
  box-shadow: var(--shadow-hover);
  transform: translateY(-2px);
}

.neu-pick-card:active,
.neu-pick-card.is-selected {
  box-shadow: var(--shadow-inset);
  transform: none;
}

.neu-pick-card:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-seg {
  border: none;
  background-color: var(--color-surface);
  transition: box-shadow 200ms ease-out, color 200ms ease-out;
}

.neu-seg.is-active {
  box-shadow: var(--shadow-extruded);
}

.neu-seg:not(.is-active):hover {
  box-shadow: var(--shadow-hover);
}

.neu-seg:has(:focus-visible) {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-input {
  border: none;
  box-shadow: var(--shadow-inset);
  transition: box-shadow 200ms ease-out;
}

.neu-input:focus {
  outline: none;
  box-shadow: inset 8px 8px 16px rgb(109 93 252 / 0.3), inset -8px -8px 16px #ffffff;
}

.neu-input:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-toggle-track {
  border: none;
  box-shadow: var(--shadow-inset);
}

.neu-toggle-knob {
  border: none;
  box-shadow: var(--shadow-extruded);
  transition: transform 200ms ease-out, background-color 200ms ease-out, box-shadow 200ms ease-out;
}

.neu-toggle-knob.is-on {
  box-shadow: var(--shadow-hover);
}

@media (prefers-reduced-motion: reduce) {
  .neu-row-btn,
  .neu-pick-card,
  .neu-seg,
  .neu-input,
  .neu-toggle-knob {
    transition: none;
  }

  .neu-pick-card:hover {
    transform: none;
  }
}
</style>
