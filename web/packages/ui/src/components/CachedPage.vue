<script setup lang="ts">
import { onActivated, onDeactivated, provide, ref, shallowReactive, watch, type Component } from 'vue'
import { routeLocationKey, type RouteLocationNormalizedLoaded } from 'vue-router'
import { pageActivityKey } from '../lib/page-query'

const props = defineProps<{ component: Component; route: RouteLocationNormalizedLoaded }>()
const active = ref(true)
const localRoute = shallowReactive({ ...props.route })
provide(pageActivityKey, active)
provide(routeLocationKey, localRoute)
watch(() => props.route, (route) => Object.assign(localRoute, route), { flush: 'sync' })
onActivated(() => { active.value = true })
onDeactivated(() => { active.value = false })
</script>

<template>
  <component :is="component" />
</template>
