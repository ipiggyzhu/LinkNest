<script setup lang="ts">
import { onUnmounted } from 'vue'
import { CachedPage, PageSkeleton } from '@linknest/ui'
import { Toaster } from 'vue-sonner'
import { navigation } from './router'

const stopPrefetch = navigation.start()
onUnmounted(stopPrefetch)
</script>

<template>
  <PageSkeleton v-if="navigation.pending.value" title="正在打开" />
  <div v-show="!navigation.pending.value">
    <RouterView v-slot="{ Component, route: pageRoute }">
      <KeepAlive :max="navigation.cacheSize">
        <CachedPage v-if="Component" :key="pageRoute.path" :component="Component" :route="pageRoute" />
      </KeepAlive>
    </RouterView>
  </div>
  <Toaster position="top-center" :toast-options="{ style: { fontFamily: 'inherit' } }" />
</template>
