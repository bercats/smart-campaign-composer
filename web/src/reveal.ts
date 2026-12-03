import type { Content } from './api'

// The one variable the server replaces (internal/content): this exact text and no other.
export const variable = '{{first_name}}'

export const fields = ['sms', 'email_subject', 'email_body'] as const

export const empty = (): Content => ({ sms: '', email_subject: '', email_body: '' })

// A text as the pieces a preview shows: the sample person's first name where the variable
// stands, marked so the page can tint it. Without a name the variable is shown as written,
// as the server's email preview does.
export function pieces(text: string, name: string | undefined): { text: string; name: boolean }[] {
  if (!name) return [{ text, name: false }]
  return text
    .split(variable)
    .flatMap((part, i) => [...(i ? [{ text: name, name: true }] : []), { text: part, name: false }])
    .filter((piece) => piece.text)
}

// How much of a streamed text can be shown: all of it, less a variable that has only half
// arrived. A delta can end inside {{first_name}}, and its braces must never be on screen.
export function settled(text: string): string {
  const open = text.lastIndexOf('{{')
  if (open >= 0 && !text.includes('}}', open)) return text.slice(0, open)
  return text.endsWith('{') ? text.slice(0, -1) : text
}

// Whether text that arrived is still to come onto the screen. A stream ends before its reveal
// does, and the page waits for this to turn false. Half a variable never comes, so it does not count.
export const behind = (shown: Content, arrived: Content) => fields.some((field) => shown[field] !== settled(arrived[field]))

// One step of the paced reveal: `budget` more characters of what has arrived, spent on the
// fields in the order Claude writes them, so a field starts when the one before it is all on
// screen. A variable comes out whole, and so does a letter that is two UTF-16 units.
export function advance(shown: Content, arrived: Content, budget: number): Content {
  const next = { ...shown }
  for (const field of fields) {
    if (budget <= 0) break
    const full = settled(arrived[field])
    let end = Math.min(full.length, next[field].length + budget)
    const open = full.lastIndexOf('{{', end - 1)
    const close = open < 0 ? -1 : full.indexOf('}}', open)
    if (close >= 0 && end < close + 2) end = close + 2
    const last = full.charCodeAt(end - 1)
    if (end < full.length && last >= 0xd800 && last <= 0xdbff) end++
    budget -= end - next[field].length
    next[field] = full.slice(0, end)
  }
  return next
}
