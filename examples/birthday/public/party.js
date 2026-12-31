const heading = document.querySelector('h2')
const message = document.querySelector('[role=status]')
const choices = document.querySelector('#choices')
const list = document.querySelector('ul')
const more = document.querySelector('#more')
const retry = document.querySelector('#retry')
let slot, next
let yes = 0

async function check(attending) {
  choices.hidden = more.hidden = retry.hidden = true
  message.textContent = attending === undefined ? 'Checking…' : 'Saving…'
  try {
    const response = await fetch('./api/attendance' + (next ? '?after=' + encodeURIComponent(next) : ''),
      attending === undefined ? {} : {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ slot, attending }),
      })
    if (response.status === 412) {
      message.textContent = 'Your invitation changed. Please reopen your original link.'
      return
    }
    if (!response.ok) throw Error()
    const page = await response.json()
    if (page.view === 'guest' && (!slot || slot === page.slot)) {
      heading.textContent = page.displayName ? 'Welcome, ' + page.displayName + '!' : 'Meet us under the oaks'
    }
    if (page.view === 'organizer') {
      heading.textContent = 'Guest list'
      for (const reply of page.replies) {
        const row = document.createElement('li')
        const answer = document.createElement('b')
        answer.textContent = reply.attending ? 'Coming' : 'Declined'
        if (reply.attending) yes++
        row.append(reply.displayName || reply.recipient || 'Unlabelled guest', answer)
        list.append(row)
      }
      next = page.next
      list.hidden = false
      more.hidden = !next
      message.textContent = yes + ' coming · ' + (list.childElementCount - yes) + ' declined' + (next ? ' so far' : '')
    } else if (page.view === 'public') {
      message.textContent = 'Open your personal invitation to reply.'
    } else if (page.answered) {
      message.textContent = 'A reply has been recorded for this invitation. Thank you!'
    } else if (slot && slot !== page.slot) {
      message.textContent = 'Your invitation changed. Please reopen your original link.'
    } else {
      slot = page.slot
      message.textContent = 'Can you join us? You can reply once.'
      choices.hidden = false
    }
  } catch {
    message.textContent = 'Couldn’t confirm your invitation. Please check again.'
    retry.hidden = false
  }
}

choices.querySelectorAll('button').forEach(button => {
  button.onclick = () => check(button.value === 'yes')
})
retry.onclick = more.onclick = () => check()
check()
