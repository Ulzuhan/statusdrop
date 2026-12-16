import assert from 'node:assert/strict'
import test from 'node:test'
import { languages, translator } from '../web/src/spaces/domains/copy.js'
import { suggestedHost, quoteDraft } from '../web/src/spaces/domains/quote.js'

test('an address is optional and cannot add another recipient or URL', () => {
  assert.equal(suggestedHost('  '), '')
  assert.equal(suggestedHost(' STATUS.Bücher.de. '), 'status.bücher.de')
  for (const input of [
    '.',
    'status.example.org..',
    'example.org',
    'https://status.example.org',
    'status.example.org/user',
    'status.example.org?bcc=other@example.org',
    'status.example.org:443',
    '*.example.org',
    '-status.example.org',
    '127.0.0.1',
    'status.example.org\r\nbcc:other@example.org',
  ])
    assert.equal(suggestedHost(input), null, input)
})

for (const lang of Object.keys(languages)) {
  test('quote draft and manual copy match in ' + lang, () => {
    const t = translator(lang)
    const ref = 'https://status.example.org/s/example'
    const to = 'quotes+status@example.org'
    for (const host of ['', 'status.bücher.de']) {
      const { text, href } = quoteDraft(t, to, host, ref)
      const url = new URL(href)
      assert.equal(url.protocol, 'mailto:')
      assert.equal(url.pathname, to)
      assert.deepEqual([...url.searchParams.keys()], ['subject', 'body'])
      assert.equal(url.searchParams.get('subject'), 'StatusDrop · ' + t('subject'))
      assert.equal(url.searchParams.get('body'), text)
      assert.ok(text.includes(ref))
      assert.ok(text.includes(t('message')))
      assert.equal(text.includes('status.bücher.de'), !!host)
      assert.doesNotMatch(text, /\{n\}|undefined/)
    }
  })
}
