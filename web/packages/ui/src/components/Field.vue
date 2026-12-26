<script setup lang="ts">
// 表单项：标签、输入框、提示或错误。错误通过 aria-describedby 关联到输入框。
import { useId } from 'vue'
const props = defineProps<{ label: string; hint?: string; error?: string; type?: string; autocomplete?: string; required?: boolean; placeholder?: string; inputmode?: 'email' | 'text' | 'numeric' }>()
const model = defineModel<string>({ default: '' })
const id = useId()
void props
</script>

<template>
  <div class="flex min-w-0 flex-col gap-2">
    <label :for="id" class="text-xs leading-[1.4] font-medium tracking-[0.08em] text-muted">{{ label }}</label>
    <input
      :id="id"
      v-model="model"
      :type="type ?? 'text'"
      :autocomplete="autocomplete"
      :required="required"
      :placeholder="placeholder"
      :inputmode="inputmode"
      :aria-invalid="error ? true : undefined"
      :aria-describedby="error || hint ? id + '-d' : undefined"
      :class="[
        'nm-field-input min-h-11 w-full min-w-0 rounded-input border-0 bg-surface px-4 py-3 text-field text-ink shadow-inset transition-[box-shadow,color] duration-200 ease-out placeholder:text-ink/60 motion-reduce:transition-none',
        error && 'nm-field-input--error',
      ]"
    />
    <p v-if="error" :id="id + '-d'" class="text-xs leading-[1.4] font-medium text-coral">{{ error }}</p>
    <p v-else-if="hint" :id="id + '-d'" class="text-xs leading-[1.4] text-muted">{{ hint }}</p>
  </div>
</template>

<style scoped>
.nm-field-input--error {
  box-shadow:
    inset 8px 8px 16px color-mix(in srgb, var(--color-coral) 28%, var(--color-shadow-dark)),
    inset -8px -8px 16px var(--color-shadow-light);
}

.nm-field-input:focus {
  outline: none;
  box-shadow:
    inset 8px 8px 16px color-mix(in srgb, var(--color-blurple) 30%, transparent),
    inset -8px -8px 16px var(--color-shadow-light);
}

.nm-field-input:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}
</style>
