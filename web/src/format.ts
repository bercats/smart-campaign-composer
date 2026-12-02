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

const ago = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })

// A campaign's age in the list: "2 minutes ago", "1 hour ago", "yesterday", "2 days ago".
export function age(created: string, now = Date.now()): string {
  const seconds = Math.max(0, (now - Date.parse(created)) / 1000)
  if (seconds < 60) return 'just now'
  if (seconds < 3600) return ago.format(-Math.floor(seconds / 60), 'minute')
  if (seconds < 86400) return ago.format(-Math.floor(seconds / 3600), 'hour')
  return ago.format(-Math.floor(seconds / 86400), 'day')
}
