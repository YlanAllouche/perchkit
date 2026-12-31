import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { setImmediate } from 'node:timers/promises'
import { runInNewContext } from 'node:vm'

const html = readFileSync(new URL('./invite.html', import.meta.url), 'utf8')
const script = html.match(/<script>([\s\S]*?)<\/script>/)[1]
const token = 'AAECAwQFBgcICQoLDA0ODw'

function open(statuses, visibility = 'visible', fragment = token) {
  const document = new EventTarget()
  const main = { hidden: true }, button = { hidden: true }, message = {}
  const location = { hash: '#' + fragment, pathname: '/party/i', replace: url => { location.target = url } }
  const requests = []
  document.visibilityState = visibility
  document.querySelector = name => ({ main, button })[name]
  document.getElementById = () => message
  const history = { replaceState() { location.hash = '' } }
  runInNewContext(script, { document, location, history, fetch: async (url, options) => {
    requests.push([location.hash, url, options.method, JSON.parse(options.body)])
    return { status: statuses.shift() }
  } })
  return { document, main, button, location, requests, message }
}

test('wait for a visible tab, clear the fragment and open without a prompt', async () => {
  const page = open([204], 'hidden')
  assert.equal(page.requests.length, 0)
  page.document.visibilityState = 'visible'
  page.document.dispatchEvent(new Event('visibilitychange'))
  page.document.dispatchEvent(new Event('visibilitychange'))
  await setImmediate()
  assert.deepEqual(page.requests, [['', '/party/i', 'POST', { token, confirmed: false }]])
  assert.equal(page.main.hidden, true)
  assert.equal(page.location.target, './')
})

test('limited links wait for a tap before confirming', async () => {
  const page = open([428, 204])
  await setImmediate()
  assert.equal(page.location.target, undefined)
  assert.equal(page.main.hidden || page.button.hidden || page.button.disabled, false)
  assert.equal(page.requests.length, 1)
  await page.button.onclick()
  assert.deepEqual(page.requests.map(r => r[3].confirmed), [false, true])
  assert.equal(page.location.target, './')
})

test('missing or rejected invitations never redirect to the app', async () => {
  for (const fragment of ['', token]) {
    const page = open([404], 'visible', fragment)
    await setImmediate()
    assert.equal(page.requests.length, fragment ? 1 : 0)
    assert.match(page.message.textContent, /unavailable/)
    assert.equal(page.button.hidden, true)
    assert.equal(page.location.target, undefined)
  }
})
