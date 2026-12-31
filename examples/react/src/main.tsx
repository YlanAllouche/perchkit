import { useState } from 'react'
import { createRoot } from 'react-dom/client'
import { api } from '../../../sdk/client.mjs'
import './style.css'

function App() {
  const [time, setTime] = useState<Date>()
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(false)

  async function check() {
    setLoading(true)
    setError(false)
    try {
      const { now } = await api<{ now: string }>('time')
      setTime(new Date(now))
    } catch {
      setError(true)
    } finally {
      setLoading(false)
    }
  }

  return <>
    <b>Perchkit / React</b>
    <h1>Time check</h1>
    <p role="status">
      {error ? 'Couldn’t reach the API. Deploy the starter with Perchkit to run its Lambda.'
        : time ? time.toLocaleTimeString() : 'Ask your Lambda for the current time.'}
    </p>
    <button onClick={check} disabled={loading}>{loading ? 'Checking…' : 'Check time ↗'}</button>
  </>
}

createRoot(document.getElementById('root')!).render(<App />)
