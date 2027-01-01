<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch, type Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useQuery } from '@tanstack/vue-query'
import {
  BarChart3, Cable, Gift, HardDrive, KeyRound, LayoutDashboard, LogOut, MessagesSquare, Package,
  Plug, Receipt, Route, ScrollText, Server, ShieldCheck, TicketPercent, Users, Waypoints,
} from 'lucide-vue-next'
import { api, type Status } from '@linknest/api'
import { CachedPage, PageSkeleton } from '@linknest/ui'
import { useSession } from '../lib/session'
import { adminQueries } from '../lib/queries'
import { queryClient } from '../lib/query-client'
import { navigation } from '../router'
import Logo from './Logo.vue'

const session = useSession()
const router = useRouter()
const route = useRoute()
const mobileNavRef = ref<HTMLElement | null>(null)
const destination = computed(() => navigation.pending.value ?? route)
const stopPrefetch = navigation.start()
onUnmounted(stopPrefetch)

// 导航上的待审批数，半分钟刷新一次
const pending = useQuery({
  ...adminQueries.approvals('pending'),
  refetchInterval: 30_000,
})
const pendingCount = computed(() => (pending.data.value?.items ?? []).filter((a) => a.status === 'pending').length)
// 工单徽标：等你处理的工单数，跟总览共用一份数据
const status = useQuery({ queryKey: ['status'], queryFn: () => api.get<Status>('/api/v1/status'), refetchInterval: 60_000 })
const ticketCount = computed(() => status.data.value?.tickets?.needs_human ?? 0)

interface Item { name: string; label: string; icon: Component; match: string[]; count?: number }
const groups = computed<{ label: string; items: Item[] }[]>(() => [
  {
    label: '运营',
    items: [
      { name: 'overview', label: '总览', icon: LayoutDashboard, match: ['overview'] },
      { name: 'approvals', label: '审批', icon: ShieldCheck, match: ['approvals', 'approval'], count: pendingCount.value },
      { name: 'tickets', label: '工单', icon: MessagesSquare, match: ['tickets', 'ticket'], count: ticketCount.value },
    ],
  },
  {
    label: '基础设施',
    items: [
      { name: 'nodes', label: '节点', icon: Server, match: ['nodes', 'node'] },
      { name: 'machines', label: '机器', icon: HardDrive, match: ['machines'] },
      { name: 'topology', label: '链式代理', icon: Cable, match: ['topology'] },
      { name: 'routes', label: '线路', icon: Waypoints, match: ['routes'] },
      { name: 'rules', label: '分流规则', icon: Route, match: ['rules'] },
    ],
  },
  {
    label: '业务',
    items: [
      { name: 'plans', label: '套餐', icon: Package, match: ['plans'] },
      { name: 'users', label: '用户', icon: Users, match: ['users'] },
      { name: 'orders', label: '订单', icon: Receipt, match: ['orders'] },
      { name: 'coupons', label: '优惠券', icon: TicketPercent, match: ['coupons'] },
      { name: 'referrals', label: '邀请返佣', icon: Gift, match: ['referrals'] },
      { name: 'reports', label: '报表', icon: BarChart3, match: ['reports'] },
    ],
  },
  {
    label: '系统',
    items: [
      { name: 'integrations', label: '集成', icon: Plug, match: ['integrations'] },
      { name: 'audit', label: '审计日志', icon: ScrollText, match: ['audit'] },
    ],
  },
])

const flatItems = computed(() => groups.value.flatMap((g) => g.items))
const isActive = (i: Item) => i.match.includes(String(destination.value.name))

const activeSection = computed(() => {
  if (destination.value.name === 'account') return { group: '账户', label: '账户与凭证' }
  for (const g of groups.value) {
    const found = g.items.find((i) => isActive(i))
    if (found) return { group: g.label, label: found.label }
  }
  return { group: '管理端', label: '控制台' }
})

const initial = computed(() => [...(session.me?.operator.name ?? '?')][0]?.toUpperCase())

function centerActiveMobileNav() {
  const nav = mobileNavRef.value
  if (!nav || nav.offsetParent === null) return
  const active = nav.querySelector<HTMLElement>('[aria-current="page"]')
  if (!active) return
  const reduced = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  active.scrollIntoView({ inline: 'center', block: 'nearest', behavior: reduced ? 'auto' : 'smooth' })
}

onMounted(() => centerActiveMobileNav())
watch(() => route.fullPath, () => nextTick(centerActiveMobileNav))

async function logout() {
  await session.logout()
  queryClient.clear()
  router.replace({ name: 'login' })
}

// 页面带 <base href>，"#main" 会被解析成 base 首页的锚点，所以直接聚焦
function focusMain() {
  document.getElementById('main')?.focus()
}
</script>

<template>
  <div class="min-h-dvh w-full overflow-x-clip bg-surface text-ink">
    <a
      href="#main"
      class="sr-only z-50 rounded-button bg-surface px-4 py-2 text-sm font-medium text-ink shadow-extruded focus:not-sr-only focus:fixed focus:top-4 focus:left-4 focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple"
      @click.prevent="focusMain"
    >
      跳到主要内容
    </a>

    <!-- 窄屏顶栏：同色凸起面板，无边框 -->
    <header class="px-4 pt-4 pb-2 sm:px-6 lg:hidden">
      <div class="flex items-center justify-between gap-4 rounded-card bg-surface px-4 py-4 shadow-extruded sm:px-6">
        <RouterLink
          :to="{ name: 'overview' }"
          class="group inline-flex min-h-11 shrink-0 items-center gap-4 rounded-button text-ink no-underline focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple"
        >
          <Logo />
          <span class="hidden h-6 items-center rounded-pill bg-surface px-2 text-xs leading-none font-medium tracking-[0.08em] text-muted shadow-inset sm:inline-flex">
            管理端
          </span>
        </RouterLink>

        <div class="flex shrink-0 items-center gap-4">
          <div class="hidden items-center gap-4 sm:flex">
            <span
              class="inline-flex size-10 shrink-0 items-center justify-center rounded-pill bg-surface text-sm font-semibold text-blurple shadow-inset"
              aria-hidden="true"
            >
              {{ initial }}
            </span>
            <div class="flex min-w-0 flex-col leading-tight">
              <span class="max-w-[140px] truncate text-sm font-medium text-ink">{{ session.me?.operator.name }}</span>
              <span class="text-xs text-muted">passkey 登录</span>
            </div>
          </div>

          <RouterLink
            :to="{ name: 'account' }"
            :aria-current="route.name === 'account' ? 'page' : undefined"
            :class="[
              'inline-flex size-11 shrink-0 items-center justify-center rounded-button bg-surface no-underline transition-[box-shadow,color] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none',
              route.name === 'account'
                ? 'text-blurple shadow-inset'
                : 'text-muted shadow-extruded hover:text-ink hover:shadow-hover active:shadow-pressed',
            ]"
            aria-label="账户与凭证"
            title="账户与凭证"
          >
            <KeyRound class="size-4" aria-hidden="true" />
          </RouterLink>

          <button
            type="button"
            class="inline-flex size-11 shrink-0 items-center justify-center rounded-button bg-surface text-muted shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-coral hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none"
            aria-label="退出登录"
            title="退出登录"
            @click="logout"
          >
            <LogOut class="size-4" aria-hidden="true" />
          </button>
        </div>
      </div>
    </header>

    <!-- 窄屏吸顶横向滚动导航栏：每项可点热区 ≥ 44px，不重叠无横向页面溢出 -->
    <nav
      ref="mobileNavRef"
      aria-label="主导航"
      class="sticky top-0 z-30 w-full overflow-x-auto overscroll-x-contain bg-surface py-6 [scrollbar-width:none] lg:hidden [&::-webkit-scrollbar]:hidden"
    >
      <div class="flex w-max items-center gap-4 px-4 sm:px-6">
        <RouterLink
          v-for="item in flatItems"
          :key="item.name"
          :to="{ name: item.name }"
          :aria-current="isActive(item) ? 'page' : undefined"
          :class="[
            'inline-flex min-h-11 shrink-0 items-center gap-2 rounded-pill bg-surface px-4 py-2 text-sm whitespace-nowrap no-underline transition-[box-shadow,color] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none',
            isActive(item)
              ? 'font-medium text-ink shadow-inset'
              : 'font-normal text-muted shadow-extruded hover:text-ink hover:shadow-hover active:shadow-pressed',
          ]"
        >
          <span v-if="isActive(item)" class="size-2 shrink-0 rounded-pill bg-blurple" aria-hidden="true" />
          <component
            :is="item.icon"
            :class="['size-4 shrink-0', isActive(item) ? 'text-blurple' : 'text-muted']"
            aria-hidden="true"
          />
          <span>{{ item.label }}</span>
          <span
            v-if="item.count"
            :class="[
              'min-w-6 rounded-pill bg-surface px-2 text-center text-xs leading-5 font-semibold whitespace-nowrap text-blurple tabular',
              isActive(item) ? 'shadow-hover' : 'shadow-inset',
            ]"
          >
            {{ item.count }}<span class="sr-only"> 待处理</span>
          </span>
        </RouterLink>
      </div>
    </nav>

    <!-- 主框架：桌面端左侧凸起导航面板 + 右侧顶栏与内容区 -->
    <div class="mx-auto flex w-full max-w-[1440px] flex-col lg:flex-row lg:items-start lg:gap-8 lg:p-6 xl:p-8">
      <!-- 桌面端左侧同色凸起导航面板 -->
      <nav
        id="side-nav"
        aria-label="主导航"
        class="hidden lg:sticky lg:top-6 lg:flex lg:h-[calc(100dvh-3rem)] lg:w-[272px] lg:shrink-0 lg:flex-col lg:rounded-card lg:bg-surface lg:shadow-extruded xl:top-8 xl:h-[calc(100dvh-4rem)]"
      >
        <div class="flex items-center justify-between gap-2 px-6 pt-6 pb-4">
          <RouterLink
            :to="{ name: 'overview' }"
            class="group inline-flex min-h-11 items-center rounded-button text-ink no-underline focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple"
          >
            <Logo />
          </RouterLink>
          <span class="inline-flex h-6 shrink-0 items-center rounded-pill bg-surface px-2 text-xs leading-none font-medium tracking-[0.08em] text-muted shadow-inset">
            管理端
          </span>
        </div>

        <div class="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto px-4 pt-2 pb-6">
          <div v-for="g in groups" :key="g.label" class="flex flex-col gap-2">
            <p class="px-4 text-xs leading-[1.4] font-medium tracking-[0.08em] text-muted uppercase">
              {{ g.label }}
            </p>
            <RouterLink
              v-for="item in g.items"
              :key="item.name"
              :to="{ name: item.name }"
              :aria-current="isActive(item) ? 'page' : undefined"
              :class="[
                'group flex min-h-11 items-center gap-2 rounded-button bg-surface px-4 py-2 text-sm no-underline transition-[box-shadow,color] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none',
                isActive(item)
                  ? 'font-medium text-ink shadow-inset'
                  : 'font-normal text-muted hover:text-ink hover:shadow-hover active:shadow-pressed',
              ]"
            >
              <span
                :class="[
                  'h-5 w-1.5 shrink-0 rounded-pill transition-colors duration-200 ease-out motion-reduce:transition-none',
                  isActive(item) ? 'bg-blurple' : 'bg-transparent',
                ]"
                aria-hidden="true"
              />
              <component
                :is="item.icon"
                :class="['size-4 shrink-0 transition-colors duration-200 ease-out motion-reduce:transition-none', isActive(item) ? 'text-blurple' : 'text-muted group-hover:text-ink']"
                aria-hidden="true"
              />
              <span class="min-w-0 flex-1 truncate">{{ item.label }}</span>
              <span
                v-if="item.count"
                :class="[
                  'min-w-6 shrink-0 rounded-pill bg-surface px-2 text-center text-xs leading-5 font-semibold whitespace-nowrap text-blurple tabular',
                  isActive(item) ? 'shadow-hover' : 'shadow-inset',
                ]"
              >
                {{ item.count }}<span class="sr-only"> 待处理</span>
              </span>
            </RouterLink>
          </div>
        </div>
      </nav>

      <!-- 右侧内容列 -->
      <div class="flex min-w-0 flex-1 flex-col gap-8">
        <!-- 桌面端顶栏：同色基底靠凸起阴影与留白分层 -->
        <header class="hidden items-center justify-between gap-8 rounded-card bg-surface px-6 py-4 shadow-extruded lg:flex">
          <div class="flex min-w-0 items-center gap-4">
            <span class="text-xs leading-[1.4] font-medium tracking-[0.08em] text-muted uppercase">
              {{ activeSection.group }}
            </span>
            <span class="size-1.5 shrink-0 rounded-pill bg-blurple" aria-hidden="true" />
            <span class="truncate text-sm font-medium text-ink">{{ activeSection.label }}</span>
          </div>

          <div class="flex shrink-0 items-center gap-6">
            <div class="flex items-center gap-4">
              <span
                class="inline-flex size-10 shrink-0 items-center justify-center rounded-pill bg-surface text-sm font-semibold text-blurple shadow-inset"
                aria-hidden="true"
              >
                {{ initial }}
              </span>
              <div class="flex min-w-0 flex-col leading-tight">
                <span class="max-w-[180px] truncate text-sm font-medium text-ink">{{ session.me?.operator.name }}</span>
                <span class="text-xs text-muted">passkey 登录</span>
              </div>
            </div>

            <div class="flex items-center gap-4">
              <RouterLink
                :to="{ name: 'account' }"
                :aria-current="route.name === 'account' ? 'page' : undefined"
                :class="[
                  'inline-flex size-11 shrink-0 items-center justify-center rounded-button bg-surface no-underline transition-[box-shadow,color] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none',
                  route.name === 'account'
                    ? 'text-blurple shadow-inset'
                    : 'text-muted shadow-extruded hover:text-ink hover:shadow-hover active:shadow-pressed',
                ]"
                aria-label="账户与凭证"
                title="账户与凭证"
              >
                <KeyRound class="size-4" aria-hidden="true" />
              </RouterLink>

              <button
                type="button"
                class="inline-flex size-11 shrink-0 items-center justify-center rounded-button bg-surface text-muted shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-coral hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none"
                aria-label="退出登录"
                title="退出登录"
                @click="logout"
              >
                <LogOut class="size-4" aria-hidden="true" />
              </button>
            </div>
          </div>
        </header>

        <main
          id="main"
          tabindex="-1"
          class="flex w-full min-w-0 flex-1 flex-col gap-8 px-4 pt-2 pb-16 focus-visible:rounded-card focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple sm:px-6 lg:px-0 lg:pt-0 lg:pb-8"
        >
          <PageSkeleton v-if="navigation.pending.value" :title="activeSection.label" />
          <div v-show="!navigation.pending.value" class="contents">
            <RouterView v-slot="{ Component, route: pageRoute }">
              <KeepAlive :max="navigation.cacheSize">
                <CachedPage v-if="Component" :key="pageRoute.path" :component="Component" :route="pageRoute" />
              </KeepAlive>
            </RouterView>
          </div>
        </main>
      </div>
    </div>
  </div>
</template>
