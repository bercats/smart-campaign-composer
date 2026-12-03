import { expect, test } from 'vitest'
import { advance, behind, empty, pieces, settled } from './reveal'

test('a preview shows the sample name where the variable stands, and the variable when there is no name', () => {
  expect(pieces('Merhaba {{first_name}}, {{first_name}}!', 'Ayşe')).toEqual([
    { text: 'Merhaba ', name: false },
    { text: 'Ayşe', name: true },
    { text: ', ', name: false },
    { text: 'Ayşe', name: true },
    { text: '!', name: false },
  ])
  expect(pieces('{{first_name}}', 'Ayşe')).toEqual([{ text: 'Ayşe', name: true }])
  expect(pieces('Merhaba {{first_name}}', undefined)).toEqual([{ text: 'Merhaba {{first_name}}', name: false }])
  // Only the exact text is the variable, as on the server.
  expect(pieces('{{ first_name }} {{last_name}}', 'Ayşe')).toEqual([{ text: '{{ first_name }} {{last_name}}', name: false }])
})

test('a variable that has half arrived is held back', () => {
  expect(settled('Merhaba {{fi')).toBe('Merhaba ')
  expect(settled('Merhaba {')).toBe('Merhaba ')
  expect(settled('Merhaba {{first_name}')).toBe('Merhaba ')
  expect(settled('Merhaba {{first_name}}')).toBe('Merhaba {{first_name}}')
  expect(settled('{{first_name}}, sepetin {{')).toBe('{{first_name}}, sepetin ')
  expect(settled('%30 indirim')).toBe('%30 indirim')
})

test('the reveal spends its characters on the fields in order and never cuts a variable or a letter', () => {
  const arrived = { sms: 'Selam {{first_name}}!', email_subject: 'İndirim 🎉 var', email_body: 'Merhaba {{fi' }
  let shown = advance(empty(), arrived, 4)
  expect(shown).toEqual({ sms: 'Sela', email_subject: '', email_body: '' })
  // The step that reaches the variable takes all of it.
  shown = advance(shown, arrived, 3)
  expect(shown.sms).toBe('Selam {{first_name}}')
  // What is left over goes to the next field, and stops after the whole emoji.
  shown = advance(shown, arrived, 10)
  expect(shown).toEqual({ sms: 'Selam {{first_name}}!', email_subject: 'İndirim 🎉', email_body: '' })
  // The body's half variable is not there to show yet.
  shown = advance(shown, arrived, 100)
  expect(shown).toEqual({ sms: arrived.sms, email_subject: arrived.email_subject, email_body: 'Merhaba ' })
  expect(advance(shown, arrived, 100)).toEqual(shown)
})

test('the reveal is behind until all that arrived is on screen, and half a variable is not waited for', () => {
  const arrived = { sms: 'Selam {{first_name}}!', email_subject: 'İndirim', email_body: 'Merhaba {{fi' }
  expect(behind(empty(), arrived)).toBe(true)
  // The SMS and the subject are out and the body is not: the case that used to end the reveal.
  expect(behind(advance(empty(), arrived, 28), arrived)).toBe(true)
  expect(behind(advance(empty(), arrived, Infinity), arrived)).toBe(false)
  expect(behind(empty(), empty())).toBe(false)
})
