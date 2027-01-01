<script setup lang="ts">
// 登录后的页面：顶部同色凸起页头（品牌、桌面端导航、账户、退出），手机端底部凸起导航栏。
// 续费在开通在线支付后才显示。底部标签栏最多 5 项，修改密码放在页头的账户按钮里。
import { computed, type Component } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Gift, House, LifeBuoy, LogOut, ReceiptText, ShoppingBag, UserRound } from 'lucide-vue-next'
import Brand from './Brand.vue'
import { useLogout, usePortalConfig } from '../session'
import { navigation } from '../router'

defineProps<{ serviceName: string; wide?: boolean }>()
const { t } = useI18n()
const route = useRoute()
const destination = computed(() => navigation.pending.value ?? route)
const logout = useLogout()
const config = usePortalConfig()

type Item = { name: string; label: string; short: string; icon: Component; match: string[] }
const items = computed(() =>
  (
    [
      { name: 'home', label: t('nav.home'), short: t('nav.home'), icon: House, match: ['home', 'reset-link'] },
      config.data.value?.payment ? { name: 'buy', label: t('nav.buy'), short: t('nav.buyShort'), icon: ShoppingBag, match: ['buy'] } : null,
      { name: 'orders', label: t('nav.orders'), short: t('nav.orders'), icon: ReceiptText, match: ['orders', 'order'] },
      { name: 'tickets', label: t('nav.tickets'), short: t('nav.tickets'), icon: LifeBuoy, match: ['tickets', 'ticket'] },
      { name: 'invite', label: t('nav.invite'), short: t('nav.invite'), icon: Gift, match: ['invite'] },
    ] as (Item | null)[]
  ).filter((x): x is Item => !!x),
)
const active = (i: Item) => i.match.includes(String(destination.value.name))
</script>

<template>
  <div class="flex min-h-dvh w-full flex-col overflow-x-clip bg-surface text-ink">
    <header class="sticky top-0 z-30 w-full bg-surface px-4 pt-4 pb-4 md:px-6 md:pt-6 md:pb-4">
      <div class="mx-auto flex w-full max-w-[1080px] items-center justify-between gap-4 rounded-card bg-surface px-4 py-2 shadow-extruded md:py-4 lg:px-6">
        <RouterLink
          :to="{ name: 'home' }"
          class="inline-flex min-h-11 min-w-0 shrink items-center rounded-button py-1 text-ink no-underline transition-colors duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none"
        >
          <Brand :name="serviceName" />
        </RouterLink>

        <nav :aria-label="t('home.nav')" class="hidden min-w-0 flex-1 items-center justify-center gap-2 md:flex lg:gap-4">
          <RouterLink
            v-for="item in items"
            :key="item.name"
            :to="{ name: item.name }"
            :aria-current="active(item) ? 'page' : undefined"
            :class="[
              'inline-flex min-h-11 items-center gap-2 rounded-button bg-surface px-3 py-2 text-sm whitespace-nowrap no-underline transition-[box-shadow,color] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none lg:px-4',
              active(item)
                ? 'font-semibold text-blurple shadow-inset hover:text-blurple'
                : 'font-medium text-muted hover:text-ink hover:shadow-hover active:shadow-pressed',
            ]"
          >
            <component :is="item.icon" class="size-4 shrink-0" aria-hidden="true" />
            <span>{{ item.label }}</span>
          </RouterLink>
        </nav>

        <div class="flex shrink-0 items-center gap-4">
          <RouterLink
            :to="{ name: 'password' }"
            :aria-current="route.name === 'password' ? 'page' : undefined"
            :aria-label="t('nav.account')"
            :title="t('nav.account')"
            :class="[
              'inline-flex size-11 items-center justify-center rounded-button bg-surface no-underline transition-[box-shadow,color] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none',
              route.name === 'password'
                ? 'text-blurple shadow-inset hover:text-blurple'
                : 'text-ink shadow-extruded hover:text-blurple hover:shadow-hover active:shadow-pressed',
            ]"
          >
            <UserRound class="size-5" aria-hidden="true" />
          </RouterLink>

          <button
            type="button"
            :aria-label="t('common.logout')"
            :title="t('common.logout')"
            class="inline-flex min-h-11 min-w-11 items-center justify-center gap-2 rounded-button bg-surface px-2 text-sm font-medium text-ink shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-blurple hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none sm:px-4 md:px-2 lg:px-4"
            @click="logout"
          >
            <LogOut class="size-5 shrink-0" aria-hidden="true" />
            <span class="max-sm:sr-only md:sr-only lg:not-sr-only">{{ t('common.logout') }}</span>
          </button>
        </div>
      </div>
    </header>

    <main
      :class="[
        'mx-auto flex w-full flex-1 flex-col gap-8 px-4 pt-4 pb-32 md:px-6 md:pt-8 md:pb-16',
        wide ? 'max-w-[1080px]' : 'max-w-[720px]',
      ]"
    >
      <slot />
    </main>

    <!-- 手机端底部同色凸起导航栏 -->
    <nav
      :aria-label="t('home.nav')"
      class="fixed inset-x-0 bottom-0 z-30 bg-surface px-4 pt-4 pb-[calc(16px+env(safe-area-inset-bottom))] md:hidden"
    >
      <ul class="mx-auto flex w-full max-w-[520px] items-stretch gap-2 rounded-card bg-surface p-2 shadow-extruded">
        <li v-for="item in items" :key="item.name" class="min-w-0 flex-1">
          <RouterLink
            :to="{ name: item.name }"
            :aria-current="active(item) ? 'page' : undefined"
            :class="[
              'flex min-h-12 w-full flex-col items-center justify-center gap-1 rounded-button bg-surface px-1 py-2 text-xs leading-none no-underline transition-[box-shadow,color] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none',
              active(item)
                ? 'font-semibold text-blurple shadow-inset hover:text-blurple'
                : 'font-medium text-muted hover:text-ink hover:shadow-hover active:shadow-pressed',
            ]"
          >
            <component :is="item.icon" class="size-5 shrink-0" :stroke-width="active(item) ? 2.1 : 1.75" aria-hidden="true" />
            <span class="max-w-full truncate">{{ item.short }}</span>
          </RouterLink>
        </li>
      </ul>
    </nav>
  </div>
</template>
