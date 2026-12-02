import { expect, test } from 'vitest'
import { age, codePoints, people } from './format'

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
