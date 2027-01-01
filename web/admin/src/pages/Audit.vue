<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { usePageInfiniteQuery } from '@linknest/ui'
import { api, errorText, fmt, type Audit, type List } from '@linknest/api'
import { Badge, Button, Card, Empty, LoadState } from '@linknest/ui'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import { entries, results, risks } from '../lib/labels'

const route = useRoute()
const router = useRouter()
const param = (k: string) => (typeof route.query[k] === 'string' ? (route.query[k] as string) : '')
const q = computed(() => param('q'))
const entry = computed(() => param('entry'))
const result = computed(() => param('result'))
const target = computed(() => param('target'))
const form = ref({ q: q.value, entry: entry.value, result: result.value })
watch([q, entry, result], () => (form.value = { q: q.value, entry: entry.value, result: result.value }))

function apply() {
  const next: Record<string, string> = {}
  for (const [k, v] of Object.entries({ ...form.value, target: target.value })) if (v) next[k] = v.trim()
  router.replace({ query: next })
}

const list = usePageInfiniteQuery({
  queryKey: ['audit', q, entry, result, target],
  queryFn: ({ pageParam }) =>
    api.get<List<Audit>>('/api/v1/audit', { query: { q: q.value, entry: entry.value, result: result.value, target: target.value, cursor: pageParam || undefined, limit: 50 } }),
  initialPageParam: 0,
  getNextPageParam: (last) => last.next_cursor ?? undefined,
  refetchInterval: 30_000,
})
const rows = computed(() => list.data.value?.pages.flatMap((page: List<Audit>) => page.items) ?? [])
</script>

<template>
  <div class="flex w-full min-w-0 flex-col gap-8">
    <PageHeader title="审计日志" lead="每一个写操作都在这里：谁、从哪个入口、做了什么、结果如何。" />

    <Card as="section" aria-label="筛选条件" class="flex flex-col gap-6 p-6 md:p-8">
      <form role="search" class="grid grid-cols-1 items-end gap-4 md:grid-cols-12 md:gap-6" @submit.prevent="apply">
        <label class="flex min-w-0 flex-col gap-2 md:col-span-5">
          <span class="text-xs font-medium tracking-[0.08em] text-muted">搜索</span>
          <input v-model="form.q" type="search" placeholder="操作、对象或 change_id" class="neu-field" />
        </label>
        <label class="flex min-w-0 flex-col gap-2 md:col-span-3">
          <span class="text-xs font-medium tracking-[0.08em] text-muted">入口</span>
          <select v-model="form.entry" class="neu-field neu-select">
            <option value="">全部入口</option>
            <option v-for="(label, k) in entries" :key="k" :value="k">{{ label }}</option>
          </select>
        </label>
        <label class="flex min-w-0 flex-col gap-2 md:col-span-2">
          <span class="text-xs font-medium tracking-[0.08em] text-muted">结果</span>
          <select v-model="form.result" class="neu-field neu-select">
            <option value="">全部结果</option>
            <option v-for="(r, k) in results" :key="k" :value="k">{{ r.label }}</option>
          </select>
        </label>
        <div class="md:col-span-2">
          <Button type="submit" variant="primary" class="min-h-11 w-full">筛选</Button>
        </div>
      </form>

      <div v-if="target" class="neu-well flex flex-wrap items-center justify-between gap-4 p-4 text-sm text-muted">
        <p class="min-w-0">
          只看对象 <span class="font-mono text-ink break-all">{{ target }}</span>
        </p>
        <button
          type="button"
          class="neu-pill-btn"
          @click="router.replace({ query: { ...route.query, target: undefined } })"
        >
          清除
        </button>
      </div>
    </Card>

    <LoadState :loading="list.isPending.value" :error="list.error.value" :message="list.error.value ? errorText(list.error.value) : undefined" @retry="list.refetch()">
      <div class="flex flex-col gap-8">
        <div class="hidden md:block">
          <Table :min-width="980" label="审计日志">
            <thead>
              <tr>
                <th>时间</th>
                <th>操作</th>
                <th>凭证</th>
                <th>调用方自报</th>
                <th>入口</th>
                <th>风险</th>
                <th>变更计划</th>
                <th>结果</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="a in rows" :key="a.id">
                <td class="whitespace-nowrap text-sm text-muted tabular">{{ fmt.date(a.at).slice(5) }} {{ fmt.time(a.at) }}</td>
                <td class="min-w-[220px] max-w-[340px] text-sm text-ink">
                  <p class="break-words">{{ a.detail?.summary ?? a.action }}</p>
                  <p v-if="a.detail?.error" class="mt-2 text-xs text-coral break-words">{{ a.detail.error }}</p>
                  <p v-else-if="a.detail?.reason" class="mt-2 text-xs text-muted break-words">{{ a.detail.reason }}</p>
                </td>
                <td class="whitespace-nowrap text-sm text-ink">{{ a.subject }}</td>
                <td class="whitespace-nowrap text-sm text-muted">{{ a.actor_claim || '—' }}</td>
                <td class="whitespace-nowrap text-sm text-ink">{{ entries[a.entry] ?? a.entry }}</td>
                <td class="whitespace-nowrap">
                  <Badge :tone="risks[a.risk]?.tone">{{ risks[a.risk]?.label ?? a.risk }}</Badge>
                </td>
                <td class="whitespace-nowrap font-mono text-xs text-ink tabular" :title="a.change_id">{{ a.change_id || '—' }}</td>
                <td class="whitespace-nowrap">
                  <Badge :tone="results[a.result]?.tone">{{ results[a.result]?.label ?? a.result }}</Badge>
                </td>
              </tr>
              <tr v-if="rows.length === 0">
                <td colspan="8"><Empty title="没有符合条件的记录" /></td>
              </tr>
            </tbody>
          </Table>
        </div>

        <div class="flex flex-col gap-8 md:hidden">
          <Card v-if="rows.length === 0" class="p-6">
            <Empty title="没有符合条件的记录" />
          </Card>
          <article
            v-for="a in rows"
            :key="a.id"
            class="flex flex-col gap-4 rounded-card bg-surface p-6 shadow-extruded"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="whitespace-nowrap text-xs text-muted tabular">{{ fmt.date(a.at).slice(5) }} {{ fmt.time(a.at) }}</span>
              <div class="flex flex-wrap items-center gap-2">
                <Badge :tone="risks[a.risk]?.tone">{{ risks[a.risk]?.label ?? a.risk }}</Badge>
                <Badge :tone="results[a.result]?.tone">{{ results[a.result]?.label ?? a.result }}</Badge>
              </div>
            </div>

            <div class="flex flex-col gap-2">
              <p class="text-base font-medium text-ink break-words">{{ a.detail?.summary ?? a.action }}</p>
              <p v-if="a.detail?.error" class="text-sm text-coral break-words">{{ a.detail.error }}</p>
              <p v-else-if="a.detail?.reason" class="text-sm text-muted break-words">{{ a.detail.reason }}</p>
            </div>

            <dl class="neu-well grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 p-4 text-xs">
              <dt class="text-muted">凭证</dt>
              <dd class="min-w-0 text-ink break-all">{{ a.subject }}</dd>
              <dt class="text-muted">调用方自报</dt>
              <dd class="min-w-0 text-muted break-all">{{ a.actor_claim || '—' }}</dd>
              <dt class="text-muted">入口</dt>
              <dd class="min-w-0 text-ink">{{ entries[a.entry] ?? a.entry }}</dd>
              <dt class="text-muted">变更计划</dt>
              <dd class="min-w-0 font-mono text-ink break-all tabular" :title="a.change_id">{{ a.change_id || '—' }}</dd>
            </dl>
          </article>
        </div>

        <div v-if="list.hasNextPage.value" class="flex justify-center">
          <Button class="min-h-11 px-8" :loading="list.isFetchingNextPage.value" @click="list.fetchNextPage()">加载更多</Button>
        </div>
      </div>
    </LoadState>
  </div>
</template>

<style scoped>
.neu-field {
  width: 100%;
  min-height: 44px;
  border: 0;
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  color: var(--color-ink);
  font-size: var(--text-sm);
  line-height: 1.55;
  padding: 12px 16px;
  box-shadow: var(--shadow-inset);
  outline: none;
  transition: box-shadow 200ms ease-out;
}

.neu-field::placeholder {
  color: var(--color-muted);
  opacity: 0.78;
}

.neu-field:focus {
  box-shadow:
    inset 8px 8px 16px rgb(109 93 252 / 0.3),
    inset -8px -8px 16px var(--color-shadow-light);
}

.neu-field:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-select {
  appearance: none;
  cursor: pointer;
  padding-right: 40px;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' viewBox='0 0 16 16' fill='none'%3E%3Cpath d='M4 6l4 4 4-4' stroke='%233d4451' stroke-width='1.5' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 14px center;
  background-size: 16px 16px;
}

.neu-select option {
  background-color: var(--color-surface);
  color: var(--color-ink);
}

.neu-well {
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-inset);
}

.neu-pill-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 0 20px;
  border: 0;
  border-radius: var(--radius-pill);
  background-color: var(--color-surface);
  color: var(--color-blurple);
  font-size: var(--text-sm);
  font-weight: 500;
  cursor: pointer;
  box-shadow: var(--shadow-extruded);
  transition: box-shadow 200ms ease-out, color 200ms ease-out;
}

.neu-pill-btn:hover {
  box-shadow: var(--shadow-hover);
}

.neu-pill-btn:active {
  box-shadow: var(--shadow-pressed);
}

.neu-pill-btn:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}
</style>
