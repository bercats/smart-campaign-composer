import { expect, test } from 'vitest'
import { ndjson } from './api'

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
