export function shouldRetryQuery(count: number, error: unknown, isApiError: (error: unknown) => error is { status: number }): boolean
