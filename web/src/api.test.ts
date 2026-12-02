import { expect, test, vi } from 'vitest'
import { ApiError, cancelCampaign, followDelivery, generateContent, ndjson } from './api'

test('a delivery stream the browser gave up on is opened again, and a completed campaign ends it', () => {
  const opened: FakeSource[] = []
  class FakeSource {
    static CLOSED = 2
    readyState = 1
    onmessage = (_: { data: string }) => {}
    onerror = () => {}
    url: string
    constructor(url: string) {
      this.url = url
      opened.push(this)
    }
    close() {
      this.readyState = FakeSource.CLOSED
    }
  }
  vi.stubGlobal('EventSource', FakeSource)
  vi.useFakeTimers()
  const seen: string[] = []
  const stop = followDelivery('7', (snapshot) => seen.push(snapshot.status), () => seen.push('dropped'))

  opened[0].onmessage({ data: '{"status":"sending","completed_at":null,"delivery":null}' })
  opened[0].readyState = 0 // a dropped connection: the browser is reconnecting by itself
  opened[0].onerror()
  vi.advanceTimersByTime(10_000)
  expect(opened).toHaveLength(1)

  opened[0].readyState = FakeSource.CLOSED // a 502 from nginx: the browser gave up
  opened[0].onerror()
  vi.advanceTimersByTime(3000)
  expect(opened.map((source) => source.url)).toEqual(['/api/campaigns/7/events', '/api/campaigns/7/events'])

  opened[1].onmessage({ data: '{"status":"completed","completed_at":"2026-12-02T14:02:20Z","delivery":null}' })
  expect(opened[1].readyState).toBe(FakeSource.CLOSED) // or the browser would reconnect to a stream the server ended
  expect(seen).toEqual(['sending', 'dropped', 'dropped', 'completed'])

  // Stopping also calls off a reconnect that is waiting.
  opened[1].onerror()
  stop()
  vi.advanceTimersByTime(10_000)
  expect(opened).toHaveLength(2)
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

test('a failed call is an ApiError with the envelope, or without one when the answer is not the api’s', async () => {
  const answers = [
    new Response('{"error":{"code":"wrong_status","message":"The campaign changed.","problems":[]},"campaign":{"id":7,"status":"sending"}}', { status: 409 }),
    new Response('<html>502 Bad Gateway</html>', { status: 502, statusText: 'Bad Gateway' }), // nginx, while the api is down
  ]
  vi.stubGlobal('fetch', async () => answers.shift())

  const conflict = await cancelCampaign('7').catch((e) => e)
  const down = await cancelCampaign('7').catch((e) => e)
  vi.unstubAllGlobals()

  expect(conflict).toBeInstanceOf(ApiError)
  expect(conflict).toMatchObject({ status: 409, code: 'wrong_status', message: 'The campaign changed.', campaign: { id: 7, status: 'sending' } })
  expect(down).toMatchObject({ status: 502, code: 'internal', message: '502 Bad Gateway', problems: [], campaign: null })
})

test('generateContent sends the version the page shows', async () => {
  const fetch = vi.fn(async (_url: string, _init: RequestInit) => new Response('{"type":"attempt","attempt":1,"max_attempts":3}\n'))
  vi.stubGlobal('fetch', fetch)

  const events = []
  for await (const event of generateContent('7', 3)) events.push(event)
  vi.unstubAllGlobals()

  expect(fetch.mock.calls[0][0]).toBe('/api/campaigns/7/content')
  expect(fetch.mock.calls[0][1]).toMatchObject({ method: 'POST', body: '{"content_version":3}' })
  expect(events).toEqual([{ type: 'attempt', attempt: 1, max_attempts: 3 }])
})

test('ndjson yields whole values when the stream cuts a multi-byte letter and a line', async () => {
  const bytes = new TextEncoder().encode('{"text":"ş"}\n{"text":"ok"}\n')
  const insideLetter = bytes.indexOf(0xc5) + 1 // ş is the two bytes c5 9f
  const insideSecondLine = insideLetter + 6
  const body = new ReadableStream<Uint8Array>({
    start(controller) {
      controller.enqueue(bytes.slice(0, insideLetter))
      controller.enqueue(bytes.slice(insideLetter, insideSecondLine))
      controller.enqueue(bytes.slice(insideSecondLine))
      controller.close()
    },
  })

  const values = []
  for await (const value of ndjson<{ text: string }>(body)) values.push(value)

  expect(values).toEqual([{ text: 'ş' }, { text: 'ok' }])
})
