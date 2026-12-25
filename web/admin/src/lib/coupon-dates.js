/** Format an ISO timestamp as the date shown by a local HTML date input. */
export function couponDateInput(value) {
  if (!value) return ''
  const date = new Date(value)
  const part = (number) => String(number).padStart(2, '0')
  return `${date.getFullYear()}-${part(date.getMonth() + 1)}-${part(date.getDate())}`
}

/** Keep an unchanged timestamp, convert changed local dates, or clear explicitly. */
export function couponDateValue(input, original) {
  if (!input) return original ? null : undefined
  if (original && couponDateInput(original) === input) return original
  return new Date(`${input}T00:00:00`).toISOString()
}

export function couponDateFields(startInput, endInput, originalStart, originalEnd) {
  const fields = {}
  const start = couponDateValue(startInput, originalStart)
  const end = couponDateValue(endInput, originalEnd)
  if (start !== undefined) fields.starts_at = start
  if (end !== undefined) fields.ends_at = end
  return fields
}
