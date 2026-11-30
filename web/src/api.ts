// Client for the skeleton API. The shapes follow the Go structs until docs/API.md fixes them.

export interface Content {
  sms: string
  email_subject: string
  email_body: string
}

export interface Campaign {
  id: number
  brief: string
  status: 'draft' | 'audience_ready' | 'content_ready' | 'sending' | 'completed'
  audience_count: number | null
  content: Content | null
  created_at: string
}

export interface Snapshot {
  status: Campaign['status']
  counts: Record<string, Record<string, number>> // counts[channel][status]
}

export type ContentEvent =
  | { type: 'delta'; field: keyof Content; text: string }
  | { type: 'failed'; error: string }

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
  const body = await res.json().catch(() => null)
  return body?.error?.message ?? `${res.status} ${res.statusText}`
}

export const listCampaigns = () => call<Campaign[]>('GET', '/campaigns')
export const getCampaign = (id: string) => call<Campaign>('GET', `/campaigns/${id}`)
export const createCampaign = (brief: string) => call<Campaign>('POST', '/campaigns', { brief })
export const deriveAudience = (id: string | number) => call<Campaign>('POST', `/campaigns/${id}/audience`)
export const approve = (id: string) => call<Campaign>('POST', `/campaigns/${id}/approve`)
export const eventsURL = (id: string) => `/api/campaigns/${id}/events`

// Generation is a POST read as a stream, never an EventSource: a reconnect must not start a second generation.
export async function* generateContent(id: string): AsyncGenerator<ContentEvent> {
  const res = await fetch(`/api/campaigns/${id}/content`, { method: 'POST' })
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
