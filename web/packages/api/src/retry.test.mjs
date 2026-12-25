import assert from 'node:assert/strict'
import test from 'node:test'
import { shouldRetryQuery } from './retry.js'

class ApiError extends Error {
  constructor(status) {
    super(`HTTP ${status}`)
    this.status = status
  }
}

const isApiError = (error) => error instanceof ApiError

test('bounds retries for network errors at the retry limit', () => {
  const networkError = new TypeError('Failed to fetch')
  assert.equal(shouldRetryQuery(0, networkError, isApiError), true)
  assert.equal(shouldRetryQuery(1, networkError, isApiError), true)
  assert.equal(shouldRetryQuery(2, networkError, isApiError), false)
  assert.equal(shouldRetryQuery(1_000_000, networkError, isApiError), false)
})

test('retries server errors but does not retry client errors', () => {
  assert.equal(shouldRetryQuery(0, new ApiError(500), isApiError), true)
  assert.equal(shouldRetryQuery(1, new ApiError(503), isApiError), true)
  assert.equal(shouldRetryQuery(2, new ApiError(500), isApiError), false)
  assert.equal(shouldRetryQuery(0, new ApiError(401), isApiError), false)
  assert.equal(shouldRetryQuery(0, new ApiError(422), isApiError), false)
})
