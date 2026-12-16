import test from 'node:test'
import assert from 'node:assert/strict'
import { monitorState, coverage, intervals, monitorTarget } from '../web/src/spaces/monitors.js'
import { dict, languages } from '../web/src/spaces/copy.mjs'

const healthy = { active: true, last: 10, issues: [] }
const pending = { ...healthy, last: 0 }
const stale = { ...healthy, stale: true }
const incident = { ...stale, issues: [{ closed: 0 }] }
const paused = { ...healthy, active: false }

test('a stale service is neither healthy nor a new incident', () => {
  assert.equal(monitorState(stale), 'stale')
  assert.equal(monitorState(incident), 'degraded')
  assert.equal(monitorState({ ...stale, active: false }), 'paused')
  assert.equal(monitorState({ ...stale, issues: [{ closed: 7 }] }), 'stale')
  for (const [list, key] of [
    [[], 'emptyPage'],
    [[healthy], 'ready'],
    [[pending], 'noChecks'],
    [[paused], 'paused'],
    [[stale], 'stale'],
    [[stale, healthy], 'partialPause'],
    [[pending, healthy], 'partialPause'],
    [[stale, incident], 'partial'],
  ])
    assert.equal(coverage(list), key)
})

test('round-trip saved cadences without implicitly rounding or duplicating an option', () => {
  for (const n of [30, 45, 75, 1350, 1800, 3600]) {
    const choices = intervals(n)
    assert.equal(choices.filter((s) => s === n).length, 1)
    assert.deepEqual(
      choices,
      [...choices].sort((a, b) => a - b),
    )
  }
  assert.ok(!intervals().includes(75))
})

test('normalize a pasted host and keep the original path', () => {
  assert.equal(monitorTarget(' Web.Example/Ready%20Now '), 'https://web.example/Ready%20Now')
  assert.equal(monitorTarget('HTTPS://Web.Example:443/a'), 'https://web.example/a')
  assert.equal(monitorTarget('café.example'), 'https://xn--caf-dma.example')
  for (const raw of [
    '',
    'http://web.example',
    'web.example/:?a',
    'https://u:p@web.example',
    'web.example/#foo',
    'web.example:8080',
    'localhost',
    'web.local',
    'web.localhost',
    '127.0.0.1',
    '[::1]',
    '-a.example',
    'https:///web.example',
    'web.example/' + 'a'.repeat(2048),
  ])
    assert.equal(monitorTarget(raw), null, raw)
})

test('all four languages cover the monitor states, editor and limits', () => {
  assert.deepEqual([...languages].sort(), ['de', 'en', 'es', 'fr'])
  for (const language of languages) {
    for (const key of [
      'stale',
      'staleHint',
      'partial',
      'partialPause',
      'paused',
      'emptyPage',
      'noChecks',
      'ready',
      'domainHint',
      'badTarget',
      'duplicateMonitor',
      'alreadyInvited',
      'teamSpaces',
      'readerSlots',
      'fullMonitors',
      'fullSpaces',
      'fullReaders',
    ])
      assert.ok(dict[language][key]?.trim(), language + '/' + key)
    assert.match(dict[language].inviteLimit, /\{n\}/)
  }
})
