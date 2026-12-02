import { expect, test } from 'vitest'
import { age, clock, codePoints, lasting, people } from './format'

test('a length of time reads in seconds, then in minutes and seconds', () => {
  expect(lasting(0.2)).toBe('1 second') // "took 0 seconds" says nothing
  expect(lasting(9)).toBe('9 seconds')
  expect(lasting(52.6)).toBe('53 seconds')
  expect(lasting(60)).toBe('1 minute')
  expect(lasting(72)).toBe('1 minute 12 seconds')
  expect(lasting(121)).toBe('2 minutes 1 second')
})

test('a time of day carries its date when it is not today’s', () => {
  // Built from local parts, so the test holds in any time zone.
  const now = new Date(2026, 11, 2, 16, 30)
  expect(clock(new Date(2026, 11, 2, 14, 2).toISOString(), now)).toBe('14:02')
  expect(clock(new Date(2026, 10, 30, 9, 5).toISOString(), now)).toBe('30 Nov, 09:05')
})

test('age reads as the list shows it', () => {
  const now = Date.parse('2026-12-02T12:00:00Z')
  const at = (iso: string) => age(iso, now)

  expect(at('2026-12-02T11:59:30Z')).toBe('just now')
  expect(at('2026-12-02T11:58:00Z')).toBe('2 minutes ago')
  expect(at('2026-12-02T10:59:00Z')).toBe('1 hour ago')
  expect(at('2026-12-01T11:00:00Z')).toBe('yesterday')
  expect(at('2026-11-30T11:00:00Z')).toBe('2 days ago')
  expect(at('2026-12-02T12:00:05Z')).toBe('just now') // the server's clock is ahead of the browser's
})

test('people and codePoints count as the contract does', () => {
  expect(people(1)).toBe('1 person')
  expect(people(9400)).toBe('9,400 people')
  expect(codePoints('İ😀')).toBe(2) // the emoji is two UTF-16 units
})
