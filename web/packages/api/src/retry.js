/** Retry transient requests at most twice. */
export function shouldRetryQuery(count, error, isApiError) {
  return count < 2 && (!isApiError(error) || error.status >= 500)
}
