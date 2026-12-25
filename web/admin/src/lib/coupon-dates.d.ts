export function couponDateInput(value: string | Date | null | undefined): string
export function couponDateValue(input: string, original: string | Date | null | undefined): string | null | undefined
export function couponDateFields(
  startInput: string,
  endInput: string,
  originalStart: string | Date | null | undefined,
  originalEnd: string | Date | null | undefined,
): { starts_at?: string | null; ends_at?: string | null }
