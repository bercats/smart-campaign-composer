import { expect, test } from 'vitest'
import type { Campaign, Content } from './api'
import { stepOf, stepState } from './steps'

const content: Content = { sms: 's', email_subject: 'e', email_body: 'b' }
const states = (status: Campaign['status'], saved: Content | null, writing = false) => {
  const step = stepOf({ status, content: saved }, writing)
  return [step, ...[1, 2, 3].map((n) => stepState(n, step, status))]
}

test('the page is on the step the status dictates', () => {
  expect(states('draft', null)).toEqual([1, 'current', 'todo', 'todo'])
  expect(states('audience_ready', null)).toEqual([1, 'current', 'todo', 'todo'])
  expect(states('content_ready', content)).toEqual([2, 'done', 'current', 'todo'])
  expect(states('sending', content)).toEqual([3, 'done', 'done', 'current'])
  expect(states('completed', content)).toEqual([3, 'done', 'done', 'done'])
})

test('the tab that is writing the messages is on Messages before the status says so', () => {
  expect(states('audience_ready', null, true)).toEqual([2, 'done', 'current', 'todo'])
})

test('a cancelled campaign stops where it was', () => {
  expect(states('cancelled', null)).toEqual([1, 'stopped', 'todo', 'todo'])
  expect(states('cancelled', content)).toEqual([2, 'done', 'stopped', 'todo'])
})

test('nothing is marked while the campaign loads', () => {
  expect([1, 2, 3].map((n) => stepState(n, 0))).toEqual(['todo', 'todo', 'todo'])
})
