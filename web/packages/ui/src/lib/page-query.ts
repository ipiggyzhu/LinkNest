import { computed, inject, ref, toValue, type InjectionKey, type MaybeRefOrGetter, type Ref } from 'vue'
import { useQuery, useInfiniteQuery, type DefaultError, type InfiniteData, type QueryKey, type QueryClient, type UseInfiniteQueryOptions, type UseInfiniteQueryReturnType } from '@tanstack/vue-query'

export const pageActivityKey: InjectionKey<Ref<boolean>> = Symbol('page-activity')

function activeOptions<Options extends object>(options: MaybeRefOrGetter<Options>) {
  const active = inject(pageActivityKey, ref(true))
  return computed(() => {
    const current = toValue(options)
    const enabled = (current as { enabled?: MaybeRefOrGetter<boolean> }).enabled
    return { ...current, enabled: active.value && toValue(enabled ?? true) }
  })
}

export const usePageQuery = ((options: any, client?: QueryClient) =>
  useQuery(activeOptions(options) as any, client)) as typeof useQuery

export function usePageInfiniteQuery<
  TQueryFnData,
  TError = DefaultError,
  TData = InfiniteData<TQueryFnData>,
  TQueryKey extends QueryKey = QueryKey,
  TPageParam = unknown,
>(
  options: import('vue').MaybeRef<UseInfiniteQueryOptions<TQueryFnData, TError, TData, TQueryFnData, TQueryKey, TPageParam>>,
  client?: QueryClient,
): UseInfiniteQueryReturnType<TData, TError> {
  return useInfiniteQuery(activeOptions(options) as any, client)
}
