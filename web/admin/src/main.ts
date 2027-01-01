import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { VueQueryPlugin } from '@tanstack/vue-query'
import { initTheme } from '@linknest/ui'
import App from './App.vue'
import { router } from './router'
import { queryClient } from './lib/query-client'
import './main.css'

initTheme()

createApp(App).use(createPinia()).use(router).use(VueQueryPlugin, { queryClient }).mount('#app')
