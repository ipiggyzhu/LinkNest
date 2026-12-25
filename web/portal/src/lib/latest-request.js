/**
 * Keeps asynchronous quote results in request order and clears stale UI state
 * before starting a replacement request.
 */
export function createLatestRequest({ request, start, success, failure }) {
  let generation = 0

  return {
    refresh: async (input) => {
      const current = ++generation
      start()
      try {
        const result = await request(input)
        if (current === generation) success(result)
        return current === generation
      } catch (error) {
        if (current === generation) failure(error)
        return false
      }
    },
    invalidate() {
      generation++
      start()
    },
  }
}
