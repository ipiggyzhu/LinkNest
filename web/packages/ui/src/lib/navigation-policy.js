export function navigationPolicy(device = {}) {
  const connection = device.connection
  const limited = !!connection?.saveData || /(^|-)2g$/.test(connection?.effectiveType ?? '')
  const small = (device.deviceMemory ?? 8) <= 2 || (device.hardwareConcurrency ?? 8) <= 2
  return {
    idle: !limited && !small,
    secondary: !limited && !small && connection?.effectiveType !== '3g',
    hover: !limited && !small,
    cacheSize: small ? 4 : 8,
  }
}
