import type { Campaign } from './api'

// The step a campaign's page is on: 1 Audience, 2 Messages, 3 Delivery (docs/API.md, state
// table). `writing` is the one exception the contract allows: the tab that started a generation
// is on Messages before the status says so. A cancelled campaign stays where it stopped.
export function stepOf(campaign: Pick<Campaign, 'status' | 'content'>, writing: boolean): 1 | 2 | 3 {
  if (campaign.status === 'sending' || campaign.status === 'completed') return 3
  if (campaign.status === 'content_ready' || writing) return 2
  return campaign.status === 'cancelled' && campaign.content ? 2 : 1
}

// What the stepper says about step n, for a page on `step` (0 while the campaign loads).
export const stepWords = { done: 'Done', current: 'Current', todo: 'Not started', stopped: 'Stopped here' }

export function stepState(n: number, step: number, status?: Campaign['status']): keyof typeof stepWords {
  if (status === 'completed' || n < step) return 'done'
  if (n > step) return 'todo'
  return status === 'cancelled' ? 'stopped' : 'current'
}
