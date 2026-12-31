async function greet() {
  const response = await fetch('./api/guest')
  if (!response.ok) throw Error()
  const { displayName } = await response.json()
  if (displayName) document.querySelector('h1').textContent = 'Welcome, ' + displayName + '!'
}

greet().catch(() => {
  document.querySelector('h1').textContent = 'Reopen your invitation to try again.'
})
