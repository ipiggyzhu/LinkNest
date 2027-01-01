import { api, type List, type MyOrder, type MyPlans, type MyReferral, type MySubscription, type PortalConfig, type Ticket, type TicketMessage } from '@linknest/api'
import type { RouteLocationNormalized, RouteLocationResolved } from 'vue-router'
import { queryClient } from './query-client'

export function prefetchData(route: RouteLocationNormalized | RouteLocationResolved) {
  const query = (options: any) => {
    const cached = queryClient.getQueryData(options.queryKey)
    const task = queryClient.prefetchQuery(options)
    return cached !== undefined ? Promise.resolve() : task
  }
  const id = String(route.params.id ?? '')
  const order = String(route.params.no ?? '')
  const config = () => query({ queryKey: ['config'], queryFn: () => api.get<PortalConfig>('/api/v1/me/config'), staleTime: 5 * 60_000 })
  const subscription = () => query({ queryKey: ['me', 'subscription'], queryFn: () => api.get<MySubscription>('/api/v1/me/subscription') })
  switch (route.name) {
    case 'home': return Promise.all([
      config(), subscription(),
      query({ queryKey: ['me', 'traffic'], queryFn: () => api.get<{ items: { day: string; bytes: number }[] }>('/api/v1/me/traffic') }),
    ])
    case 'buy': return Promise.all([
      config(), subscription(),
      query({ queryKey: ['me', 'plans'], queryFn: () => api.get<MyPlans>('/api/v1/me/plans') }),
    ])
    case 'orders': return Promise.all([
      subscription(), config(),
      query({ queryKey: ['me', 'orders'], queryFn: () => api.get<List<MyOrder>>('/api/v1/me/orders') }),
    ])
    case 'tickets': return Promise.all([
      subscription(),
      query({ queryKey: ['me', 'tickets'], queryFn: () => api.get<List<Ticket>>('/api/v1/me/tickets') }),
    ])
    case 'invite': return Promise.all([
      subscription(),
      query({ queryKey: ['me', 'referral'], queryFn: () => api.get<MyReferral>('/api/v1/me/referral') }),
    ])
    case 'ticket': return query({
      queryKey: ['me', 'ticket', id],
      queryFn: () => api.get<{ ticket: Ticket; messages: TicketMessage[] }>('/api/v1/me/tickets/{id}', { params: { id } }),
    })
    case 'order': return query({ queryKey: ['me', 'order', order], queryFn: () => api.get<{ order: MyOrder }>('/api/v1/me/orders/{id}', { params: { id: order } }) })
    case 'password': return subscription()
    default: return Promise.resolve()
  }
}
