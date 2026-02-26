import { useState } from 'react'
import './App.css'

const API = ''

function RecordCard({ record }) {
  return (
    <div className="record-card">
      <div className="record-row">
        <span className="record-label">Input</span>
        <span className="record-value">{record.input}</span>
      </div>
      <div className="record-row">
        <span className="record-label">Hash</span>
        <span className="record-value mono">{record.hash}</span>
      </div>
      <div className="record-row">
        <span className="record-label">Created</span>
        <span className="record-value">{new Date(record.created_at).toLocaleString()}</span>
      </div>
    </div>
  )
}

function GenerateSection() {
  const [input, setInput] = useState('')
  const [result, setResult] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleGenerate() {
    if (!input.trim()) {
      setError('Input cannot be empty.')
      return
    }
    setError('')
    setResult(null)
    setLoading(true)
    try {
      const res = await fetch(`${API}/generate`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ input: input.trim() }),
      })
      const data = await res.json()
      if (!res.ok) {
        setError(data.error || 'Unknown error')
        return
      }
      setResult(data)
    } catch (e) {
      setError('Network error: ' + e.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <section className="section">
      <h2 className="section-title">Generate Hash</h2>
      <p className="section-desc">Enter an alphanumeric string to generate its SHA-256 hash.</p>
      <div className="input-row">
        <input
          type="text"
          placeholder="e.g. hello123"
          value={input}
          onChange={e => setInput(e.target.value)}
          onKeyDown={e => e.key === 'Enter' && handleGenerate()}
        />
        <button onClick={handleGenerate} disabled={loading}>
          {loading ? 'Generating…' : 'Generate'}
        </button>
      </div>
      {error && <p className="error-msg">{error}</p>}
      {result && <RecordCard record={result} />}
    </section>
  )
}

function LookupSection() {
  const [hash, setHash] = useState('')
  const [result, setResult] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function handleLookup() {
    if (!hash.trim()) {
      setError('Hash cannot be empty.')
      return
    }
    setError('')
    setResult(null)
    setLoading(true)
    try {
      const res = await fetch(`${API}/hash/${encodeURIComponent(hash.trim())}`)
      const data = await res.json()
      if (!res.ok) {
        setError(data.error || 'Unknown error')
        return
      }
      setResult(data)
    } catch (e) {
      setError('Network error: ' + e.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <section className="section">
      <h2 className="section-title">Lookup Hash</h2>
      <p className="section-desc">Paste a hash to retrieve its original input and metadata.</p>
      <div className="input-row">
        <input
          type="text"
          placeholder="Paste hash here"
          value={hash}
          onChange={e => setHash(e.target.value)}
          onKeyDown={e => e.key === 'Enter' && handleLookup()}
        />
        <button onClick={handleLookup} disabled={loading}>
          {loading ? 'Looking up…' : 'Lookup'}
        </button>
      </div>
      {error && <p className="error-msg">{error}</p>}
      {result && <RecordCard record={result} />}
    </section>
  )
}

export default function App() {
  return (
    <main className="app">
      <header className="app-header">
        <h1>Hash Generator</h1>
        <p>SHA-256 hash generation &amp; lookup</p>
      </header>
      <div className="card">
        <GenerateSection />
        <hr className="divider" />
        <LookupSection />
      </div>
    </main>
  )
}
