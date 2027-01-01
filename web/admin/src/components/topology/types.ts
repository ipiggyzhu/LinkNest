import type { NodeEntry } from '@linknest/api'

export type WireState = 'normal' | 'failed' | 'disabled'
export interface MachineLink {
  key: string
  front: string
  landing: string
  origin: 'managed' | 'adopted_manual'
  entries: { entry: NodeEntry; routeId: number }[]
  todayBytes: number
  state: WireState
}
