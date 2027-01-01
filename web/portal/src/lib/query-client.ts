import { QueryClient } from '@tanstack/vue-query'
import { isApiError } from '@linknest/api'

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      gcTime: 10 * 60_000,
      refetchOnWindowFocus: true,
      retry: (count, error) => !isApiError(error) || (error.status >= 500 && count < 2),
    },
  },
})
