// How numbers, counts of people and ages read on the page.

// Counts go to five digits: "9,400".
export const num = (n: number) => n.toLocaleString('en-US')

// "1 person", "472 people".
export const people = (n: number) => (n === 1 ? '1 person' : `${num(n)} people`)

// Lengths are Unicode code points everywhere (docs/API.md), not UTF-16 units.
export const codePoints = (text: string) => [...text].length

// A duration token of tokens.css in milliseconds, 0 under reduced motion. The token is written
// 600ms, and the build's minifier turns that into .6s: never read one without its unit.
export function duration(token: string): number {
  const value = getComputedStyle(document.documentElement).getPropertyValue(token).trim()
  return parseFloat(value) * (value.endsWith('ms') ? 1 : 1000)
}

// A length of time in words: "9 seconds", "1 minute 12 seconds". Never less than a second.
export function lasting(seconds: number): string {
  const whole = Math.max(1, Math.round(seconds))
  const unit = (n: number, word: string) => `${num(n)} ${word}${n === 1 ? '' : 's'}`
  const minutes = Math.floor(whole / 60)
  return [minutes && unit(minutes, 'minute'), (whole % 60 || !minutes) && unit(whole % 60, 'second')].filter(Boolean).join(' ')
}

// When something happened, on the browser's clock: "14:02" today, "30 Nov, 14:02" on another day.
export function clock(iso: string, now = new Date()): string {
  const at = new Date(iso)
  const time = at.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })
  return at.toDateString() === now.toDateString() ? time : `${at.toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })}, ${time}`
}

const ago = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })

// A campaign's age in the list: "2 minutes ago", "1 hour ago", "yesterday", "2 days ago".
export function age(created: string, now = Date.now()): string {
  const seconds = Math.max(0, (now - Date.parse(created)) / 1000)
  if (seconds < 60) return 'just now'
  if (seconds < 3600) return ago.format(-Math.floor(seconds / 60), 'minute')
  if (seconds < 86400) return ago.format(-Math.floor(seconds / 3600), 'hour')
  return ago.format(-Math.floor(seconds / 86400), 'day')
}
