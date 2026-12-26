<script setup lang="ts">
import { X } from 'lucide-vue-next'
import { DialogClose, DialogContent, DialogDescription, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from 'reka-ui'
defineProps<{ title: string; description?: string }>()
const open = defineModel<boolean>('open', { default: false })
</script>

<template>
  <DialogRoot v-model:open="open">
    <DialogPortal>
      <DialogOverlay
        class="fixed inset-0 z-40 bg-scrim backdrop-blur-[3px] data-[state=open]:animate-[p-fade_200ms_ease-out] motion-reduce:animate-none"
      />
      <DialogContent
        class="fixed top-1/2 left-1/2 z-50 flex max-h-[85vh] w-[min(calc(100vw-32px),480px)] -translate-x-1/2 -translate-y-1/2 flex-col gap-6 overflow-y-auto rounded-card bg-surface p-6 shadow-extruded outline-none focus-visible:outline-2 focus-visible:outline-solid focus-visible:outline-offset-[3px] focus-visible:outline-blurple data-[state=open]:animate-[p-pop_200ms_ease-out] motion-reduce:animate-none sm:p-8"
      >
        <div class="flex min-w-0 flex-col gap-2 pr-14">
          <DialogTitle class="text-lg font-semibold leading-snug text-ink">{{ title }}</DialogTitle>
          <DialogDescription v-if="description" class="text-sm leading-relaxed text-muted">{{ description }}</DialogDescription>
        </div>
        <slot :close="() => (open = false)" />
        <DialogClose
          class="absolute top-4 right-4 inline-flex size-11 cursor-pointer items-center justify-center rounded-pill bg-surface text-muted shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-ink hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-solid focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none sm:top-6 sm:right-6 sm:size-10"
          aria-label="关闭"
        >
          <X class="size-4" aria-hidden="true" />
        </DialogClose>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
