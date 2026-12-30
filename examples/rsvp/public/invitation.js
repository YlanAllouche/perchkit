const message = document.querySelector('#message')
const choices = document.querySelector('#choices')
const retry = document.querySelector('#retry')

let expectedGrant

async function check(answer) {
  choices.hidden = retry.hidden = true
  message.textContent = answer ? 'Saving your reply…' : 'Checking your invitation…'
  try {
    const result = await fetch('./api/rsvp', {
      method: answer ? 'POST' : 'GET',
      headers: answer ? { 'content-type': 'application/json' } : {},
      body: answer ? JSON.stringify({ answer, expectedGrant }) : undefined,
      cache: 'no-store',
    })
    if (result.status === 412) {
      message.textContent = 'The invitation changed. Please open your original link again.'
      return
    }
    if (result.status === 403 || result.status === 404) {
      message.textContent = 'Please open a valid invitation link.'
      return
    }
    if (!result.ok && result.status !== 409) throw Error()
    const { answer: saved, grant } = await result.json()
    if (!answer) {
      if (expectedGrant && expectedGrant !== grant) {
        message.textContent = 'The invitation changed. Please open your original link again.'
        return
      }
      expectedGrant = grant
    }
    if (saved === 'yes') {
      message.textContent = 'You’re on the list. See you at supper!'
    } else if (saved === 'no') {
      message.textContent = 'We’ll miss you. Thanks for letting us know!'
    } else if (saved === null && !answer) {
      message.textContent = 'Will you join us? You can reply once.'
      choices.hidden = false
    } else {
      throw Error()
    }
  } catch {
    message.textContent = 'We couldn’t confirm your reply. Please check again.'
    retry.hidden = false
  }
}

choices.querySelectorAll('button').forEach((button) => {
  button.addEventListener('click', () => check(button.dataset.answer))
})
retry.addEventListener('click', () => check())
check()
