import assert from 'node:assert/strict'
import test from 'node:test'
import { createLatestRequest } from './latest-request.js'

test('clears the previous quote immediately and stores the current response', async () => {
  const states = []
  const refresh = createLatestRequest({
    request: async (input) => ({ input, total: 2500 }),
    start: () => states.push('pending'),
    success: (value) => states.push(value),
    failure: (error) => states.push(error),
  })

  await refresh.refresh({ plan: 'new-plan' })

  assert.deepEqual(states, ['pending', { input: { plan: 'new-plan' }, total: 2500 }])
})

test('ignores an older response that arrives after a newer quote', async () => {
  const responses = new Map()
  const states = []
  const refresh = createLatestRequest({
    request: (input) => new Promise((resolve) => responses.set(input.plan, resolve)),
    start: () => states.push('pending'),
    success: (value) => states.push(value.plan),
    failure: (error) => states.push(error),
  })

  const oldRequest = refresh.refresh({ plan: 'old' })
  const newRequest = refresh.refresh({ plan: 'new' })
  responses.get('new')({ plan: 'new' })
  await newRequest
  responses.get('old')({ plan: 'old' })
  await oldRequest

  assert.deepEqual(states, ['pending', 'pending', 'new'])
})

test('reports only the latest request error', async () => {
  const responses = new Map()
  const errors = []
  const refresh = createLatestRequest({
    request: (input) => new Promise((resolve, reject) => responses.set(input.plan, { resolve, reject })),
    start: () => {},
    success: () => {},
    failure: (error) => errors.push(error.message),
  })

  const oldRequest = refresh.refresh({ plan: 'old' })
  const newRequest = refresh.refresh({ plan: 'new' })
  responses.get('old').reject(new Error('stale failure'))
  responses.get('new').reject(new Error('current failure'))
  await Promise.all([oldRequest, newRequest])

  assert.deepEqual(errors, ['current failure'])
})

test('invalidating a quote prevents an in-flight result from restoring it', async () => {
  let resolve
  const states = []
  const refresh = createLatestRequest({
    request: () => new Promise((done) => { resolve = done }),
    start: () => states.push('pending'),
    success: (value) => states.push(value),
    failure: (error) => states.push(error),
  })

  const request = refresh.refresh({ plan: 'old' })
  refresh.invalidate()
  resolve({ plan: 'old' })
  await request

  assert.deepEqual(states, ['pending', 'pending'])
})
