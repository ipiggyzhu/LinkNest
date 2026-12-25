import assert from 'node:assert/strict'
import test from 'node:test'
import { couponDateFields, couponDateInput, couponDateValue } from './coupon-dates.js'

test('keeps original time when the date input is unchanged', () => {
  const original = '2026-12-24T01:30:00.000Z'
  const input = couponDateInput(original)
  assert.equal(couponDateValue(input, original), original)
})

test('turns a changed local calendar date into a timestamp', () => {
  const actual = couponDateValue('2026-12-25', '2026-12-24T01:30:00.000Z')
  assert.equal(actual, new Date('2026-12-25T00:00:00').toISOString())
})

test('returns null to clear an existing date and undefined for an unset date', () => {
  assert.equal(couponDateValue('', '2026-12-24T01:30:00.000Z'), null)
  assert.equal(couponDateValue('', null), undefined)
})

test('empty and null timestamps produce an empty date input', () => {
  assert.equal(couponDateInput(null), '')
  assert.equal(couponDateInput(''), '')
})

test('patch fields preserve unchanged timestamps and send null only for cleared existing dates', () => {
  const start = '2026-12-24T01:30:00.000Z'
  const end = '2027-01-10T20:00:00.000Z'
  assert.deepEqual(couponDateFields(couponDateInput(start), couponDateInput(end), start, end), { starts_at: start, ends_at: end })
  assert.deepEqual(couponDateFields('', '', start, end), { starts_at: null, ends_at: null })
  assert.deepEqual(couponDateFields('', '', null, null), {})
})
