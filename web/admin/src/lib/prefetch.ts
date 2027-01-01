import type { RouteLocationNormalized, RouteLocationResolved } from 'vue-router'
import { api, type Audit, type List } from '@linknest/api'
import { queryClient } from './query-client'
import { adminGetQuery as get, adminQueries as queries } from './queries'

export function prefetchData(route: RouteLocationNormalized | RouteLocationResolved) {
  const text = (key: string, fallback = '') => typeof route.query[key] === 'string' ? route.query[key] as string : fallback
  const query = (options: any) => {
    const cached = queryClient.getQueryData(options.queryKey)
    const task = queryClient.prefetchQuery(options)
    return cached !== undefined ? Promise.resolve() : task
  }
  const infinite = (options: any) => {
    const cached = queryClient.getQueryData(options.queryKey)
    const task = queryClient.prefetchInfiniteQuery(options)
    return cached !== undefined ? Promise.resolve() : task
  }
  const id = String(route.params.id ?? '')
  const selected = text('id')
  switch (route.name) {
    case 'approvals': return query(queries.approvals(text('status', 'pending')))
    case 'overview': return Promise.all([query(queries.status), query(get('/api/v1/audit', ['audit', 'recent'], { limit: 5 }))])
    case 'nodes': return query(queries.nodes)
    case 'machines': return query(queries.machines)
    case 'topology': return Promise.all([query(queries.nodes), query(queries.machines), query(queries.routes)])
    case 'routes': return Promise.all([query(queries.routes), query(queries.plans), query(get('/api/v1/routes/traffic', ['routes', 'traffic'], { days: 7 }))])
    case 'plans': {
      const code = text('plan')
      return Promise.all([
        query(queries.plans), query(queries.nodes), query(queries.approvals('pending')),
        ...(code ? [query({ queryKey: ['plan', code], queryFn: () => api.get('/api/v1/plans/{id}', { params: { id: code } }) }), query({ queryKey: ['plan', code, 'revisions'], queryFn: () => api.get('/api/v1/plans/{id}/revisions', { params: { id: code } }) })] : []),
      ])
    }
    case 'tickets': return infinite(queries.tickets(text('status', 'open')))
    case 'orders': return Promise.all([
      infinite(queries.orders(text('status'), text('q'))),
      ...(selected ? [query({ queryKey: ['order', selected], queryFn: () => api.get('/api/v1/orders/{id}', { params: { id: selected } }) })] : []),
    ])
    case 'users': return Promise.all([
      infinite(queries.users(text('state'), text('q'))), query(queries.plans),
      ...(selected ? [query({ queryKey: ['user', selected], queryFn: () => api.get('/api/v1/users/{id}', { params: { id: selected } }) })] : []),
    ])
    case 'coupons': return Promise.all([query(get('/api/v1/coupons', ['coupons'])), query(queries.plans)])
    case 'rules': return Promise.all([query(get('/api/v1/rule-profiles', ['rule-profiles'])), query(get('/api/v1/rule-profiles/presets', ['rule-profiles', 'presets']))])
    case 'integrations': return Promise.all([query(get('/api/v1/webhooks', ['webhooks'])), query(get('/api/v1/automations', ['automations']))])
    case 'referrals': return Promise.all([query(get('/api/v1/referrals/settings', ['referral', 'rules'])), query(get('/api/v1/referrals', ['referrals', text('status')], { status: text('status') }))])
    case 'audit': {
      const search = text('q')
      const entry = text('entry')
      const result = text('result')
      const target = text('target')
      return infinite({
        queryKey: ['audit', search, entry, result, target],
        queryFn: ({ pageParam, signal }: { pageParam: number; signal: AbortSignal }) => api.get<List<Audit>>('/api/v1/audit', { query: { q: search, entry, result, target, cursor: pageParam || undefined, limit: 50 }, signal }),
        initialPageParam: 0,
        getNextPageParam: (last: List<Audit>) => last.next_cursor ?? undefined,
      })
    }
    case 'reports': {
      const days = Number(text('days', '30'))
      const tab = text('tab', 'revenue')
      if (tab === 'traffic') return query(get('/api/v1/reports/traffic', ['report', tab, days], { days }))
      if (tab === 'nodes') return query(get('/api/v1/reports/nodes', ['report', tab, days], { days }))
      return query(get('/api/v1/reports/revenue', ['report', 'revenue', days], { days }))
    }
    case 'approval': return query({ queryKey: ['approval', id], queryFn: () => api.get('/api/v1/approvals/{id}', { params: { id } }) })
    case 'node': return query({ queryKey: ['node', id], queryFn: () => api.get('/api/v1/nodes/{id}', { params: { id } }) })
    case 'ticket': return query({ queryKey: ['ticket', id], queryFn: () => api.get('/api/v1/tickets/{id}', { params: { id } }) })
    case 'account': return query(get('/api/v1/auth/tokens', ['tokens']))
    default: return Promise.resolve()
  }
}
