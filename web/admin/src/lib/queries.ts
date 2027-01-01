import { infiniteQueryOptions } from '@tanstack/vue-query'
import { api, type ApprovalItem, type DiscoveredLinksResponse, type List, type Node, type Machine, type Plan, type RelayRoute, type Status, type Ticket, type Order, type User, type PathOf } from '@linknest/api'

function get<Data>(path: PathOf<'get'>, queryKey: readonly unknown[], query?: Record<string, string | number | undefined>) {
  return { queryKey, queryFn: ({ signal }: { signal: AbortSignal }) => api.get<Data>(path, { query, signal }) }
}

export const adminQueries = {
  status: get<Status>('/api/v1/status', ['status']),
  nodes: get<List<Node>>('/api/v1/nodes', ['nodes']),
  machines: get<List<Machine>>('/api/v1/machines', ['machines']),
  discoveredLinks: get<DiscoveredLinksResponse>('/api/v1/discovered-links', ['discovered-links']),
  plans: get<List<Plan>>('/api/v1/plans', ['plans']),
  routes: get<List<RelayRoute>>('/api/v1/routes', ['routes']),
  approvals: (status: string) => get<List<ApprovalItem>>('/api/v1/approvals', ['approvals', status], { status, limit: 100 }),
  tickets: (status: string) => infiniteQueryOptions({
    queryKey: ['tickets', status],
    queryFn: ({ pageParam, signal }) => api.get<List<Ticket>>('/api/v1/tickets', {
      query: { status: status === 'needs_human' ? undefined : status, needs_human: status === 'needs_human' ? 'true' : undefined, cursor: pageParam || undefined }, signal,
    }),
    initialPageParam: 0,
    getNextPageParam: (last) => last.next_cursor ?? undefined,
  }),
  orders: (status: string, search: string) => infiniteQueryOptions({
    queryKey: ['orders', status, search],
    queryFn: ({ pageParam, signal }) => api.get<List<Order>>('/api/v1/orders', { query: { status, q: search, cursor: pageParam || undefined, limit: 50 }, signal }),
    initialPageParam: 0,
    getNextPageParam: (last) => last.next_cursor ?? undefined,
  }),
  users: (state: string, search: string) => infiniteQueryOptions({
    queryKey: ['users', state, search],
    queryFn: ({ pageParam, signal }) => api.get<List<User>>('/api/v1/users', {
      query: { state: state === 'expiring' ? 'active' : state, expiring_within_days: state === 'expiring' ? 7 : undefined, q: search, cursor: pageParam || undefined, limit: 50 }, signal,
    }),
    initialPageParam: 0,
    getNextPageParam: (last) => last.next_cursor ?? undefined,
  }),
}

export { get as adminGetQuery }
