import React, { useEffect, useState } from 'react'
import Login from './components/Login'
import Signup from './components/Signup'
const API_BASE = process.env.REACT_APP_API_URL
const WS_BASE = API_BASE ? API_BASE.replace(/^http/, 'ws') : ''

const App = () => {
  const [polls, setPolls] = useState([])
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState('')
  const [voting, setVoting] = useState(false)
  const [selectedPollId, setSelectedPollId] = useState(
    new URLSearchParams(window.location.search).get('poll'))

  // authentication states
  const [token, setToken] = useState(() => localStorage.getItem('token') || '')

  const [authMode, setAuthMode] = useState('login')

  //for create poll
  const [question, setQuestion] = useState('')
  const [options, setOptions] = useState(['', '', ''])
  const [creating, setCreating] = useState(false)

  // Login success
  const handleLogin = (receivedToken) => {
    localStorage.setItem('token', receivedToken)
    setToken(receivedToken)
  }

  // Logout
  const logout = () => {
    localStorage.removeItem('token')
    setToken('')
    setAuthMode('login')
  }

  useEffect(()=>{
    const handleStorageChange = (event)=>{
      if(event.key === 'token'){
        setToken(event.newValue || '')
      }
    }

    window.addEventListener('storage' , handleStorageChange)
    return ()=>{
      window.removeEventListener('storage' , handleStorageChange)
    }
  }, [])

  // get all polls
useEffect(() => {
  const fetchPolls = async () => {
    try {
      const res = await fetch(`${API_BASE}/api/polls`)
      const data = await res.json()

      if (!res.ok) throw new Error('Could not load polls')

      setPolls(data.polls || [])
    } catch (e) {
      setErr(e.message)
    } finally {
      setLoading(false)
    }
  }

  fetchPolls()
}, [])

  // live updates
  useEffect(() => {
    const ws = new WebSocket(`${WS_BASE}/ws`)
   
ws.onmessage = (e) => {
    try {
        const msg = JSON.parse(e.data);

        if (msg.type === 'vote_update') {
            setPolls(old =>
                old.map(p =>
                    p.id === msg.poll.id ? msg.poll : p
                )
            );
        }

        if (msg.type === 'poll_created') {
            setPolls(old => [
                msg.poll,
                ...old.filter(p => p.id !== msg.poll.id)
            ]);
        }

    } catch (error) {
        console.error('WebSocket message error:', error);
    }
};


    ws.onerror = () => console.log('WebSocket error')

    return () => ws.close()
  }, [])

  // vote for an option
  const vote = async (pollId, optionId) => {
    try {
      setVoting(true)
      setErr('')

      const res = await fetch(
        `${API_BASE}/api/polls/${pollId}/vote`,
        {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ option_id: optionId })
        }
      )

      const data = await res.json()

      if (!res.ok) throw new Error(data.error || 'Vote failed')

      setPolls(old =>
        old.map(p => p.id === data.poll.id ? data.poll : p)
      )
    } catch (e) {
      setErr(e.message)
    } finally {
      setVoting(false)
    }
  }
  // share poll link
  const sharePoll = async (pollId) => {
    const link = `${window.location.origin}${window.location.pathname}?poll=${pollId}`

    try {
      await navigator.clipboard.writeText(link)
      alert('Poll link copied!')
    } catch (e) {
      setErr('Could not copy link')
    }
  }

  // cereate poll

  const createPoll = async (e) => {
    e.preventDefault()

    const opts = options.map(o => o.trim()).filter(o => o !== '')

    if (!question.trim() || opts.length < 2) {
      setErr('Question and at least 2 options are required')
      return
    }

    try {
      setCreating(true)
      setErr('')

      const res = await fetch(`${API_BASE}/api/polls`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`,
        },
        body: JSON.stringify({
          question: question.trim(),
          options: opts,
        }),
      })

      const data = await res.json()

      if (!res.ok) {
        throw new Error(data.error || 'Could not create poll')
      }

      const listRes = await fetch(`${API_BASE}/api/polls`)
      const listData = await listRes.json()

      if (!listRes.ok) {
        throw new Error('Poll created, but could not reload polls')
      }

      setPolls([
      data.poll,
      ...(listData.polls || []).filter(p => p.id !== data.poll.id)
])

      setQuestion('')
      setOptions(['', '', ''])
    } catch (e) {
      setErr(e.message)
    } finally {
      setCreating(false)
    }
  }

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-slate-100">
        <h2 className="text-xl font-semibold text-slate-600">
          Loading polls...
        </h2>
      </div>
    )
  }
  const visiblePolls = selectedPollId
    ? polls.filter(p => p.id === selectedPollId)
    : polls

  return (
    <div className="min-h-screen bg-slate-100 px-4 py-8 sm:px-8">
      <h1 className="mb-8 text-center text-3xl font-bold text-slate-800 sm:text-4xl">Live Polling App</h1>

      {/* // authentication ui */}

      {!token ? (
        authMode === 'login' ? (
          <Login
            onLogin={handleLogin}
            onSwitchSignup={() => setAuthMode('signup')}
          />
        ) : (
          <Signup
            onSwitchLogin={() => setAuthMode('login')}
          />
        )
      ) : (
        <div className="mx-auto mb-6 flex max-w-2xl items-center justify-between rounded-lg bg-white p-4 shadow-sm">
          <span className="font-medium text-green-700">
            Logged in successfully
          </span>

          <button
            onClick={logout}
            className="rounded-lg bg-red-600 px-4 py-2 text-white"
          >
            logout
          </button>
        </div>
      )}

      {token && (
      <form
        onSubmit={createPoll}
        className="mx-auto mb-8 max-w-2xl rounded-2xl bg-white p-6 shadow-sm"
      >
        <h2 className="mb-4 text-xl font-semibold">Create a Poll</h2>

        <input
          className="mb-4 w-full rounded-lg border p-3"
          placeholder="Poll question"
          value={question}
          onChange={e => setQuestion(e.target.value)}
        />

        {options.map((opt, i) => (
          <input
            key={i}
            className="mb-3 w-full rounded-lg border p-3"
            placeholder={`Option ${i + 1}`}
            value={opt}
            onChange={e => {
              const updated = [...options]
              updated[i] = e.target.value
              setOptions(updated)
            }}
          />
        ))}

        <button
          type="button"
          className="mb-4 block text-violet-600"
          onClick={() => setOptions([...options, ''])}
        >
          + Add option
        </button>

        <button
          type="submit"
          disabled={creating}
          className="w-full rounded-lg bg-violet-600 p-3 text-white disabled:opacity-50"
        >
          {creating ? 'Creating...' : 'Create Poll'}
        </button>
      </form>
      )}

      {err && <p className="mb-4 rounded-lg bg-red-100 p-3 text-red-700" style={{ color: 'red' }}>{err}</p>}

      {selectedPollId && (
        <button
          onClick={() => {
            setSelectedPollId(null)
            window.history.pushState({}, '', window.location.pathname)
          }}
          className="mx-auto mb-6 block rounded-lg bg-slate-700 px-4 py-2 text-white"
        >
          Show all polls
        </button>
      )}

      {polls.length === 0 ? (
        <p className="rounded-xl bg-white p-6 text-center text-slate-500 shadow-sm">No polls found</p>
      ) : (
        visiblePolls.map(poll => (
          <div
            key={poll.id}
            className="mx-auto mb-6 max-w-2xl rounded-2xl border border-slate-200 bg-white p-6 shadow-sm transition hover:shadow-md sm:p-8"
          >
            <h2 className="text-xl font-bold text-slate-800">{poll.question}</h2>

            {/* // sharwable link */}

            <div className="mt-3 mb-4">
              <button
                onClick={() => sharePoll(poll.id)}
                className="rounded-lg bg-blue-600 px-4 py-2 text-white"
              >
                Share Poll
              </button>
            </div>

            {poll.options.map(opt => (
              <div key={opt.id} className="mb-4 flex flex-wrap items-center justify-between gap-3 rounded-xl bg-slate-50 p-3">
                {opt.text} - Votes: {opt.votes}

                <button className="bg-violet-700 text-white px-4 py-2 rounded"
                  style={{ marginLeft: '12px' }}
                  disabled={voting}
                  onClick={() => vote(poll.id, opt.id)}
                >
                  Vote
                </button>
              </div>
            ))}
          </div>
        ))
      )}
    </div>
  )
}

export default App
