// Client for the API, written from docs/API.md. A shape that changes there changes here.

export type Status = 'draft' | 'audience_ready' | 'content_ready' | 'sending' | 'completed' | 'cancelled'
export type Channel = 'sms' | 'email'

export interface Content {
  sms: string
  email_subject: string
  email_body: string
}

export interface Rule {
  // field, op, value and within_days are the stored rule. The UI renders only text.
  conditions: { field: string; op: string; value: string | string[] | null; within_days: number | null; text: string }[]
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

export interface Length {
  length: number
  limit: number
}

export interface ChannelDelivery {
  pending: number
  sending: number
  retry: number
  sent: number
  failed: number
  skipped: number
  rate_per_second: number
}

export interface Delivery {
  total: number
  sent: number
  failed: number
  channels: Record<Channel, ChannelDelivery>
  failures: { channel: Channel; reason: 'rejected' | 'gave_up' | 'too_long'; count: number }[]
}

export interface Campaign {
  id: number
  brief: string
  status: Status
  created_at: string
  approved_at: string | null
  completed_at: string | null
  generating: boolean
  rule: Rule | null
  audience: Audience | null // null when rule is
  content: Content | null
  content_version: number
  lengths: { sms: Length; email_subject: Length } | null // null when content is
  delivery: Delivery | null // null before approval
}

export interface Summary {
  id: number
  brief: string
  status: Status
  created_at: string
  delivery: Pick<Delivery, 'total' | 'sent' | 'failed'> | null
}

export interface Problem {
  field: 'brief' | 'note' | keyof Content | 'content_version' | null
  code: string
  message: string // shown to the marketer as it is
  limit: number | null
  actual: number | null
}

export interface Health {
  status: 'ok' | 'unavailable'
  llm: 'claude' | 'fake'
  scenarios: { label: string; brief: string }[]
}

// One delivery event: three fields of the campaign under the same names, so it merges into it.
export type Snapshot = Pick<Campaign, 'status' | 'completed_at' | 'delivery'>

// The five events of the content stream.
export type ContentEvent =
  | { type: 'attempt'; attempt: number; max_attempts: number }
  | { type: 'delta'; field: keyof Content; text: string }
  | { type: 'invalid'; attempt: number; problems: Problem[] }
  | { type: 'validated'; campaign: Campaign }
  | { type: 'failed'; code: string; message: string; problems: Problem[]; draft: Content | null; campaign: Campaign | null }

// An answer that is not 2xx, as its error envelope. `campaign` is the current state on a 409.
export class ApiError extends Error {
  status: number
  code: string
  problems: Problem[]
  campaign: Campaign | null

  constructor(status: number, code: string, message: string, problems: Problem[], campaign: Campaign | null) {
    super(message)
    this.status = status
    this.code = code
    this.problems = problems
    this.campaign = campaign
  }
}

async function apiError(res: Response): Promise<ApiError> {
  // No envelope when the answer is not the api's: nginx answers 502 in HTML while the api is down.
  const body = await res.json().catch(() => null)
  const error = body?.error
  return new ApiError(res.status, error?.code ?? 'internal', error?.message ?? `${res.status} ${res.statusText}`, error?.problems ?? [], body?.campaign ?? null)
}

function send(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<Response> {
  return fetch('/api' + path, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
    signal,
  })
}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await send(method, path, body)
  if (!res.ok) throw await apiError(res)
  return res.json()
}

export const getHealth = () => call<Health>('GET', '/health')
export const listCampaigns = () => call<Summary[]>('GET', '/campaigns')
export const getCampaign = (id: string) => call<Campaign>('GET', `/campaigns/${id}`)
export const createCampaign = (brief: string) => call<Campaign>('POST', '/campaigns', { brief })
// With a brief, the brief is replaced first. On any error nothing is saved.
export const deriveAudience = (id: string, brief?: string) =>
  call<Campaign>('POST', `/campaigns/${id}/audience`, brief === undefined ? undefined : { brief })
// content_version is the version the page shows: what is approved is what was previewed.
export const approve = (id: string, content_version: number) =>
  call<Campaign>('POST', `/campaigns/${id}/approve`, { content_version })
export const cancelCampaign = (id: string) => call<Campaign>('POST', `/campaigns/${id}/cancel`)
// What the server thinks of edited texts, with its lengths. Nothing is saved.
export const checkContent = (id: string, content: Content) =>
  call<{ problems: Problem[]; lengths: NonNullable<Campaign['lengths']> }>('POST', `/campaigns/${id}/content/check`, content)
// content_version is the version the editor started from. On 422 nothing is saved.
export const saveContent = (id: string, content_version: number, content: Content) =>
  call<Campaign>('PUT', `/campaigns/${id}/content`, { content_version, ...content })
// The saved email in the layout, for the first person of the sample: the worker's bytes.
export const emailPreviewURL = (id: string) => `/api/campaigns/${id}/email-preview`

// Generation is a POST read as a stream, never an EventSource: a reconnect must not start a second generation.
// content_version is the version the page shows: the server refuses to write over copy it has not shown.
// Aborting the signal is the Stop button: the server stops and saves nothing.
// A stream that ends without a `validated` or a `failed` event means the connection was lost.
export async function* generateContent(
  id: string,
  content_version: number,
  note?: string,
  signal?: AbortSignal,
): AsyncGenerator<ContentEvent> {
  const res = await send('POST', `/campaigns/${id}/content`, { content_version, note }, signal)
  if (!res.ok || !res.body) throw await apiError(res)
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

// Live delivery snapshots, one at once and then one a second while the campaign is sending.
// The server ends the stream after a snapshot whose status is not `sending`; closing here too
// keeps the browser from reconnecting to it. Returns the function that stops following.
// `onDrop` says the stream is away; the next snapshot says it is back. Snapshots are stateless,
// so a new stream needs no replay.
export function followDelivery(id: string, onSnapshot: (snapshot: Snapshot) => void, onDrop: () => void): () => void {
  let source: EventSource
  let again: ReturnType<typeof setTimeout> | undefined
  const connect = () => {
    source = new EventSource(`/api/campaigns/${id}/events`)
    source.onmessage = (e) => {
      const snapshot: Snapshot = JSON.parse(e.data)
      onSnapshot(snapshot)
      if (snapshot.status !== 'sending') source.close()
    }
    source.onerror = () => {
      onDrop()
      // After a dropped connection the browser reconnects by itself. After an answer that is
      // not a 200, nginx's 502 while the api restarts, it gives up for good: open a new one,
      // after the pause a browser takes before its own reconnect.
      if (source.readyState === EventSource.CLOSED) again = setTimeout(connect, 3000)
    }
  }
  connect()
  return () => {
    clearTimeout(again)
    source.close()
  }
}
