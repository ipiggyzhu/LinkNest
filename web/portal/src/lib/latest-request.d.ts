export interface LatestRequestHandlers<Input, Output> {
  request(input: Input): Promise<Output>
  start(): void
  success(value: Output): void
  failure(error: unknown): void
}

export function createLatestRequest<Input, Output>(handlers: LatestRequestHandlers<Input, Output>): {
  refresh(input: Input): Promise<boolean>
  invalidate(): void
}
