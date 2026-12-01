import { expect, test, vi } from 'vitest'
import { generateContent, ndjson } from './api'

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
