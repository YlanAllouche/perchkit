const form = document.querySelector('form')
const write = document.querySelector('#write')
const send = form.querySelector('button')
const more = document.querySelector('#more')
const retry = document.querySelector('#retry')
const list = document.querySelector('section')
const message = document.querySelector('[role=status]')
let next

function article({ title, body, publishedAt }) {
  const node = document.createElement('article')
  const date = document.createElement('time')
  date.dateTime = publishedAt
  date.textContent = new Date(publishedAt).toLocaleDateString('en', { dateStyle: 'long' })
  const heading = document.createElement('h2')
  heading.textContent = title
  const text = document.createElement('p')
  text.textContent = body
  node.append(date, heading, text)
  return node
}

async function load() {
  more.hidden = retry.hidden = true
  try {
    const response = await fetch('./api/posts' + (next ? '?after=' + encodeURIComponent(next) : ''))
    if (!response.ok) throw Error()
    const page = await response.json()
    write.hidden = !page.canPublish
    for (const post of page.articles) list.append(article(post))
    next = page.next
    more.hidden = !next
    message.textContent = ''
    if (!list.childElementCount) {
      list.append(article({
        publishedAt: '2026-09-12T12:00:00Z',
        title: 'A morning on the water',
        body: 'At first light the lake looked perfectly still. Then a loon surfaced beside the canoe and drew a silver line all the way to the far shore.',
      }))
    }
  } catch {
    message.textContent = 'Couldn’t load the journal.'
    retry.hidden = false
  }
}

write.onclick = () => {
  form.hidden = !form.hidden
  write.textContent = form.hidden ? '+ New article' : 'Close editor'
  if (!form.hidden) form.elements.title.focus()
}
form.onsubmit = async event => {
  event.preventDefault()
  if (send.disabled) return
  send.disabled = write.disabled = true
  message.textContent = 'Publishing…'
  try {
    const response = await fetch('./api/posts', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify(Object.fromEntries(new FormData(form))),
    })
    if (!response.ok) throw Error()
    list.prepend(article(await response.json()))
    form.reset()
    form.hidden = true
    write.textContent = '+ New article'
    message.textContent = 'Published.'
  } catch {
    message.textContent = 'Couldn’t confirm publication. Check the journal before retrying.'
  } finally {
    send.disabled = write.disabled = false
  }
}
more.onclick = retry.onclick = load
load()
