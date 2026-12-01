// Client for the API. The shapes are those of docs/API.md, as far as the backend has them.

export interface Content {
  sms: string
  email_subject: string
  email_body: string
}

export interface Rule {
  conditions: { text: string }[] // the page renders only the text
  unmapped: string[]
}

export interface Reach {
  reachable: number
  no_consent: number
}

export interface Audience {
  matched: number
  sms: Reach
  email: Reach
  sample: { first_name: string; city: string; sms_consent: boolean; email_consent: boolean }[]
}

export interface Campaign {
  id: number
  brief: string
  status: 'draft' | 'audience_ready' | 'content_ready' | 'sending' | 'completed' | 'cancelled'
  rule: Rule | null
  audience: Audience | null // null when rule is
  content: Content | null
  content_version: number
  created_at: string
  approved_at: string | null
}

export type Summary = Pick<Campaign, 'id' | 'brief' | 'status' | 'created_at'>

export interface Snapshot {
  status: Campaign['status']
  counts: Record<string, Record<string, number>> // counts[channel][status]
}

export interface Problem {
  message: string // the page shows only the message
}

// The five events of the content stream (docs/API.md).
export type ContentEvent =
  | { type: 'attempt'; attempt: number; max_attempts: number }
  | { type: 'delta'; field: keyof Content; text: string }
  | { type: 'invalid'; attempt: number; problems: Problem[] }
  | { type: 'validated'; campaign: Campaign }
  | { type: 'failed'; code: string; message: string; problems: Problem[]; draft: Content | null; campaign: Campaign | null }

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch('/api' + path, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!res.ok) throw new Error(await errorMessage(res))
  return res.json()
}

async function errorMessage(res: Response): Promise<string> {
  const error = (await res.json().catch(() => null))?.error
  if (!error) return `${res.status} ${res.statusText}`
  // A 422 says why in its problems.
  return [error.message, ...error.problems.map((p: Problem) => p.message)].join(' ')
}

export const listCampaigns = () => call<Summary[]>('GET', '/campaigns')
export const getCampaign = (id: string) => call<Campaign>('GET', `/campaigns/${id}`)
export const createCampaign = (brief: string) => call<Campaign>('POST', '/campaigns', { brief })
export const deriveAudience = (id: string | number) => call<Campaign>('POST', `/campaigns/${id}/audience`)
// content_version is the version the page shows: what is approved is what was previewed.
export const approve = (id: string, content_version: number) =>
  call<Campaign>('POST', `/campaigns/${id}/approve`, { content_version })
export const eventsURL = (id: string) => `/api/campaigns/${id}/events`

// Generation is a POST read as a stream, never an EventSource: a reconnect must not start a second generation.
// content_version is the version the page shows: the server refuses to write over copy it has not shown.
export async function* generateContent(id: string, content_version: number): AsyncGenerator<ContentEvent> {
  const res = await fetch(`/api/campaigns/${id}/content`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ content_version }),
  })
  if (!res.ok || !res.body) throw new Error(await errorMessage(res))
  yield* ndjson<ContentEvent>(res.body)
}

// Yields one parsed value per complete line. The network can cut a line, or a multi-byte letter, anywhere.
export async function* ndjson<T>(body: ReadableStream<Uint8Array>): AsyncGenerator<T> {
  const reader = body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  for (;;) {
    const { done, value } = await reader.read()
    if (done) return
    buffer += decoder.decode(value, { stream: true })
    const lines = buffer.split('\n')
    buffer = lines.pop()!
    for (const line of lines) if (line) yield JSON.parse(line) as T
  }
}
