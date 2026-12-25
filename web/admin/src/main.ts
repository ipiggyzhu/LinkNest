import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { isApiError, shouldRetryQuery } from '@linknest/api'
import { initTheme } from '@linknest/ui'
import App from './App.vue'
import { router } from './router'
import './main.css'

initTheme()

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 10_000,
      retry: (count, e) => shouldRetryQuery(count, e, isApiError),
    },
  },
})

createApp(App).use(createPinia()).use(router).use(VueQueryPlugin, { queryClient }).mount('#app')
