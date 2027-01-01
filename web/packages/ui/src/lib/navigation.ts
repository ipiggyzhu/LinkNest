import { shallowRef } from 'vue'
import type { RouteLocationNormalized, RouteLocationResolved, Router } from 'vue-router'
import { navigationPolicy } from './navigation-policy.js'

type Destination = RouteLocationNormalized | RouteLocationResolved
interface Options {
  canPrefetch: () => boolean
  prefetchData: (route: Destination) => Promise<unknown>
  idle: string[]
  secondary?: string[]
}

export function createNavigation(router: Router, options: Options) {
  const pending = shallowRef<RouteLocationNormalized>()
  const policy = navigationPolicy(navigator)
  const chunks = new WeakMap<Function, Promise<unknown>>()
  const tasks = new Map<string, Promise<unknown>>()

  function loadChunk(route: Destination) {
    return Promise.all(route.matched.map((record) => {
      const loader = record.components?.default
      if (typeof loader !== 'function') return
      let task = chunks.get(loader)
      if (!task) {
        task = Promise.resolve().then(() => (loader as () => Promise<unknown>)())
        chunks.set(loader, task)
        task.catch(() => chunks.delete(loader))
      }
      return task
    }))
  }

  function prefetch(route: Destination, data = true) {
    if (!options.canPrefetch() || navigator.onLine === false) return Promise.resolve()
    return Promise.allSettled([loadChunk(route), ...(data ? [options.prefetchData(route)] : [])])
  }

  router.beforeEach((to, from) => {
    if (to.path !== from.path) pending.value = to
    tasks.set(to.fullPath, prefetch(to))
  })
  router.afterEach((to) => {
    const task = tasks.get(to.fullPath)
    if (!task) {
      if (pending.value?.fullPath === to.fullPath) pending.value = undefined
      return
    }
    void task.finally(() => {
      tasks.delete(to.fullPath)
      if (pending.value?.fullPath === to.fullPath) pending.value = undefined
    })
  })
  router.onError((_error, to) => {
    if (to) tasks.delete(to.fullPath)
    if (to && pending.value?.fullPath === to.fullPath) pending.value = undefined
  })

  function start() {
    let stopped = false
    let hoverTimer: ReturnType<typeof setTimeout> | undefined
    let idleTimer: ReturnType<typeof setTimeout> | undefined
    let idleHandle: number | undefined
    const idleRoutes = policy.idle ? [...options.idle, ...(policy.secondary ? options.secondary ?? [] : [])] : []
    let index = 0

    function schedule() {
      if (stopped || index >= idleRoutes.length) return
      idleTimer = setTimeout(() => {
        if ('requestIdleCallback' in window) idleHandle = window.requestIdleCallback(() => { void warmNext() }, { timeout: 1200 })
        else void warmNext()
      }, 1200)
    }

    async function warmNext() {
      if (stopped) return
      if (document.visibilityState !== 'visible' || pending.value || !options.canPrefetch()) {
        schedule()
        return
      }
      const name = idleRoutes[index++]
      if (name !== router.currentRoute.value.name) await prefetch(router.resolve({ name }), false)
      schedule()
    }

    function target(event: Event) {
      const anchor = (event.target as Element | null)?.closest?.('a[href]') as HTMLAnchorElement | null
      if (!anchor || anchor.target === '_blank' || anchor.hasAttribute('download')) return
      const url = new URL(anchor.href, location.href)
      if (url.origin !== location.origin) return
      const base = router.options.history.base.replace(/\/$/, '')
      if (base && !url.pathname.startsWith(base + '/')) return
      const route = router.resolve((url.pathname.slice(base.length) || '/') + url.search)
      if (!route.name || !route.matched.length || route.matched.some((record) => record.redirect)) return
      return route
    }

    function deliberate(event: Event) {
      clearTimeout(hoverTimer)
      const route = target(event)
      if (route) void prefetch(route)
    }

    function hover(event: PointerEvent) {
      if (!policy.hover || event.pointerType === 'touch') return
      clearTimeout(hoverTimer)
      const route = target(event)
      if (route) hoverTimer = setTimeout(() => { void prefetch(route) }, 120)
    }

    function leave() { clearTimeout(hoverTimer) }
    document.addEventListener('pointerover', hover)
    document.addEventListener('pointerout', leave)
    document.addEventListener('pointerdown', deliberate, { passive: true })
    document.addEventListener('focusin', deliberate)
    schedule()

    return () => {
      stopped = true
      clearTimeout(hoverTimer)
      clearTimeout(idleTimer)
      if (idleHandle !== undefined) window.cancelIdleCallback(idleHandle)
      document.removeEventListener('pointerover', hover)
      document.removeEventListener('pointerout', leave)
      document.removeEventListener('pointerdown', deliberate)
      document.removeEventListener('focusin', deliberate)
    }
  }

  return { pending, cacheSize: policy.cacheSize, start }
}
