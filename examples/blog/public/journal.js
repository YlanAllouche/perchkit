import { markdown } from './markdown.js'

const editor = document.querySelector('dialog')
const form = document.querySelector('form')
const write = document.querySelector('#write')
const send = form.querySelector('[type=submit]')
const toggle = document.querySelector('#toggle')
const preview = document.querySelector('#preview')
const fields = document.querySelector('#fields')
const feedback = document.querySelector('#feedback')
const more = document.querySelector('#more')
const retry = document.querySelector('#retry')
const list = document.querySelector('section')
const message = document.querySelector('main > [role=status]')
let next, editing

function article(post) {
  const node = document.createElement('article')
  const bar = document.createElement('div')
  bar.className = 'bar'
  const date = document.createElement('time')
  date.dateTime = post.publishedAt
  date.textContent = new Date(post.publishedAt).toLocaleDateString('en', { dateStyle: 'long' })
  if (post.editedAt) date.append(' · Edited')
  bar.append(date)
  if (post.id) {
    const edit = document.createElement('button')
    edit.className = 'text'
    edit.textContent = 'Edit article'
    edit.setAttribute('aria-label', 'Edit article ' + post.title)
    edit.onclick = () => openEditor({ node, post })
    bar.append(edit)
    if (post.revision === 0) node.dataset.sample = ''
  }
  const heading = document.createElement('h2')
  heading.textContent = post.title
  node.append(bar, heading, markdown(post.body))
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
  } catch {
    message.textContent = 'Couldn’t load the journal.'
    retry.hidden = false
  }
}

function showPreview(show) {
  preview.hidden = !show
  fields.hidden = show
  toggle.textContent = show ? 'Back to writing' : 'Preview'
  if (show) {
    const heading = document.createElement('h2')
    heading.textContent = form.elements.title.value || 'Untitled'
    preview.replaceChildren(heading, markdown(form.elements.body.value))
  }
}

function openEditor(entry) {
  editing = entry
  document.querySelector('#editor-title').textContent = entry ? 'Edit article' : 'New article'
  send.textContent = entry ? 'Save changes' : 'Publish for everyone'
  form.elements.title.value = entry?.post.title ?? ''
  form.elements.body.value = entry?.post.body ?? ''
  feedback.textContent = ''
  showPreview(false)
  editor.showModal()
  form.elements.title.focus()
}

write.onclick = () => openEditor()
toggle.onclick = () => showPreview(preview.hidden)
document.querySelector('#cancel').onclick = () => editor.close()
editor.oncancel = event => { if (send.disabled) event.preventDefault() }
form.addEventListener('invalid', () => showPreview(false), true)
form.onsubmit = async event => {
  event.preventDefault()
  if (send.disabled) return
  const input = Object.fromEntries(new FormData(form))
  if (!input.title.trim() || !input.body.trim()) {
    showPreview(false)
    feedback.textContent = 'Add a title and article before publishing.'
    return
  }
  if (editing) {
    input.id = editing.post.id
    input.revision = editing.post.revision
  }
  for (const field of form.elements) field.disabled = true
  feedback.textContent = 'Saving…'
  try {
    const response = await fetch('./api/posts', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify(input),
    })
    if (response.status === 409) {
      feedback.textContent = 'This article changed. Copy your draft before reloading the journal.'
      showPreview(false)
      return
    }
    if (!response.ok) throw Error()
    const saved = article(await response.json())
    if (editing) editing.node.replaceWith(saved)
    else {
      list.querySelector('[data-sample]')?.remove()
      list.prepend(saved)
    }
    editor.close()
    message.textContent = editing ? 'Changes saved.' : 'Published.'
    saved.scrollIntoView({ block: 'nearest' })
  } catch {
    feedback.textContent = 'Couldn’t confirm the save. Check the journal before retrying.'
  } finally {
    for (const field of form.elements) field.disabled = false
  }
}
more.onclick = retry.onclick = load
load()
