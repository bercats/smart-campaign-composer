import type { Campaign, Channel, ChannelDelivery, Delivery } from './api'
import { num } from './format'

// What the delivery screen says about a campaign, read from one snapshot (docs/API.md, Delivery).

// The marketer's "Waiting": not tried yet. A message that failed once is Retrying wherever it is.
export const waiting = (c: ChannelDelivery) => c.pending + c.sending

// The messages a channel was to send: all but the skipped.
export const toSend = (c: ChannelDelivery) => waiting(c) + c.retry + c.sent + c.failed

// "Finishing up" is a sending campaign with nothing Waiting on either channel: only retries are
// left, or nothing for the second the worker takes to complete it (docs/PLAN.md, item 13, cut 6).
export function phaseOf(status: Campaign['status'], delivery: Delivery): 'sending' | 'finishing' | 'completed' {
  if (status === 'completed') return 'completed'
  const { sms, email } = delivery.channels
  return waiting(sms) + waiting(email) ? 'sending' : 'finishing'
}

// Seconds until the slower channel is through. None when a channel has messages open and no
// rate to estimate from: the first snapshot after approval, and retries waiting on their backoff.
// None either until a channel has a second of sending behind it, `sent` at least its rate: in
// the first moments the rate is measured over a fraction of a second. A run of 8,002 messages
// that took 54 seconds opened with 4 sent at 13 a second, which read "5 minutes 24 seconds".
export function secondsLeft(delivery: Delivery): number | undefined {
  let left = 0
  for (const c of Object.values(delivery.channels)) {
    const open = waiting(c) + c.retry
    if (open && (!c.rate_per_second || c.sent < c.rate_per_second)) return undefined
    if (open) left = Math.max(left, open / c.rate_per_second)
  }
  return left ? Math.ceil(left) : undefined
}

// A part of a bar as a CSS width.
export const share = (n: number, of: number) => (of ? `${((n / of) * 100).toFixed(2)}%` : '0%')

// The words carry no number of tries, which is the worker's to change. A message that was given
// up on may still have reached the person: the provider can deliver it and lose every answer.
const why: Record<Delivery['failures'][number]['reason'], (channel: Channel) => string> = {
  rejected: (channel) => `the provider rejected the ${channel === 'sms' ? 'phone number' : 'email address'}`,
  gave_up: () => 'gave up after repeated tries; it may still have arrived',
  too_long: () => "too long for this person's name",
}

// One line of "Couldn't be sent": "3 emails", "the provider rejected the email address".
export function failureLine(failure: Delivery['failures'][number]): [count: string, reason: string] {
  const what = failure.channel === 'sms' ? 'SMS' : failure.count === 1 ? 'email' : 'emails'
  return [`${num(failure.count)} ${what}`, why[failure.reason](failure.channel)]
}
