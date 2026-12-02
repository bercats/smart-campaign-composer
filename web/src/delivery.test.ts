import { expect, test } from 'vitest'
import type { ChannelDelivery, Delivery } from './api'
import { failureLine, phaseOf, secondsLeft, share, toSend, waiting } from './delivery'

const channel = (counts: Partial<ChannelDelivery>): ChannelDelivery => ({ pending: 0, sending: 0, retry: 0, sent: 0, failed: 0, skipped: 0, rate_per_second: 0, ...counts })
const delivery = (sms: Partial<ChannelDelivery>, email: Partial<ChannelDelivery>): Delivery => ({
  total: 0,
  sent: 0,
  failed: 0,
  channels: { sms: channel(sms), email: channel(email) },
  failures: [],
})

// The sample of docs/API.md: D2.
const d2 = delivery(
  { pending: 200, sending: 19, retry: 4, sent: 156, failed: 1, skipped: 92, rate_per_second: 98 },
  { pending: 223, sending: 20, retry: 2, sent: 156, failed: 0, skipped: 71, rate_per_second: 99 },
)

test('Waiting is pending and sending; a channel was to send everything but the skipped', () => {
  expect(waiting(d2.channels.sms)).toBe(219)
  expect(toSend(d2.channels.sms)).toBe(380)
  expect(toSend(d2.channels.email)).toBe(401)
})

test('"Finishing up" is a sending campaign with nothing Waiting on either channel', () => {
  expect(phaseOf('sending', d2)).toBe('sending')
  expect(phaseOf('sending', delivery({ pending: 380 }, { pending: 401 }))).toBe('sending') // D1
  expect(phaseOf('sending', delivery({ retry: 2, sent: 377 }, { sending: 1, sent: 400 }))).toBe('sending') // one first attempt is still out
  expect(phaseOf('sending', delivery({ retry: 2, sent: 377, rate_per_second: 51 }, { retry: 2, sent: 396 }))).toBe('finishing') // D3, whatever the rate
  expect(phaseOf('sending', delivery({ sent: 380 }, { sent: 401 }))).toBe('finishing') // the second before the worker completes it
  expect(phaseOf('completed', delivery({ sent: 380 }, { sent: 401 }))).toBe('completed')
})

test('time left is the slower channel’s, and none without a rate to estimate from', () => {
  expect(secondsLeft(d2)).toBe(3) // 223 / 98 and 245 / 99, the larger, rounded up
  expect(secondsLeft(delivery({ pending: 4000, sent: 500, rate_per_second: 90 }, { pending: 10, sent: 500, rate_per_second: 90 }))).toBe(45)
  expect(secondsLeft(delivery({ pending: 380 }, { pending: 401 }))).toBeUndefined() // D1: nothing sent yet
  expect(secondsLeft(delivery({ pending: 50, sent: 500, rate_per_second: 90 }, { retry: 2, sent: 500 }))).toBeUndefined() // email's retries wait on their backoff
  expect(secondsLeft(delivery({ sent: 380 }, { pending: 90, sent: 300, rate_per_second: 90 }))).toBe(1) // a channel that is through does not need a rate
  expect(secondsLeft(delivery({ sent: 380 }, { sent: 401 }))).toBeUndefined() // nothing left
})

test('no time left until a channel has a second of sending behind it', () => {
  // The first two snapshots of a real run of 8,002 messages that took 54 seconds.
  const opening = delivery({ pending: 3794, sent: 4, rate_per_second: 13 }, { pending: 4200, sent: 4, rate_per_second: 13 })
  const aSecondIn = delivery({ pending: 3696, retry: 9, sent: 92, failed: 1, rate_per_second: 70 }, { pending: 4102, retry: 11, sent: 90, failed: 1, rate_per_second: 69 })
  expect(secondsLeft(opening)).toBeUndefined() // it would read 324 seconds
  expect(secondsLeft(aSecondIn)).toBe(60)
})

test('a part of a bar is a width, and an empty channel has none', () => {
  expect(share(156, 380)).toBe('41.05%')
  expect(share(380, 380)).toBe('100.00%')
  expect(share(0, 0)).toBe('0%')
})

test('"Couldn’t be sent" says how many of what, and why, with no number of tries', () => {
  expect(failureLine({ channel: 'sms', reason: 'rejected', count: 1 })).toEqual(['1 SMS', 'the provider rejected the phone number'])
  expect(failureLine({ channel: 'sms', reason: 'rejected', count: 2 })).toEqual(['2 SMS', 'the provider rejected the phone number'])
  expect(failureLine({ channel: 'email', reason: 'rejected', count: 3 })).toEqual(['3 emails', 'the provider rejected the email address'])
  expect(failureLine({ channel: 'email', reason: 'too_long', count: 1 })).toEqual(['1 email', "too long for this person's name"])
  const [, gaveUp] = failureLine({ channel: 'email', reason: 'gave_up', count: 1200 })
  expect(gaveUp).toBe('gave up after repeated tries; it may still have arrived')
  expect(gaveUp).not.toMatch(/\d/)
  expect(failureLine({ channel: 'email', reason: 'gave_up', count: 1200 })[0]).toBe('1,200 emails')
})
