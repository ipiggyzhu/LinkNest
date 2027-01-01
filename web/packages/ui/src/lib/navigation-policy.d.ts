export interface NavigationDevice {
  connection?: { saveData?: boolean; effectiveType?: string }
  deviceMemory?: number
  hardwareConcurrency?: number
}
export function navigationPolicy(device?: NavigationDevice): {
  idle: boolean
  secondary: boolean
  hover: boolean
  cacheSize: number
}
